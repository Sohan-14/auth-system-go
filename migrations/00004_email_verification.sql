-- +goose Up
-- Add email_verified_at column add users table
ALTER TABLE users
ADD COLUMN email_verified_at TIMESTAMPTZ;
-- Create email_verification_codes table
CREATE TABLE email_verification_codes(
  user_id uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
  code_hash TEXT NOT NULL UNIQUE,
  attempts INTEGER NOT NULL DEFAULT 0,
  expires_at TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- Create index on user_id column
CREATE INDEX email_verification_code_user_id_idx ON email_verification_codes(user_id);
-- +goose Down
DROP INDEX email_verification_code_user_id_idx;
ALTER TABLE users DROP COLUMN email_verified_at;
DROP TABLE email_verification_codes;
