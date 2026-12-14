-- name: GetEmailVerification :one
SELECT
	id,
	user_id,
	attempts,
	resend_count,
	last_sent_at,
	expires_at
FROM
	email_verifications
WHERE
	user_id = $1;


-- name: CreateEmailVerification :one
INSERT INTO
	email_verifications (user_id, code_hash, expires_at)
VALUES
	($1, $2, $3)
RETURNING
	id,
	user_id,
	attempts,
	resend_count,
	last_sent_at,
	expires_at;


-- name: UpdateEmailVerificationCode :one
UPDATE email_verifications
SET
	code_hash = $1,
	attempts = 0,
	resend_count = resend_count + 1,
	last_sent_at = NOW(),
	expires_at = $2
WHERE
	user_id = $3
RETURNING
	id,
	user_id,
	attempts,
	resend_count,
	last_sent_at,
	expires_at;


-- name: IncrementEmailVerificationAttempts :one
UPDATE email_verifications
SET
	attempts = attempts + 1
WHERE
	user_id = $1
	AND attempts < 5
	AND expires_at > NOW()
RETURNING
	code_hash,
	attempts;


-- name: DeleteEmailVerification :exec
DELETE FROM email_verifications
WHERE
	user_id = $1;
