"""Run synthetic HTTP load on disposable localhost replicas. No external targets."""
import argparse
import concurrent.futures as futures
import contextlib
import datetime as dt
import hashlib
import http.client
import json
import math
import os
from pathlib import Path
import platform
import socket
import subprocess
import tempfile
import threading
import time
import uuid
from collections import Counter, defaultdict

import psycopg
from psycopg.conninfo import conninfo_to_dict

ROOT = Path(__file__).resolve().parents[2]
NOW = "2027-01-03T08:00:00Z"
HOST = "127.0.0.1"
BUDGET = 12


def require(condition, reason):
    if not condition:
        raise RuntimeError(reason)


def git(*args):
    return subprocess.check_output(["git", *args], cwd=ROOT, text=True).strip()


def source_digest():
    # Recheck this digest before attributing evidence to a newer Git commit.
    digest=hashlib.sha256()
    sources=[ROOT/"go.mod", ROOT/"go.sum"]
    for path in sorted((ROOT/"apps/api").rglob("*")):
        if path.is_file() and not path.name.endswith("_test.go"):
            sources.append(path)
    for path in sources:
        digest.update(str(path.relative_to(ROOT)).encode()+b"\0")
        digest.update(hashlib.sha256(path.read_bytes()).digest())
    return digest.hexdigest()


def prepare(dsn):
    config = conninfo_to_dict(dsn)
    host = config.get("host", "")
    require(config.get("dbname") == "link_load" and
            (host in ("127.0.0.1", "localhost", "::1") or host.startswith("/tmp/")) and
            not set(config).difference({"dbname","host","port","user","password","sslmode"}),
            "LOAD_DATABASE_URL must be an explicit local link_load database")
    db = psycopg.connect(dsn, autocommit=True)
    db.execute("set search_path=link,public")
    ready, = db.execute("""select current_database()='link_load' and
        (inet_server_addr() is null or inet_server_addr() in ('127.0.0.1','::1')) and
        (select count(*)=2 from accounts where mobile in ('test:owner','test:customer')) and
        not exists(select from accounts where mobile not like 'test:%%')""").fetchone()
    require(ready, "only the isolated synthetic database is eligible")
    return db


def fixture(db):
    with db.transaction():
        db.execute((ROOT/"tests/load/fixture.sql").read_text())
        pages = db.execute("select bid,sid,service,slug from sample order by i").fetchall()
        db.execute("drop table sample")
        require(len(pages)==100,"expected 100 pages")
        sessions = [uuid.uuid4() for _ in range(9)]
        for i,session in enumerate(sessions):
            if i==0:
                actor=4
            else:
                actor,=db.execute("""insert into accounts(mobile,verified_at)
                    values (%s, %s) returning id""",("test:load-"+uuid.uuid4().hex,NOW)).fetchone()
            db.execute("insert into sessions(id,actor,expires) values(%s,%s,'2027-01-05T00:00Z')",(session,actor))
    return pages, sessions


def call(port, path, session=None, body=None, key=None):
    # No redirect handling and no arbitrary target URL.
    conn = http.client.HTTPConnection(HOST, port, timeout=8)
    headers = {"Accept":"application/json"}
    if session:
        headers["Cookie"]="link_session="+str(session)
    method = "GET" if body is None else "POST"
    if body is not None:
        headers["Content-Type"]="application/json"
        headers["Idempotency-Key"]=str(key or uuid.uuid4())
        body=json.dumps(body,ensure_ascii=False).encode()
    start=time.monotonic_ns()
    try:
        conn.request(method, path, body, headers)
        response=conn.getresponse()
        data=response.read()
        result=json.loads(data) if data else None
        return response.status,result,(time.monotonic_ns()-start)/1e6
    except (OSError,http.client.HTTPException,ValueError):
        return 0,None,(time.monotonic_ns()-start)/1e6
    finally:
        conn.close()


