-- name: CreateSession :one
INSERT INTO sessions (token_hash, user_id, expires_at)
VALUES ($1, $2, $3)
RETURNING id,
  user_id,
  created_at,
  expires_at;
-- name: GetSessionByTokenHash :one
SELECT s.id,
  s.token_hash,
  s.user_id,
  s.created_at,
  s.expires_at,
  (u.email_verified_at IS NOT NULL)::BOOLEAN AS email_verified
FROM sessions s
  JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1
  AND s.expires_at > now();
-- name: DeleteSession :execrows
DELETE FROM sessions
WHERE token_hash = $1;
-- name: DeleteUserSessions :execrows
DELETE FROM sessions
WHERE user_id = $1;
-- name: DeleteUserSessionsExceptCurrent :execrows
DELETE FROM sessions
WHERE user_id = $1
  AND token_hash <> $2;
-- name: DeleteExpiredSessions :execrows
DELETE FROM sessions
WHERE token_hash IN (
    SELECT token_hash
    FROM sessions
    WHERE expires_at < now()
    LIMIT sqlc.arg(batch_size)::int
  );
