-- name: GetUserIDByOAuthAccount :one
SELECT
	u.id
FROM
	oauth_accounts oa
	JOIN users u ON u.id = oa.user_id
WHERE
	oa.provider = $1
	AND oa.provider_user_id = $2
	AND u.deleted_at IS NULL;


-- name: CreateOAuthAccount :exec
INSERT INTO
	oauth_accounts (user_id, provider, provider_user_id)
VALUES
	($1, $2, $3);
