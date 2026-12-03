-- name: GetUser :one
SELECT
  id,
  name,
  email,
  email_verified_at,
  created_at,
  updated_at
FROM users
WHERE
  id = ?
  AND deleted_at IS NULL;

-- name: GetUserByEmail :one
SELECT
  id,
  password_hash
FROM users
WHERE
  email = ?
  AND deleted_at IS NULL;

-- name: CreateUser :execresult
INSERT INTO users (
  name,
  email,
  password_hash
)
VALUES (?, ?, ?);

-- name: UpdateUser :exec
UPDATE users
SET name = ?
WHERE
  id = ?
  AND deleted_at IS NULL;

-- name: UpdateUserPassword :exec
UPDATE users
SET password_hash = ?
WHERE
  id = ?
  AND deleted_at IS NULL;

-- name: VerifyUserEmail :exec
UPDATE users
SET email_verified_at = CURRENT_TIMESTAMP
WHERE
  id = ?
  AND email_verified_at IS NULL
  AND deleted_at IS NULL;

