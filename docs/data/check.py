"""Run once in a fresh disposable database after schema.sql. PG* variables select the database."""
import psycopg, threading
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
def connect():
    db=psycopg.connect('',autocommit=True)
    db.execute('set search_path=link,public')
    return db
db=connect()
db.execute(Path(__file__).with_name('seed.sql').read_text())
print(db.execute('show server_version').fetchone()[0], 'seed OK')
def blocked(sql, code):
    try: db.execute(sql)
    except psycopg.Error as error:
        assert error.sqlstate==code, error
        print(code,'rejected',sql[:43])
    else: raise AssertionError(sql)
blocked('insert into grants select * from grants','23505')
blocked('insert into receipts select * from receipts','23505')
blocked("insert into orders(id,bid,term,version,rial,status) values(gen_random_uuid(),1,'month',1,1,'pending')",'23503')
blocked("insert into offerings values(1,2,1,45,4500000,1)",'23503')
blocked("insert into slots(bid,sid,span,kind) values(1,1,'[2027-01-04 10:30Z,2027-01-04 11:00Z)','booked')",'23P01')
db.execute("insert into slots(bid,sid,span,kind) values(1,1,'[2027-01-03 13:15Z,2027-01-03 13:30Z)','booked')")
barrier=threading.Barrier(8)
def race(i):
    with connect() as conn:
        barrier.wait(timeout=10)
        try:
            with conn.transaction():
                conn.execute("select id from specialists where bid=1 and id=1 for update")
                conn.execute("insert into slots(bid,sid,span,kind) values(1,1,'[2027-01-06 09:00Z,2027-01-06 09:45Z)','booked')")
            return True
        except psycopg.errors.ExclusionViolation: return False
with ThreadPoolExecutor(8) as pool:
    assert sum(pool.map(race,range(8)))==1
print('Adjacent slot OK. Same interval, 8 connections, 1 winner.')
try:
    with db.transaction():
        db.execute("update slots set kind='released' where id=1")
        db.execute("insert into slots(bid,sid,span,kind) values(1,1,'[2027-01-06 09:05Z,2027-01-06 09:55Z)','booked')")
except psycopg.errors.ExclusionViolation: pass
assert db.execute('select kind from slots where id=1').fetchone()==('booked',)
print('Failed move restored original occupancy.')
