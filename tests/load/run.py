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
import signal
from pathlib import Path
import platform
import socket
import subprocess
import tempfile
import threading
import time
import uuid
from collections import Counter, defaultdict

from local import (API_POOL, WORKER_POOL, MAX_DATABASE_BYTES, MAX_RSS_BYTES, MAX_QUEUE,
                   MAX_QUEUE_AGE, Monitor, database, process, require)

ROOT = Path(__file__).resolve().parents[2]
NOW = "2027-01-03T08:00:00Z"
HOST = "127.0.0.1"
STAGES = (10, 25, 50, 100)
TOPOLOGIES = (1, 2, 4)
REPETITIONS = (1, 2)
MAX_INFLIGHT = 48


def git(*args):
    return subprocess.check_output(["git", *args], cwd=ROOT, text=True).strip()


def source_digest():
    # Recheck this digest before attributing evidence to a newer Git commit.
    digest=hashlib.sha256()
    sources=[ROOT/"go.mod", ROOT/"go.sum", ROOT/"database/seed.sql", ROOT/"docs/data/seed.sql",
             ROOT/"tests/load/run.py", ROOT/"tests/load/local.py", ROOT/"tests/load/fixture.sql"]
    sources.extend(sorted((ROOT/"database/migrations").glob("*.sql")))
    for path in sorted((ROOT/"apps/api").rglob("*")):
        if path.is_file() and not path.name.endswith("_test.go"):
            sources.append(path)
    for path in sources:
        digest.update(str(path.relative_to(ROOT)).encode()+b"\0")
        digest.update(hashlib.sha256(path.read_bytes()).digest())
    return digest.hexdigest()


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
    children = {}
    with contextlib.ExitStack() as stack:
        for _ in range(count):
            with socket.socket() as sock:
                sock.bind((HOST, 0))
                port = sock.getsockname()[1]
            child = stack.enter_context(process(binary, dsn, API_POOL // count,
                                                ADDR=f"{HOST}:{port}", LINK_NOW=NOW))
            children[port] = child
            for _ in range(200):
                require(child.poll() is None, "replica exited during startup")
                if call(port, "/ready")[0] == 204:
                    break
                time.sleep(.05)
            else:
                raise RuntimeError("replica not ready")
        yield children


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


def validate_delivery(db, pages, booked, submitted):
    # A finished outbox row alone does not establish delivery. Check the
    # intended recipient and exactly one inbox and SMS outcome for each event.
    bids = [page[0] for page in pages]
    counts = db.execute("""WITH expected AS (
        SELECT 'booking:'||b.id AS entity, 'booking.confirmed' AS topic, u.recipient
        FROM bookings b CROSS JOIN LATERAL (VALUES (b.customer), (1::bigint)) u(recipient)
        WHERE b.bid=ANY(%s)
        UNION ALL
        SELECT 'request:'||id, 'request.submitted', 1 FROM requests WHERE bid=ANY(%s)
    )
    SELECT count(*), count(o.done_at), count(i.event), count(s.event)
    FROM expected e LEFT JOIN outbox o USING(entity,topic,recipient)
    LEFT JOIN deliveries i ON i.event=o.id AND i.recipient=e.recipient
        AND i.channel='inbox' AND i.state='delivered' AND i.tries=1
    LEFT JOIN deliveries s ON s.event=o.id AND s.recipient=e.recipient
        AND s.channel='sms' AND s.state='accepted' AND s.tries=1""", (bids, bids)).fetchone()
    require(counts == (2*booked+submitted,)*4, f"mismatched synthetic delivery effects {counts}")
    grants, = db.execute("SELECT count(*) FROM grants WHERE bid=ANY(%s)", (bids,)).fetchone()
    require(grants == 100, "unexpected change to subscription grants")
    return {"expected": counts[0], "finished": counts[1], "inbox": counts[2],
            "sms_accepted": counts[3]}


