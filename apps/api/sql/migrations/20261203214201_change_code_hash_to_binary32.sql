-- Modify "email_verifications" table
ALTER TABLE `email_verifications` MODIFY COLUMN `code_hash` binary(32) NOT NULL;
