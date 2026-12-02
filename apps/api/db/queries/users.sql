-- name: GetUser :one
SELECT *
FROM users
WHERE id = ?
  AND deleted_at IS NULL;

-- name: GetUserByEmail :one
SELECT *
FROM users
WHERE email = ?
  AND deleted_at IS NULL;

-- name: ListUsers :many
SELECT *
FROM users
WHERE deleted_at IS NULL
ORDER BY created_at;

-- name: CreateUser :execresult
INSERT INTO users (name, email)
VALUES (?, ?);

-- name: UpdateUser :execresult
UPDATE users
SET name = ?,
    email = ?
WHERE id = ?
  AND deleted_at IS NULL;
