-- +goose Up
SET LOCAL search_path=link,public;
-- Only internal classifications may be retained. Provider details can contain PII.
ALTER TABLE deliveries ADD failure_code text CHECK (failure_code IN
 ('transport_unknown','provider_rejected','retry_exhausted','unregistered','stale'));
-- +goose Down
SET LOCAL search_path=link,public;
ALTER TABLE deliveries DROP COLUMN failure_code;