def step(db, pages, sessions, children, worker, counters, rps, seconds):
    mix = ["profile","slots","profile","reserve","profile","request","profile","slots","admin","profile",
           "profile","slots","profile","reserve","profile","request","profile","slots","slots","profile"]
    ports = list(children)
    monitor = Monitor(db, [*children.values(), worker], NOW)
    results = defaultdict(list)
    pending = {}
    sent = round(rps * seconds)
    require(sent % len(mix) == 0, "incomplete workload mix")
    conflicts = counters["conflicts"]

    def collect(done):
        for job in done:
            kind, bid = pending.pop(job)
            status, data, latency = job.result()
            results[kind].append((status, latency))
            if status == 200:
                if kind == "reserve":
                    require(data.get("state") == "confirmed" and data.get("rial") == 4500000
                            and data.get("bid") == bid, "invalid booking")
                    counters["booked"] += 1
                elif kind == "request":
                    require(data.get("state") == "pending" and data.get("bid") == bid, "invalid request")
                    counters["submitted"] += 1
                elif kind == "profile":
                    require(data["business"]["bid"] == bid, "incorrect public profile")
                elif kind == "admin":
                    require(len(data) == 1 and data[0]["bid"] == bid, "incorrect admin search")
                else:
                    require(isinstance(data, list), "invalid availability")
            elif status == 409 and kind == "reserve" and data.get("code") == "SLOT_TAKEN":
                counters["conflicts"] += 1
            else:
                counters["errors"] += 1
                raise RuntimeError(f"unexpected {kind} HTTP status {status}")

    start = next_probe = time.monotonic()
    with futures.ThreadPoolExecutor(max_workers=MAX_INFLIGHT) as pool:
        for i in range(sent):
            time.sleep(max(0, start + i/rps - time.monotonic()))
            collect([job for job in pending if job.done()])
            require(len(pending) < MAX_INFLIGHT, "in-flight request ceiling reached")
            if time.monotonic() >= next_probe:
                monitor.poll()
                next_probe = time.monotonic() + .25
            kind = mix[i % len(mix)]
            index = counters[kind]
            counters[kind] += 1
            port = ports[(i+i//20) % len(ports)]
            page = pages[index % len(pages)]
            pending[pool.submit(issue, kind, port, page, sessions, index)] = (kind, page[0])
        while pending:
            done, _ = futures.wait(pending, timeout=.25, return_when=futures.FIRST_COMPLETED)
            collect(done)
            if time.monotonic() >= next_probe:
                monitor.poll()
                next_probe = time.monotonic() + .25
        # Preserve the final pacing interval even on a very fast localhost.
        time.sleep(max(0, start + seconds - time.monotonic()))
    elapsed = time.monotonic() - start
    usage = monitor.finish()
    validate(db, pages, counters["booked"], counters["submitted"])
    delivery = validate_delivery(db, pages, counters["booked"], counters["submitted"])
    return {"target_rps": rps, "duration_s": seconds, "elapsed_s": round(elapsed, 3),
            "throughput_rps": round(sent/elapsed, 2), "samples": sent, **usage,
            "conflicts": counters["conflicts"]-conflicts, "delivery_cumulative": delivery,
            "routes": {kind: summarize(rows) for kind, rows in results.items()}}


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


def plan(profile):
    if profile == "quick":
        # A complete block per rate. This is only a harness check.
        return [("warmup", 10, 2)] + [("step", r, 20/r) for r in STAGES]
    full = profile == "full"
    return [("warmup", 10, 300 if full else 2)] + [
        ("step", r, 600 if full else 4) for r in STAGES]


def check(report, profile, source):
    require(report["profile"] == profile and report["complete"], "incomplete or wrong profile")
    require(report["source_sha256"] == source, "API, worker, migrations or workload changed")
    require(report["worker"] == "synthetic" and report["pages"] == 100 and
            report["api_pool"] == API_POOL and report["worker_pool"] == WORKER_POOL,
            "unexpected workload configuration")
    require(len(report["contention"]) == 3 and report["recovery"]["bookings"] == 1
            and sum(report["consent_races"].values()) == 6, "missing contention drills")
    expected = [(i, n) for i in REPETITIONS for n in TOPOLOGIES]
    require([(r["repetition"], r["replicas"]) for r in report["runs"]] == expected,
            "missing topology or repetition")
    for run_record in report["runs"]:
        rows = run_record["samples"]
        require([(s["label"], s["target_rps"], s["duration_s"]) for s in rows] == plan(profile),
                "incomplete stage sequence")
        for stage in rows:
            n = stage["samples"]
            require(n == round(stage["duration_s"] * stage["target_rps"]), "sample count mismatch")
            for route, share in {"profile": 10, "slots": 5, "reserve": 2, "request": 2, "admin": 1}.items():
                detail = stage["routes"][route]
                require(detail["samples"] == n*share//20 and sum(detail["status"].values()) == detail["samples"],
                        "route mix mismatch")
                allowed = {"200", "409"} if route == "reserve" else {"200"}
                require(set(map(str, detail["status"])) <= allowed, "unexpected status")
            deliveries = stage["delivery_cumulative"]
            require(deliveries["expected"] > 0 and len(set(deliveries.values())) == 1,
                    "delivery check failed")


def run(binaries, profile, path, source):
    migrate = binaries.get("migrate")
    report = {
        "profile": profile, "started": dt.datetime.now(dt.timezone.utc).isoformat(),
        "command": "python tests/load/run.py" + (" --isolated" if migrate else "") +
                   (" --"+profile if profile != "smoke" else ""),
        "git_head": git("rev-parse", "HEAD"),
        "tree_dirty": bool(git("status", "--porcelain", "--", "apps/api", "go.mod", "go.sum",
                               "database", "tests/load", "docs/data/seed.sql")),
        "source_sha256": source,
        "binary_sha256": {name: hashlib.sha256(path.read_bytes()).hexdigest()
                          for name, path in binaries.items()},
        "host": platform.system()+" "+platform.release(), "python": platform.python_version(),
        "go": subprocess.check_output(["go", "version"], text=True).strip(),
        "fresh_database_per_topology": bool(migrate), "api_pool": API_POOL,
        "worker_pool": WORKER_POOL, "observer_connections": 1, "clock": NOW,
        "worker": "synthetic", "pages": 100, "runs": [], "complete": False,
        "provider_delay_configured_ms": 0, "edge": False,
        "ceilings": {"database_bytes": MAX_DATABASE_BYTES, "children_rss_bytes": MAX_RSS_BYTES,
                     "ready_events": MAX_QUEUE, "observed_queue_age_s": MAX_QUEUE_AGE,
                     "inflight": MAX_INFLIGHT},
    }

    def checkpoint():
        with tempfile.NamedTemporaryFile("w", dir=path.parent, delete=False) as out:
            json.dump(report, out, indent=2, ensure_ascii=False)
            out.write("\n")
        Path(out.name).replace(path)

    checkpoint()
    try:
        with database(migrate) as (db, dsn), replicas(binaries["server"], dsn, 2) as children:
            report["postgres"] = db.info.server_version
            report["contention"] = [race(db, list(children)) for _ in range(3)]
            report["consent_races"] = decisions(db, list(children))
            report["recovery"] = crash(db, children)
        print("contention and peer recovery passed", flush=True)
        checkpoint()
        for repetition in REPETITIONS:
            for count in TOPOLOGIES:
                record = {"repetition": repetition, "replicas": count, "samples": []}
                report["runs"].append(record)
                counters = Counter()
                with database(migrate) as (db, dsn), replicas(binaries["server"], dsn, count) as children, \
                     process(binaries["worker"], dsn, WORKER_POOL, LINK_NOW=NOW) as worker:
                    pages, sessions = fixture(db)
                    for label, rps, seconds in plan(profile):
                        report["current_stage"] = [repetition, count, label, rps]
                        checkpoint()
                        result = step(db, pages, sessions, children, worker, counters, rps, seconds)
                        result.update(label=label)
                        record["samples"].append(result)
                        record["counts"] = dict(counters)
                        checkpoint()
                        print(repetition, count, label, rps, "reservation p95 ms",
                              result["routes"]["reserve"]["p95_ms"], "queue peak",
                              result["queue_peak"], flush=True)
        require(source == source_digest(), "source changed during workload")
        report.pop("current_stage")
        report.update(complete=True, finished=dt.datetime.now(dt.timezone.utc).isoformat())
        check(report, profile, source)
    except BaseException as exc:
        # Never include database connection strings, provider bodies or cookies.
        reason = str(exc) if type(exc) is RuntimeError else type(exc).__name__
        report.update(complete=False, stopped=dt.datetime.now(dt.timezone.utc).isoformat(),
                      stop_reason=reason)
        raise
    finally:
        checkpoint()


def stop(signum, frame):
    raise KeyboardInterrupt


def main():
    cli = argparse.ArgumentParser()
    mode = cli.add_mutually_exclusive_group()
    mode.add_argument("--full", action="store_true", help="two 45-minute passes per topology")
    mode.add_argument("--quick", action="store_true", help="one 20-request block per stage")
    cli.add_argument("--isolated", action="store_true", help="create private disposable PostgreSQL clusters")
    cli.add_argument("--check", action="store_true", help="verify recorded source and workload")
    cli.add_argument("--output", type=Path, help="report path, outside the source tree by default")
    options = cli.parse_args()
    profile = "full" if options.full else "quick" if options.quick else "smoke"
    output = options.output or ROOT/".local"/"load"/(profile+".json")
    source = source_digest()
    if options.check:
        report = json.loads(output.read_text())
        check(report, profile, source)
        if options.isolated:
            require(report["fresh_database_per_topology"], "expected isolated clusters")
        print(f"{profile} source and workload checks passed: {output}")
        return
    require(platform.system() == "Linux" and Path("/proc/self/stat").exists(),
            "Linux /proc accounting is required")
    require(options.isolated or os.environ.get("LOAD_DATABASE_URL"),
            "use --isolated or supply a dedicated local link_load database")
    require(output.suffix == ".json", "report output must be a JSON file")
    output.parent.mkdir(exist_ok=True, parents=True)
    signal.signal(signal.SIGTERM, stop)
    with tempfile.TemporaryDirectory() as directory:
        commands = ["server", "worker"] + (["migrate"] if options.isolated else [])
        binaries = {name: Path(directory)/name for name in commands}
        for name, binary in binaries.items():
            subprocess.run(["go", "build", "-p", "2", "-o", binary, "./apps/api/cmd/"+name],
                           cwd=ROOT, check=True)
        require(source == source_digest(), "source changed during build")
        run(binaries, profile, output, source)
        print("report:", output)


if __name__ == "__main__":
    main()