@contextlib.contextmanager
def replicas(binary, dsn, count):
    children={}
    try:
        for _ in range(count):
            with socket.socket() as sock:
                sock.bind((HOST,0))
                port=sock.getsockname()[1]
            # Deliberately omit ambient provider, telemetry and payment settings.
            env={"LINK_MODE":"synthetic","LINK_NOW":NOW,"DATABASE_URL":dsn,
                 "MAX_CONNS":str(BUDGET//count),"ADDR":f"{HOST}:{port}"}
            child=subprocess.Popen([binary],env=env,cwd=ROOT,stdout=subprocess.DEVNULL,
                                   stderr=subprocess.DEVNULL)
            children[port]=child
            for _ in range(200):
                require(child.poll() is None,"replica exited during startup")
                if call(port,"/ready")[0]==204:
                    break
                time.sleep(.05)
            else:
                raise RuntimeError("replica not ready")
        yield children
    finally:
        for child in children.values():
            if child.poll() is None:
                child.terminate()
                try:
                    child.wait(timeout=5)
                except subprocess.TimeoutExpired:
                    child.kill()
                    child.wait()


def issue(kind,port,page,sessions,index):
    bid,sid,service,slug=page
    customer=sessions[1+index%8]
    if kind=="profile":
        return call(port,f"/v1/pages/{slug}")
    if kind=="slots":
        return call(port,f"/v1/pages/{slug}/slots?day=2027-01-04&sid={sid}&service={service}")
    if kind=="admin":
        return call(port,f"/v1/admin/businesses?q={slug}",sessions[0])
    if kind=="request":
        return call(port,"/v1/requests",customer,{"bid":bid,"sid":sid,"formVersion":1,
            "answers":{"design":"درخواست آزمایشی"}})
    batch=index//100
    start=dt.datetime(2027,1,4,6,tzinfo=dt.timezone.utc)+dt.timedelta(days=batch//14,minutes=30*(batch%14))
    body={"bid":bid,"sid":sid,"service":service,"version":1,"start":start.strftime("%Y-%m-%dT%H:%M:%SZ")}
    return call(port,"/v1/bookings",customer,body)


def percentile(samples,p):
    values=sorted(samples)
    return round(values[math.ceil(len(values)*p)-1],2)


def validate(db,pages,booked,requests):
    # Verify totals and the ledger after each load step, even on ambiguous transport errors.
    counts=db.execute("""with b as (select * from bookings where bid=any(%s))
        select (select count(*) from b),
            (select count(*) from slots where kind='booked' and bid=any(%s)),
            (select count(*) from requests where bid=any(%s)),
            (select count(*) from outbox o join b on o.entity='booking:'||b.id
                where o.topic='booking.confirmed'),
            (select count(*) from b join slots s on (b.bid,b.sid,b.slot)=(s.bid,s.sid,s.id)
                where s.kind='booked' and b.terms->>'rial'='4500000')""",
        ([page[0] for page in pages],)*3).fetchone()
    require(counts==(booked,booked,requests,2*booked,booked),f"mismatched effects {counts}")


def summarize(results):
    status=Counter(row[0] for row in results)
    success=sum(n for code,n in status.items() if 200<=code<300)
    samples=[row[1] for row in results]
    return {"samples":len(samples),"status":dict(status),"success_pct":round(100*success/len(samples),2),
            "p50_ms":percentile(samples,.50),"p95_ms":percentile(samples,.95),
            "p99_ms":percentile(samples,.99)}


def step(db,pages,sessions,ports,counters,rps,seconds):
    mix=["profile","slots","profile","reserve","profile","request","profile","slots","admin","profile",
         "profile","slots","profile","reserve","profile","request","profile","slots","slots","profile"]
    before=db.execute("select count(*) from outbox where done_at is null and due<=%s",(NOW,)).fetchone()[0]
    samples=[]
    jobs=[]
    start=time.monotonic()
    next_probe=start
    with futures.ThreadPoolExecutor(max_workers=48) as pool:
        for i in range(rps*seconds):
            time.sleep(max(0,start+i/rps-time.monotonic()))
            if time.monotonic()>=next_probe:
                samples.append(db.execute("""select count(*),count(*) filter (where wait_event_type='Lock')
                    from pg_stat_activity where datname=current_database() and pid<>pg_backend_pid()""").fetchone())
                next_probe+=.25
            kind=mix[i%len(mix)]
            index=counters[kind]
            counters[kind]+=1
            # Rotate peers independently of the workload mix.
            port=ports[(i+i//20)%len(ports)]
            page=pages[index%len(pages)]
            jobs.append((kind,pool.submit(issue,kind,port,page,sessions,index)))
    elapsed=time.monotonic()-start
    results=defaultdict(list)
    for kind,job in jobs:
        status,data,latency=job.result()
        if status==200:
            if kind=="reserve":
                require(data.get("state")=="confirmed" and data.get("rial")==4500000,"invalid booking")
                counters["booked"]+=1
            if kind=="request":
                require(data.get("state")=="pending","invalid request")
                counters["submitted"]+=1
        elif status==409 and data.get("code")=="SLOT_TAKEN":
            counters["conflicts"]+=1
        else:
            counters["errors"]+=1
        results[kind].append((status,latency))
    validate(db,pages,counters["booked"],counters["submitted"])
    pending=db.execute("select count(*) from outbox where done_at is null and due<=%s",(NOW,)).fetchone()[0]
    return {"target_rps":rps,"duration_s":seconds,"elapsed_s":round(elapsed,3),
            "throughput_rps":round(len(jobs)/max(elapsed,seconds),2),
            "samples":len(jobs),"db_probes":len(samples),"db_connections_peak":max(p[0] for p in samples),
            "db_lock_waiters_peak":max(p[1] for p in samples),"pending_delta":pending-before,
            "routes":{k:summarize(v) for k,v in results.items()}}


def race(db,ports):
    pages,sessions=fixture(db)
    bid,sid,service,_=pages[0]
    body={"bid":bid,"sid":sid,"service":service,"version":1,"start":"2027-01-04T10:00:00Z"}
    gate=threading.Barrier(8,timeout=10)
    keys=[uuid.uuid4() for _ in range(8)]

    def contend(i):
        gate.wait()
        return call(ports[i%len(ports)],"/v1/bookings",sessions[i+1],body,keys[i])
    with futures.ThreadPoolExecutor(max_workers=8) as pool:
        results=list(pool.map(contend,range(8)))
    winners=[i for i,v in enumerate(results) if v[0]==200]
    losers=[v for v in results if v[0]==409 and v[1].get("code")=="SLOT_TAKEN"]
    require(len(winners)==1 and len(losers)==7,"concurrent contenders did not resolve uniquely")
    i=winners[0]
    peer=ports[(i+1)%len(ports)]
    status,result,_=call(peer,"/v1/bookings",sessions[i+1],body,keys[i])
    require(status==200 and result==results[i][1],"receipt mismatch after replay on peer")
    changed={**body,"start":"2027-01-04T11:00:00Z"}
    status,result,_=call(peer,"/v1/bookings",sessions[i+1],changed,keys[i])
    require(status==409 and result.get("code")=="KEY_REUSED","changed body accepted")
    validate(db,pages,1,0)
    return {"winner":1,"conflicts":7,"receipt_replayed":True,"changed_body_rejected":True,
            "p95_ms":percentile([v[2] for v in results],.95)}


def decisions(db, ports):
    pages,sessions=fixture(db)
    owner=uuid.uuid4()
    db.execute("insert into sessions(id,actor,expires) values(%s,1,'2027-01-05T00:00Z')",(owner,))
    outcomes=Counter()
    for i in range(6):
        bid,sid,_,_=pages[i]
        customer=sessions[i+1]
        status,req,_=call(ports[0],"/v1/requests",customer,
                          {"bid":bid,"sid":sid,"formVersion":1,"answers":{"design":"طرح"}})
        require(status==200,"request failed")
        status,quote,_=call(ports[1],f"/v1/requests/{req['request']}/quotes",owner,
                            {"title":"طرح","minutes":45,"rial":4500000,"start":"2027-01-04T11:30:00Z"})
        require(status==200,"quote failed")
        path=f"/v1/proposals/{quote['proposal']}/decision"
        gate=threading.Barrier(2,timeout=10)

        def choose(action):
            gate.wait()
            return call(ports[(i+int(action=='accept'))%len(ports)],path,customer,{"action":action})

        with futures.ThreadPoolExecutor(max_workers=2) as pool:
            responses=list(pool.map(choose,["accept","reject"]))
        require(sorted(v[0] for v in responses)==[200,409],"competing choices did not serialize")
        choice=next(v[1]["state"] for v in responses if v[0]==200)
        outcomes[choice]+=1
        expected=(1,1,0) if choice=="accepted" else (0,0,0)
        actual=db.execute("""select (select count(*) from bookings where bid=%s),
            count(*) filter (where kind='booked'), count(*) filter (where kind='hold')
            from slots where bid=%s""",(bid,bid)).fetchone()
        require(actual==expected,"inconsistent post-decision occupancy")
    return dict(outcomes)


def crash(db,children):
    pages,sessions=fixture(db)
    bid,sid,service,_=pages[0]
    payload={"bid":bid,"sid":sid,"service":service,"version":1,"start":"2027-01-04T10:30:00Z"}
    first,peer=list(children)[:2]
    key=uuid.uuid4()
    with futures.ThreadPoolExecutor(max_workers=1) as pool:
        with db.transaction():
            db.execute("select id from specialists where id=%s for update",(sid,))
            attempt=pool.submit(call, first,"/v1/bookings",sessions[1],payload,key)
            # Wait for positive evidence the request reached the lock.
            for _ in range(200):
                blocked,=db.execute("""select exists(select 1 from pg_locks a
                    join pg_locks b on a.transactionid=b.transactionid
                    where a.pid=pg_backend_pid() and not b.granted)""").fetchone()
                if blocked:
                    break
                time.sleep(.01)
            require(blocked,"replica never reached the lock")
            started=time.monotonic_ns()
            children[first].kill()
            children[first].wait(timeout=3)
        failed,_,_=attempt.result()
        require(failed==0,"client did not lose its connection")
    status,result,_=call(peer,"/v1/bookings",sessions[1],payload,key)
    elapsed=(time.monotonic_ns()-started)/1e6
    require(status==200 and result.get("state")=="confirmed","failed same-intent recovery")
    validate(db,pages,1,0)
    return {"aborted_while_locked":True,"replay_status":status,"bookings":1,"elapsed_ms":round(elapsed,2)}


def run(binary,dsn,db,full,path,source):
    report={
        "profile":"full" if full else "smoke","reviewer":"Codex (calendar agent)",
        "started":dt.datetime.now(dt.timezone.utc).isoformat(),
        "command":"python tests/load/run.py"+(" --full" if full else ""),
        "git_head":git("rev-parse","HEAD"),
        "server_tree_dirty":bool(git("status","--porcelain","--","apps/api","go.mod","go.sum")),
        "api_source_sha256":source,
        "binary_sha256":hashlib.sha256(Path(binary).read_bytes()).hexdigest(),
        "host":platform.system()+" "+platform.release(),"python":platform.python_version(),
        "postgres":db.info.server_version,"db_pool_total":BUDGET,"clock":NOW,
        "worker":"off","pages":100,"runs":[],"complete":False,
    }
    def checkpoint():
        tmp=path.with_suffix(".tmp")
        tmp.write_text(json.dumps(report,indent=2,ensure_ascii=False)+"\n")
        tmp.replace(path)
    checkpoint()
    with replicas(binary,dsn,2) as children:
        report["contention"]=[race(db,list(children)) for _ in range(3)]
        report["consent_races"]=decisions(db,list(children))
        report["recovery"]=crash(db,children)
    print("contention and peer recovery passed",flush=True)
    checkpoint()
    for repetition in [1,2]:
        for count in [1,2,4]:
            pages,sessions=fixture(db)
            counters=Counter()
            record={"repetition":repetition,"replicas":count,"samples":[]}
            report["runs"].append(record)
            with replicas(binary,dsn,count) as children:
                for label,rps,duration in [("warmup",10,300 if full else 2)]+[
                    ("step",r,600 if full else 4) for r in [10,25,50,100]]:
                    result=step(db,pages,sessions,list(children),counters,rps,duration)
                    result.update(label=label)
                    record["samples"].append(result)
                    record["counts"]=dict(counters)
                    checkpoint()
                    print(repetition,count,label,rps,result["routes"]["reserve"]["p95_ms"],
                          "errors",counters["errors"],flush=True)
                    require(counters["errors"]==0,"inspect unsuccessful statuses in latest step")
    report.update(complete=True,finished=dt.datetime.now(dt.timezone.utc).isoformat())
    checkpoint()


def main():
    cli=argparse.ArgumentParser()
    cli.add_argument("--full",action="store_true",help="run two complete 45-minute tests per topology")
    cli.add_argument("--check",action="store_true",help="verify API source matches existing report")
    options=cli.parse_args()
    output=ROOT/"docs/execution/load"/("full.json" if options.full else "smoke.json")
    output.parent.mkdir(exist_ok=True,parents=True)
    source=source_digest()
    if options.check:
        report=json.loads(output.read_text())
        require(report["complete"],"incomplete run")
        require(report["api_source_sha256"]==source,"stale API build")
        print("API source matches the recorded run.")
        return
    dsn=os.environ["LOAD_DATABASE_URL"]
    with prepare(dsn) as db, tempfile.TemporaryDirectory() as directory:
        binary=Path(directory)/"server"
        subprocess.run(["go","build","-o",binary,"./apps/api/cmd/server"],cwd=ROOT,check=True)
        require(source==source_digest(),"API changed during build")
        run(binary,dsn,db,options.full,output,source)


if __name__=="__main__":
    main()
