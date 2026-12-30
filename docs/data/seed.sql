-- Synthetic data. Fresh isolated DB only. Never connect these accounts to delivery providers.
BEGIN;
SET LOCAL search_path=link,public;
INSERT INTO accounts VALUES (1,'test:owner',now()),(2,'test:customer',now()),(3,'test:second',now()),(4,'test:admin',now());
INSERT INTO businesses(id,owner_id,slug,name,category,address,lat,lon,published,calendar_open) VALUES (1,1,'ava','استودیو آوا','salon','تهران، نشانی نمونه',35.72,51.4,true,true),(2,3,'ink','طرح','tattoo',null,null,null,false,false);
INSERT INTO specialists VALUES (1,1,1,true),(2,2,3,true);
INSERT INTO services VALUES(1,1,'اصلاح مو','نمونه',true);
INSERT INTO offerings VALUES (1,1,1,45,4500000,1);
INSERT INTO hours SELECT 1,1,i,int4range(540,1020) FROM generate_series(0,5) i;
INSERT INTO exceptions VALUES(1,1,'2027-01-05','[]');
INSERT INTO forms VALUES (1,1,'[{"key":"design","label":"شرح طرح","kind":"text","required":true}]',true);
INSERT INTO requests(bid,sid,id,customer,form_version,answers,state) VALUES(1,1,1,2,1,'{"design":"خط ظریف"}','offered');
INSERT INTO slots VALUES (1,1,1,'[2027-01-03 12:30Z,2027-01-03 13:15Z)','booked',null),(1,1,2,'[2027-01-04 10:00Z,2027-01-04 12:00Z)','hold','2027-01-04 09:00Z'),(1,1,3,'[2026-12-01 10:00Z,2026-12-01 10:45Z)','booked',null);
INSERT INTO bookings VALUES (1,1,1,2,1,1,null,'{"title":"اصلاح مو","rial":4500000}',1,'confirmed'),(1,1,2,2,3,1,null,'{"title":"اصلاح مو","rial":4500000}',1,'done');
INSERT INTO proposals VALUES (1,1,1,1,1,null,2,'{"rial":30000000,"minutes":120}','2027-01-04 09:00Z','open');
INSERT INTO reviews VALUES(1,1,2,5,'عالی بود','ممنون',false,true);
INSERT INTO media VALUES (1,gen_random_uuid(),1,'post','test/placeholder',true);
INSERT INTO posts(bid,image,caption,visible) SELECT bid,id,'نمونه',true FROM media;
INSERT INTO rules VALUES (1,'نمونه‌ممنوع','word',true,1),(2,'mockblock','sequence',true,1);
INSERT INTO admin_rights VALUES(4,'moderate');
INSERT INTO tariffs VALUES('month',1,9900000,true),('year',1,60000000,true);
INSERT INTO orders(id,bid,term,version,rial,status) VALUES('00000000-0000-4000-8000-000000000001',1,'month',1,9900000,'paid'),('00000000-0000-4000-8000-000000000002',1,'year',1,60000000,'checking');
INSERT INTO attempts SELECT id,id,CASE WHEN term='month' THEN 'vandar' ELSE 'zarinpal' END,term,status,now() FROM orders;
INSERT INTO receipts SELECT gateway,'test-ref',id,order_id,9900000 FROM attempts WHERE gateway='vandar';
INSERT INTO grants SELECT order_id,1,gateway,ref,'2026-12-15 00:00Z','2027-01-14 00:00Z' FROM receipts;
INSERT INTO outbox(id,topic,entity,payload) VALUES(gen_random_uuid(),'booking.confirmed','booking:1','{}');
INSERT INTO deliveries SELECT id,2,'inbox','account','sent',1,null FROM outbox;
INSERT INTO audit(actor,target,action,delta) VALUES(4,'rule:1','create','{}');
DO $$ DECLARE r record;
BEGIN
 FOR r IN SELECT table_name FROM information_schema.columns WHERE table_schema='link' AND is_identity='YES' LOOP
 EXECUTE format('ALTER TABLE link.%I ALTER COLUMN id RESTART WITH 100',r.table_name);
 END LOOP;
END $$;
COMMIT;
