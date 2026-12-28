-- Create enum type "oauth_provider"
CREATE TYPE "oauth_provider" AS ENUM ('google');
-- Modify "users" table
ALTER TABLE "users" ALTER COLUMN "password_hash" DROP NOT NULL;
-- Create "oauth_accounts" table
CREATE TABLE "oauth_accounts" (
  "id" uuid NOT NULL DEFAULT uuidv7(),
  "user_id" uuid NOT NULL,
  "provider" "oauth_provider" NOT NULL,
  "provider_user_id" character varying(255) NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "oauth_accounts_provider_provider_user_id_key" UNIQUE ("provider", "provider_user_id"),
  CONSTRAINT "oauth_accounts_user_id_provider_key" UNIQUE ("user_id", "provider"),
  CONSTRAINT "fk_oauth_accounts_user" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
