-- +goose Up
SET LOCAL search_path=link,public;
ALTER TABLE challenges
    ADD otp_digest bytea,
    ADD otp_ciphertext bytea,
    ADD otp_state text,
    ADD otp_tries int NOT NULL DEFAULT 0,
    ADD sent_at timestamptz;
CREATE INDEX challenges_mobile_expires ON challenges(mobile,expires DESC);
ALTER TABLE devices ADD token_cipher bytea;
UPDATE devices SET token_ref='revoked:'||id::text WHERE disabled_at IS NOT NULL;
ALTER TABLE sessions ADD admin boolean NOT NULL DEFAULT false;
CREATE TABLE admin_identities(
    actor bigint PRIMARY KEY REFERENCES accounts,
    login text UNIQUE NOT NULL CHECK(login ~ '^[a-z0-9._-]{1,128}$'),
    password_hash bytea NOT NULL,
    totp_secret bytea NOT NULL,
    last_step bigint NOT NULL DEFAULT -1,
    enabled boolean NOT NULL DEFAULT true
);
-- +goose Down
SET LOCAL search_path=link,public;
-- Never convert a privileged session to a customer session on downgrade.
UPDATE sessions SET revoked_at=now() WHERE admin AND revoked_at IS NULL;
UPDATE challenges SET used=true WHERE otp_digest IS NOT NULL;
DROP TABLE admin_identities;
ALTER TABLE sessions DROP COLUMN admin;
ALTER TABLE devices DROP COLUMN token_cipher;
DROP INDEX challenges_mobile_expires;
ALTER TABLE challenges DROP COLUMN otp_digest,DROP COLUMN otp_ciphertext,
    DROP COLUMN otp_state,DROP COLUMN otp_tries,DROP COLUMN sent_at;
