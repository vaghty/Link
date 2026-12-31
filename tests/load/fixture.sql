-- Populate a new namespace in a disposable, already migrated synthetic DB.
-- No clean-up DELETE or reset: separate runs may retain a complete event trail.
CREATE TEMP TABLE sample AS
SELECT i, nextval('businesses_id_seq') AS bid,
       nextval('specialists_id_seq') AS sid,
       nextval('services_id_seq') AS service,
       'bench-' || substr(replace(gen_random_uuid()::text,'-',''),1,18) AS slug,
       gen_random_uuid() AS payment
FROM generate_series(0,99) i;
INSERT INTO businesses(id,owner_id,slug,name,category,address,lat,lon,published,calendar_open)
SELECT bid,1,slug,'آرایشگاه آزمایشی '||i,'salon','نشانی آزمایشی',35.74,51.45,true,true FROM sample;
INSERT INTO specialists(bid,id,actor) SELECT bid,sid,1 FROM sample;
INSERT INTO services(bid,id,title) SELECT bid,service,'اصلاح مو' FROM sample;
INSERT INTO offerings(bid,sid,service,minutes,rial) SELECT bid,sid,service,30,4500000 FROM sample;
INSERT INTO forms(bid,version,questions,active)
SELECT bid,1,'[{"key":"design","label":"شرح طرح","kind":"text","required":true}]',true FROM sample;
INSERT INTO hours(bid,sid,weekday,local_minutes)
SELECT bid,sid,weekday,int4range(480+15*(i%4),1080-15*(i%3))
FROM sample CROSS JOIN generate_series(0,6) weekday;
INSERT INTO orders(id,bid,term,version,rial,status)
SELECT payment,bid,'year',1,60000000,'paid' FROM sample;
INSERT INTO attempts(id,order_id,gateway,provider_id,state)
SELECT payment,payment,'vandar',slug,'paid' FROM sample;
INSERT INTO receipts(gateway,ref,attempt,order_id,verified_rial)
SELECT 'vandar',slug,payment,payment,60000000 FROM sample;
INSERT INTO grants(order_id,bid,gateway,ref,starts,ends)
SELECT payment,bid,'vandar',slug,'2027-01-01 00:00Z','2028-01-01 00:00Z' FROM sample;
