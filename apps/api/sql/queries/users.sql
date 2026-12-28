-- name: GetUser :one
SELECT
	id,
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
	email,
	email_verified_at,
	created_at,
	updated_at
FROM
	users
WHERE
	email = $1
	AND deleted_at IS NULL
FOR UPDATE;


-- name: GetUserCredentialsByEmail :one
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
	users (email, password_hash)
VALUES
	($1, $2)
RETURNING
	id;


-- name: CreateVerifiedUser :one
INSERT INTO
	users (email, email_verified_at)
VALUES
	($1, NOW())
RETURNING
	id;


-- name: UpdateUserPassword :execrows
UPDATE users
SET
	password_hash = $1,
	updated_at = NOW()
WHERE
	id = $2
	AND deleted_at IS NULL;


-- name: VerifyUserEmail :execrows
UPDATE users
SET
	email_verified_at = NOW(),
	updated_at = NOW()
WHERE
	id = $1
	AND email_verified_at IS NULL
	AND deleted_at IS NULL;


-- name: VerifyUserEmailAndClearPassword :execrows
UPDATE users
SET
	password_hash = NULL,
	email_verified_at = NOW(),
	updated_at = NOW()
WHERE
	id = $1
	AND email_verified_at IS NULL
	AND deleted_at IS NULL;
