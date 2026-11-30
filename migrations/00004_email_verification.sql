-- +goose Up
ALTER TABLE users
ADD COLUMN email_verified_at TIMESTAMPTZ;
CREATE TABLE email_verification_tokens(
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  token_hash TEXT NOT NULL UNIQUE,
  user_id UUID NOT NUll REFERENCES users (id) ON DELETE CASCADE,
  expires_at TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX email_verification_token_user_id_idx ON email_verification_tokens(user_id);
-- +goose Down
DROP INDEX email_verification_token_user_id_idx;
ALTER TABLE users DROP COLUMN email_verified_at;
DROP TABLE email_verification_tokens;
