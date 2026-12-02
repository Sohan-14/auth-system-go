-- name: CreateSession :one
INSERT INTO sessions (token_hash, user_id, expires_at, user_agent, ip)
VALUES ($1, $2, $3, $4, $5)
RETURNING id,
  user_id,
  user_agent,
  ip,
  created_at,
  expires_at,
  last_used_at;
-- name: GetSessionByTokenHash :one
SELECT s.id,
  s.token_hash,
  s.user_id,
  s.created_at,
  s.expires_at,
  s.last_used_at,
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
-- name: TouchSession :exec
UPDATE sessions
SET last_used_at = now()
WHERE token_hash = $1;
-- name: ListUserSessions :many
SELECT id,
  user_agent,
  ip,
  created_at,
  expires_at,
  last_used_at
FROM sessions
WHERE user_id = $1
  AND expires_at > now()
ORDER BY last_used_at DESC,
  created_at DESC;
-- name: DeleteUserSessionByID :execrows
DELETE FROM sessions
WHERE id = $1
  AND user_id = $2;
