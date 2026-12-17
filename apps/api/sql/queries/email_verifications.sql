-- name: GetEmailVerificationByUserID :one
SELECT
	u.id,
	u.email,
	u.email_verified_at,
	ev.resend_count,
	ev.last_sent_at
FROM
	users u
	LEFT JOIN email_verifications ev ON ev.user_id = u.id
WHERE
	u.id = $1
	AND u.deleted_at IS NULL;


-- name: CreateEmailVerification :exec
INSERT INTO
	email_verifications (user_id, code_hash, expires_at)
VALUES
	($1, $2, $3);


-- name: UpdateEmailVerificationCodeByUserID :execrows
UPDATE email_verifications
SET
	code_hash = $1,
	attempts = 0,
	resend_count = resend_count + 1,
	last_sent_at = $2,
	expires_at = $3
WHERE
	user_id = $4
	AND resend_count = $5;


-- name: IncrementEmailVerificationAttemptsByUserID :one
UPDATE email_verifications
SET
	attempts = attempts + 1
WHERE
	user_id = $1
	AND attempts < 5
	AND expires_at > NOW()
RETURNING
	code_hash;


-- name: DeleteEmailVerificationByUserID :exec
DELETE FROM email_verifications
WHERE
	user_id = $1;
