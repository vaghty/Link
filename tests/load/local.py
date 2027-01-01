"""Database isolation and process accounting for the local load rehearsal."""
import contextlib
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import time
from urllib.parse import urlencode

import psycopg
from psycopg.conninfo import conninfo_to_dict

ROOT = Path(__file__).resolve().parents[2]
DATABASE = "link_load"
API_POOL = 12
WORKER_POOL = 3
MAX_DATABASE_BYTES = 1024**3
MAX_RSS_BYTES = 512 * 1024**2
MAX_QUEUE = 1800
MAX_QUEUE_AGE = 60


def require(condition, reason):
    if not condition:
        raise RuntimeError(reason)


def local_url(dsn):
    # libpq and pgx must parse precisely the same host. Reconstruct a canonical
    # URI so neither service aliases nor multi-host fallback can change targets.
    config = conninfo_to_dict(dsn)
    host = config.get("host", "")
    if host == "localhost":
        host = "127.0.0.1"
    if host.startswith("/tmp/") and "," not in host:
        host = str(Path(host).resolve(strict=True))
    require(config.pop("dbname", "") == DATABASE and
            (host in ("127.0.0.1", "::1") or
             (host.startswith("/tmp/") and "," not in host and Path(host).is_dir())) and
            set(config) <= {"host", "port", "user", "password", "sslmode"},
            "expected a single local link_load target")
    config["host"] = host
    port = config.setdefault("port", "5432")
    require(port.isdigit() and 1 <= int(port) <= 65535, "invalid database port")
    return f"postgresql:///{DATABASE}?" + urlencode(config)


@contextlib.contextmanager
def cluster(migrate):
    """Create an independent cluster for each topology with no TCP listener."""
    bindir = os.environ.get("PG_BINDIR", os.environ.get("PATH", ""))
    initdb = shutil.which("initdb", path=bindir)
    ctl = shutil.which("pg_ctl", path=bindir)
    require(initdb and ctl, "set PG_BINDIR to the directory containing initdb and pg_ctl")
    with tempfile.TemporaryDirectory(prefix="link-load-", dir="/tmp") as tmp:
        data = Path(tmp) / "data"
        subprocess.run([initdb, "-D", data, "-U", "postgres", "--auth-local=trust",
                        "--auth-host=reject", "--locale=C", "-E", "UTF8"],
                       check=True, stdout=subprocess.DEVNULL)
        # Only the current user can enter the temporary socket directory.
        options = (f"-k {tmp} -h '' -c max_connections=22 -c shared_buffers=64MB "
                   "-c work_mem=2MB -c max_parallel_workers_per_gather=0")
        try:
            subprocess.run([ctl, "-D", data, "-o", options, "-l", Path(tmp)/"log",
                            "-w", "start"], check=True, stdout=subprocess.DEVNULL)
            with psycopg.connect(host=tmp, port=5432, dbname="postgres", user="postgres",
                                 autocommit=True) as admin:
                admin.execute("CREATE DATABASE link_load")
            url = local_url(f"postgresql://postgres@/link_load?host={tmp}")
            subprocess.run([migrate], cwd=ROOT, env={"DATABASE_URL": url}, check=True)
            with psycopg.connect(url, autocommit=True) as db:
                for seed in ("docs/data/seed.sql", "database/seed.sql"):
                    db.execute((ROOT/seed).read_text())
            yield url
        finally:
            if (data/"postmaster.pid").exists():
                subprocess.run([ctl, "-D", data, "-m", "fast", "-w", "stop"],
                               check=True, stdout=subprocess.DEVNULL)


@contextlib.contextmanager
def database(migrate):
    # Inherited PGHOSTADDR or PGSERVICE can otherwise override a validated DSN.
    for key in list(os.environ):
        if key.startswith("PG") and key != "PG_BINDIR":
            del os.environ[key]
    source = cluster(migrate) if migrate else contextlib.nullcontext(
        local_url(os.environ["LOAD_DATABASE_URL"]))
    with source as url, psycopg.connect(url, autocommit=True, connect_timeout=5) as db:
        db.execute("SET search_path=link,public")
        db.execute("SET statement_timeout='10s'")
        ready, = db.execute("""SELECT current_database()='link_load'
            AND (inet_server_addr() IS NULL OR inet_server_addr() IN ('127.0.0.1','::1'))
            AND (SELECT environment='synthetic' FROM deployment_guard WHERE singleton)
            AND (SELECT count(*)=2 FROM accounts WHERE mobile IN ('test:owner','test:customer'))
            AND NOT EXISTS(SELECT FROM accounts WHERE mobile NOT LIKE 'test:%')
            AND NOT EXISTS(SELECT FROM pg_stat_activity
                WHERE datname=current_database() AND backend_type='client backend'
                AND pid<>pg_backend_pid())
            AND pg_try_advisory_lock(21915, 100)""").fetchone()
        require(ready, "only an unused isolated synthetic link_load database is eligible")
        yield db, url


