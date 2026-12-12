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
	id = $1
	AND deleted_at IS NULL;


-- name: GetUserByEmail :one
SELECT
	id,
	password_hash
FROM
	users
WHERE
	email = $1
	AND deleted_at IS NULL;


-- name: CreateUser :one
INSERT INTO
	users (name, email, password_hash)
VALUES
	($1, $2, $3)
RETURNING
	id;


-- name: UpdateUser :exec
UPDATE users
SET
	name = $1,
	updated_at = NOW()
WHERE
	id = $2
	AND deleted_at IS NULL;


-- name: UpdateUserPassword :exec
UPDATE users
SET
	password_hash = $1,
	updated_at = NOW()
WHERE
	id = $2
	AND deleted_at IS NULL;


-- name: VerifyUserEmail :exec
UPDATE users
SET
	email_verified_at = NOW(),
	updated_at = NOW()
WHERE
	id = $1
	AND email_verified_at IS NULL
	AND deleted_at IS NULL;
