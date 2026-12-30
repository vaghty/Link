-- Extend docs/data/seed.sql only on a disposable synthetic development database.
BEGIN;
SET LOCAL search_path=link,public;
INSERT INTO accounts VALUES(5,'test:reader',now()),(6,'test:specialist',now());
INSERT INTO admin_rights VALUES(4,'business.read'),(4,'business.write'),(4,'service.write'),(4,'billing.read'),(4,'billing.reconcile'),(4,'pricing.write'),(4,'audit.read'),(5,'business.read'),(5,'billing.read');
INSERT INTO specialists(bid,id,actor) VALUES(1,3,6);
INSERT INTO offerings VALUES(1,3,1,60,5600000,1);
INSERT INTO hours SELECT 1,3,i,int4range(540,1020) FROM generate_series(0,5) i;
UPDATE rules SET original_text=normalized;
COMMIT;