@contextlib.contextmanager
def process(binary, dsn, pool, **extra):
    # Do not copy provider secrets or telemetry exporters into these processes.
    env = {"LINK_MODE": "synthetic", "LINK_ENV": "test", "DATABASE_URL": dsn,
           "MAX_CONNS": str(pool), "GOMAXPROCS": "2", "GOMEMLIMIT": "96MiB", **extra}
    child = subprocess.Popen([binary], env=env, cwd=ROOT, stdout=subprocess.DEVNULL,
                             stderr=subprocess.DEVNULL)
    try:
        yield child
    finally:
        if child.poll() is None:
            child.terminate()
            try:
                child.wait(timeout=5)
            except subprocess.TimeoutExpired:
                child.kill()
                child.wait()


def process_usage(children):
    # /proc counters cover the actual API and worker PIDs, not other host jobs.
    ticks = rss = 0
    for child in children:
        require(child.poll() is None, "API or worker exited")
        stat = Path(f"/proc/{child.pid}/stat").read_text().rsplit(")", 1)[1].split()
        ticks += int(stat[11]) + int(stat[12])
        rss += int(stat[21]) * os.sysconf("SC_PAGE_SIZE")
    require(rss < MAX_RSS_BYTES, "child RSS ceiling reached")
    return ticks / os.sysconf("SC_CLK_TCK"), rss


class Monitor:
    def __init__(self, db, children, now):
        self.db, self.children, self.now = db, children, now
        self.pending = {}
        self.queue_max = self.age_max = self.connections = self.waiters = 0
        self.probes = self.rss = 0
        self.cpu, _ = process_usage(children)
        self.next_size_check = 0
        self.database_bytes = 0

    def poll(self):
        current = time.monotonic()
        if current >= self.next_size_check:
            self.database_bytes, = self.db.execute(
                "SELECT pg_database_size(current_database())").fetchone()
            require(self.database_bytes < MAX_DATABASE_BYTES, "database size ceiling reached")
            self.next_size_check = current + 5
        peers, waiting = self.db.execute("""SELECT count(*), count(*) FILTER
            (WHERE wait_event_type='Lock') FROM pg_stat_activity WHERE datname=current_database()
            AND backend_type='client backend' AND pid<>pg_backend_pid()""").fetchone()
        require(peers <= API_POOL + WORKER_POOL, "database pool budget exceeded")
        self.connections = max(self.connections, peers)
        self.waiters = max(self.waiters, waiting)
        # The product clock is frozen. Estimate age from the first observation
        # of each unfinished event on the monotonic clock instead of subtracting
        # two identical domain timestamps.
        ready = self.db.execute("""SELECT id FROM outbox WHERE done_at IS NULL
                                    AND due<=%s LIMIT %s""", (self.now, MAX_QUEUE)).fetchall()
        self.pending = {key: self.pending.get(key, current) for key, in ready}
        age = current - min(self.pending.values(), default=current)
        require(len(ready) < MAX_QUEUE and age < MAX_QUEUE_AGE, "worker backlog ceiling reached")
        self.queue_max = max(self.queue_max, len(ready))
        self.age_max = max(self.age_max, age)
        _, rss = process_usage(self.children)
        self.rss = max(self.rss, rss)
        self.probes += 1
        return len(ready)

    def finish(self):
        cpu, _ = process_usage(self.children)
        before = time.monotonic()
        pending = self.poll()
        while self.pending:
            require(time.monotonic()-before < MAX_QUEUE_AGE, "worker did not drain")
            time.sleep(.1)
            self.poll()
        return {"db_probes": self.probes, "db_connections_peak": self.connections,
                "db_lock_waiters_peak": self.waiters, "database_bytes": self.database_bytes,
                "children_rss_peak_bytes": self.rss, "children_cpu_s": round(cpu-self.cpu, 3),
                "queue_peak": self.queue_max, "queue_observed_age_peak_s": round(self.age_max, 3),
                "pending_before_drain": pending, "drain_s": round(time.monotonic()-before, 3)}
