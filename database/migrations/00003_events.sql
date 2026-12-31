-- +goose Up
CREATE TABLE link.product_events(event uuid primary key, name text NOT NULL, category text NOT NULL, device text NOT NULL, source text NOT NULL, at timestamptz NOT NULL);
CREATE INDEX event_time ON link.product_events(at);
-- +goose Down
DROP TABLE link.product_events;
