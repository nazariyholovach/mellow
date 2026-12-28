-- Create index "idx_auth_sessions_active_user_id" to table: "auth_sessions"
CREATE INDEX "idx_auth_sessions_active_user_id" ON "auth_sessions" ("user_id") WHERE (revoked_at IS NULL);
