-- +goose Up
CREATE TABLE sessions(
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  token_hash TEXT NOT NULL UNIQUE,
  expires_at TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX session_user_id_idx ON sessions(user_id);
CREATE INDEX sessions_expires_at_idx ON sessions (expires_at);
-- +goose Down
DROP INDEX sessions_expires_at_idx;
DROP INDEX session_user_id_idx;
DROP TABLE IF EXISTS sessions;
