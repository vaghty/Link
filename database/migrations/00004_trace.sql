-- +goose Up
ALTER TABLE link.product_events ALTER COLUMN at SET DEFAULT now();
ALTER TABLE link.outbox ADD traceparent text;
-- +goose Down
ALTER TABLE link.outbox DROP COLUMN traceparent;
ALTER TABLE link.product_events ALTER COLUMN at DROP DEFAULT;
