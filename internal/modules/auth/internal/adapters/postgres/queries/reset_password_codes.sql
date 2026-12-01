-- Stores a fresh code, replacing an older one and resetting its attempts.
-- name: SavePasswordResetCode :execrows
INSERT INTO password_reset_codes(user_id, code_hash, expires_at)
VALUES (
    sqlc.arg(user_id),
    sqlc.arg(code_hash),
    sqlc.arg(expires_at)
  ) ON CONFLICT (user_id) DO
UPDATE
SET code_hash = EXCLUDED.code_hash,
  expires_at = EXCLUDED.expires_at,
  attempts = 0,
  created_at = now()
WHERE password_reset_codes.created_at < now() - (
    sqlc.arg(cooldown_seconds)::int * interval '1 second'
  );
-- Counts one attempt and returns the stored hash.
-- name: TakePasswordResetAttempt :one
UPDATE password_reset_codes
SET attempts = attempts + 1
WHERE user_id = sqlc.arg(user_id)
  AND expires_at > now()
  AND attempts < sqlc.arg(max_attempts)::int
RETURNING code_hash;
-- name: DeletePasswordResetCode :exec
DELETE FROM password_reset_codes
WHERE user_id = $1;
