-- +goose Up
CREATE INDEX email_verification_codes_expires_at_idx ON email_verification_codes (expires_at);
CREATE INDEX reset_password_codes_expires_at_idx ON reset_password_codes (expires_at);
-- +goose Down
DROP INDEX email_verification_codes_expires_at_idx;
DROP INDEX password_reset_codes_expires_at_idx;
