-- name: GetAuthSessionByRefreshTokenHash :one
SELECT
	id,
	user_id
FROM
	auth_sessions
WHERE
	refresh_token_hash = $1
	AND revoked_at IS NULL
	AND expires_at > NOW();


-- name: CreateAuthSession :exec
INSERT INTO
	auth_sessions (user_id, refresh_token_hash, expires_at)
VALUES
	($1, $2, $3);


-- name: CreateAuthSessionByPasswordHash :execrows
INSERT INTO
	auth_sessions (user_id, refresh_token_hash, expires_at)
SELECT
	u.id,
	$2,
	$3
FROM
	users u
WHERE
	u.id = $1
	AND u.password_hash = $4
	AND u.deleted_at IS NULL
FOR SHARE;


-- name: UpdateAuthSessionRefreshToken :execrows
UPDATE auth_sessions
SET
	refresh_token_hash = $1,
	expires_at = $2
WHERE
	id = $3
	AND refresh_token_hash = $4
	AND revoked_at IS NULL
	AND expires_at > NOW();


-- name: RevokeAuthSessionByRefreshTokenHash :exec
UPDATE auth_sessions
SET
	revoked_at = NOW()
WHERE
	refresh_token_hash = $1
	AND revoked_at IS NULL;


-- name: RevokeAuthSessionsByUserID :exec
UPDATE auth_sessions
SET
	revoked_at = NOW()
WHERE
	user_id = $1
	AND revoked_at IS NULL;
