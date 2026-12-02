-- Stores a fresh code, replacing an older one and resetting its attempts.
-- name: SaveEmailVerificationCode :execrows
INSERT INTO email_verification_codes (user_id, code_hash, expires_at)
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
WHERE email_verification_codes.created_at < now() - (
    sqlc.arg(cooldown_seconds)::int * interval '1 second'
  );
-- Stores a fresh code only if the user has no usable one: none, expired, or
-- out of attempts. One row affected means a code was stored.
-- name: EnsureEmailVerificationCode :execrows
INSERT INTO email_verification_codes (user_id, code_hash, expires_at)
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
WHERE email_verification_codes.expires_at <= now()
  OR email_verification_codes.attempts >= sqlc.arg(max_attempts)::int;
-- Counts one attempt and returns the stored hash. The row is locked while it
-- is updated, so concurrent guesses can never exceed max_attempts in total.
-- name: TakeEmailVerificationAttempt :one
UPDATE email_verification_codes
SET attempts = attempts + 1
WHERE user_id = sqlc.arg(user_id)
  AND expires_at > now()
  AND attempts < sqlc.arg(max_attempts)::int
RETURNING code_hash;
-- name: DeleteEmailVerificationCode :exec
DELETE FROM email_verification_codes
WHERE user_id = $1;
-- name: DeleteExpiredEmailVerificationCodes :execrows
DELETE FROM email_verification_codes
WHERE user_id IN (
    SELECT user_id
    FROM email_verification_codes
    WHERE expires_at < now()
    LIMIT sqlc.arg(batch_size)::int
  );
