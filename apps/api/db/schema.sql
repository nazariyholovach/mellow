-- ============================================================
-- USERS
-- ============================================================
CREATE TABLE users (
	id BINARY(16) PRIMARY KEY DEFAULT(UUID_TO_BIN(UUID())),
	name VARCHAR(255) NOT NULL,
	email VARCHAR(255) NOT NULL UNIQUE,
	password_hash VARCHAR(255) NOT NULL,
	email_verified_at timestamp NULL,
	created_at timestamp NOT NULL default current_timestamp,
	updated_at timestamp NOT NULL default current_timestamp ON UPDATE current_timestamp,
	deleted_at timestamp NULL default NULL
);


CREATE TABLE email_verifications (
	id BINARY(16) PRIMARY KEY DEFAULT(UUID_TO_BIN(UUID())),
	user_id BINARY(16) NOT NULL UNIQUE,
	code_hash BINARY(32) NOT NULL,
	attempts SMALLINT UNSIGNED NOT NULL default 0,
	resend_count SMALLINT UNSIGNED NOT NULL default 0,
	last_sent_at timestamp NOT NULL default current_timestamp,
	expires_at timestamp NOT NULL,
	created_at timestamp NOT NULL default current_timestamp,
	CONSTRAINT fk_email_verifications_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);


-- TODO: Add a table for the email change request.
CREATE TABLE auth_sessions (
	id BINARY(16) PRIMARY KEY DEFAULT(UUID_TO_BIN(UUID())),
	user_id BINARY(16) NOT NULL,
	refresh_token_hash BINARY(32) NOT NULL UNIQUE,
	expires_at timestamp NOT NULL,
	revoked_at timestamp NULL default NULL,
	created_at timestamp NOT NULL default current_timestamp,
	CONSTRAINT fk_auth_sessions_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);
