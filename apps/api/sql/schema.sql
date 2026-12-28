-- ============================================================
-- USERS
-- ============================================================
CREATE TABLE users (
	id UUID PRIMARY KEY DEFAULT UUIDV7(),
	email VARCHAR(255) NOT NULL UNIQUE,
	password_hash VARCHAR(255) NULL,
	email_verified_at TIMESTAMPTZ NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	deleted_at TIMESTAMPTZ NULL DEFAULT NULL
);


CREATE TABLE email_verifications (
	id UUID PRIMARY KEY DEFAULT UUIDV7(),
	user_id UUID NOT NULL UNIQUE,
	code_hash bytea NOT NULL,
	attempts SMALLINT NOT NULL DEFAULT 0 CHECK (attempts >= 0),
	resend_count SMALLINT NOT NULL DEFAULT 0 CHECK (resend_count >= 0),
	last_sent_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	expires_at TIMESTAMPTZ NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	CONSTRAINT fk_email_verifications_user FOREIGN key (user_id) REFERENCES users (id) ON DELETE CASCADE
);


-- TODO: Add a table for the email change request.
CREATE TABLE auth_sessions (
	id UUID PRIMARY KEY DEFAULT UUIDV7(),
	user_id UUID NOT NULL,
	refresh_token_hash bytea NOT NULL UNIQUE,
	expires_at TIMESTAMPTZ NOT NULL,
	revoked_at TIMESTAMPTZ NULL DEFAULT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	CONSTRAINT fk_auth_sessions_user FOREIGN key (user_id) REFERENCES users (id) ON DELETE CASCADE
);


CREATE INDEX idx_auth_sessions_active_user_id ON auth_sessions (user_id)
WHERE
	revoked_at IS NULL;


CREATE TYPE oauth_provider AS ENUM('google');


CREATE TABLE oauth_accounts (
	id UUID PRIMARY KEY DEFAULT UUIDV7(),
	user_id UUID NOT NULL,
	provider oauth_provider NOT NULL,
	provider_user_id VARCHAR(255) NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	UNIQUE (provider, provider_user_id),
	UNIQUE (user_id, provider),
	CONSTRAINT fk_oauth_accounts_user FOREIGN key (user_id) REFERENCES users (id) ON DELETE CASCADE
);
