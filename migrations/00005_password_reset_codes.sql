-- +goose Up
CREATE TABLE password_reset_codes(
  user_id uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
  code_hash TEXT NOT NULL,
  attempts INTEGER NOT NULL DEFAULT 0,
  expires_at TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX password_reset_codes_user_id_idx ON password_reset_codes(user_id);
-- +goose Down
DROP INDEX password_reset_codes_user_id_idx;
DROP TABLE password_reset_codes;
