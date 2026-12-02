-- +goose Up
ALTER TABLE sessions
ADD COLUMN user_agent TEXT NOT NULL DEFAULT '',
  ADD COLUMN ip TEXT NOT NULL DEFAULT '',
  ADD COLUMN last_used_at timestamptz NOT NULL DEFAULT now();
-- +goose Down
ALTER TABLE sessions DROP COLUMN user_agent,
  DROP COLUMN ip,
  DROP COLUMN last_used_at;
