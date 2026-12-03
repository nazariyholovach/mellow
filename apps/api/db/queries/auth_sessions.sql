-- name: GetAuthSessionByRefreshTokenHash :one
SELECT
  id,
  user_id
FROM auth_sessions
WHERE
  refresh_token_hash = ?
  AND revoked_at IS NULL
  AND expires_at > CURRENT_TIMESTAMP;

-- name: CreateAuthSession :exec
INSERT INTO auth_sessions (
  user_id,
  refresh_token_hash,
  expires_at
)
VALUES (?, ?, ?);

-- name: UpdateAuthSessionRefreshToken :exec
UPDATE auth_sessions
SET
  refresh_token_hash = ?,
  expires_at = ?
WHERE
  id = ?
  AND refresh_token_hash = ?
  AND revoked_at IS NULL
  AND expires_at > CURRENT_TIMESTAMP;

-- name: RevokeAuthSession :exec
UPDATE auth_sessions
SET revoked_at = CURRENT_TIMESTAMP
WHERE
  id = ?
  AND revoked_at IS NULL;
