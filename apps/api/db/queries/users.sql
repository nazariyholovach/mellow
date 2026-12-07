-- name: GetUser :one
SELECT
	id,
	name,
	email,
	email_verified_at,
	created_at,
	updated_at
FROM
	users
WHERE
	id = ?
	AND deleted_at is null;


-- name: GetUserByEmail :one
SELECT
	id,
	password_hash
FROM
	users
WHERE
	email = ?
	AND deleted_at is null;


-- name: CreateUser :execresult
INSERT INTO
	users (name, email, password_hash)
VALUES
	(?, ?, ?);


-- name: UpdateUser :exec
UPDATE users
SET
	name = ?
WHERE
	id = ?
	AND deleted_at is null;


-- name: UpdateUserPassword :exec
UPDATE users
SET
	password_hash = ?
WHERE
	id = ?
	AND deleted_at is null;


-- name: VerifyUserEmail :exec
UPDATE users
SET
	email_verified_at = current_timestamp
WHERE
	id = ?
	AND email_verified_at is null
	AND deleted_at is null;
