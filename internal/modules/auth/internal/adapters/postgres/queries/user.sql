-- name: CreateUser :one
INSERT INTO users (email, password_hash)
VALUES ($1, $2)
RETURNING id,
  email,
  created_at,
  updated_at,
  email_verified_at;
-- name: GetUserByEmail :one
SELECT id,
  email,
  password_hash,
  created_at,
  updated_at,
  email_verified_at
FROM users
WHERE email = $1;
-- name: GetUserByID :one
SELECT id,
  email,
  password_hash,
  created_at,
  updated_at,
  email_verified_at
FROM users
WHERE id = $1;
-- name: UpdateUserPasswordHash :execrows
UPDATE users
SET password_hash = $2
WHERE id = $1;
-- name: MarkUserEmailVerified :exec
UPDATE users
SET email_verified_at = COALESCE(email_verified_at, now())
WHERE id = $1;
-- name: DeleteUser :execrows
DELETE FROM users
WHERE id = $1;
