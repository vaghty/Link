-- +goose Up
SET LOCAL search_path=link,public;
ALTER TABLE reviews ADD version int NOT NULL DEFAULT 1;
ALTER TABLE requests ADD reason text;
ALTER TABLE bookings ADD cancel_reason text;
ALTER TABLE posts ADD version int NOT NULL DEFAULT 1, ADD deleted boolean NOT NULL DEFAULT false;
ALTER TABLE attempts ADD tries int NOT NULL DEFAULT 0, ADD next_check timestamptz, ADD lease_until timestamptz, ADD lease_id uuid, ADD redirect text;
CREATE UNIQUE INDEX one_open_order ON orders(bid) WHERE status IN ('pending','checking','review');
ALTER TABLE outbox ADD recipient bigint REFERENCES accounts, ADD lease_id uuid;
CREATE TABLE challenges(id uuid PRIMARY KEY, intent uuid UNIQUE NOT NULL, mobile text NOT NULL, browser uuid NOT NULL, expires timestamptz NOT NULL, used boolean NOT NULL DEFAULT false, tries int NOT NULL DEFAULT 0);
CREATE TABLE limits(bucket text PRIMARY KEY, hits int NOT NULL, until_at timestamptz NOT NULL);
CREATE TABLE blobs(media_id uuid PRIMARY KEY REFERENCES media(id), mime text NOT NULL, size int NOT NULL, expires timestamptz NOT NULL, content bytea);
CREATE TABLE links(id uuid PRIMARY KEY, media_id uuid REFERENCES media(id), session_id uuid REFERENCES sessions(id), expires timestamptz NOT NULL);
ALTER TABLE rules ADD normalization int NOT NULL DEFAULT 1;
-- +goose Down
SET LOCAL search_path=link,public;
ALTER TABLE rules DROP COLUMN normalization;
DROP TABLE links,blobs,limits,challenges;
ALTER TABLE outbox DROP COLUMN lease_id, DROP COLUMN recipient;
DROP INDEX one_open_order;
ALTER TABLE attempts DROP COLUMN tries,DROP COLUMN next_check,DROP COLUMN lease_until,DROP COLUMN lease_id,DROP COLUMN redirect;
ALTER TABLE posts DROP COLUMN deleted,DROP COLUMN version;
ALTER TABLE bookings DROP COLUMN cancel_reason;
ALTER TABLE requests DROP COLUMN reason;
ALTER TABLE reviews DROP COLUMN version;
