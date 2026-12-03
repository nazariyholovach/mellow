-- name: GetEmailVerification :one
SELECT
  id,
  user_id,
  code_hash,
  attempts,
  resend_count,
  last_sent_at,
  expires_at
FROM email_verifications
WHERE user_id = ?;

-- name: CreateEmailVerification :exec
INSERT INTO email_verifications (
  user_id,
  code_hash,
  expires_at
)
VALUES (?, ?, ?);

-- name: UpdateEmailVerificationCode :exec
UPDATE email_verifications
SET
  code_hash = ?,
  attempts = 0,
  resend_count = resend_count + 1,
  last_sent_at = CURRENT_TIMESTAMP,
  expires_at = ?
WHERE user_id = ?;

-- name: IncrementEmailVerificationAttempts :exec
UPDATE email_verifications
SET attempts = attempts + 1
WHERE
  user_id = ?
  AND attempts < 5;

-- name: DeleteEmailVerification :exec
DELETE FROM email_verifications
WHERE user_id = ?;
