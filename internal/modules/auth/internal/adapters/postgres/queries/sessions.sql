-- name: CreateSession :one
INSERT INTO sessions (token_hash, user_id, expires_at)
VALUES ($1, $2, $3)
RETURNING id,
  user_id,
  created_at,
  expires_at;
-- name: GetSessionByTokenHash :one
SELECT *
FROM sessions
WHERE token_hash = $1
  AND expires_at > now();
-- name: DeleteSession :exec
DELETE FROM sessions
WHERE token_hash = $1;
-- name: DeleteUserSessions :exec
DELETE FROM sessions
WHERE user_id = $1;
-- name: DeleteUserSessionsExceptCurrent :exec
DELETE FROM sessions
WHERE user_id = $1
  AND token_hash != $2;
