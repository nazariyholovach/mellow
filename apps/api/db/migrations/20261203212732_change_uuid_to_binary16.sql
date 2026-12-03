-- Drop the FK so the referencing and referenced columns can change type
ALTER TABLE `email_verifications` DROP FOREIGN KEY `fk_email_verifications_user`;
-- Switch UUID columns to VARBINARY so existing text UUIDs can be rewritten as bytes
ALTER TABLE `users` MODIFY COLUMN `id` varbinary(36) NOT NULL;
ALTER TABLE `email_verifications` MODIFY COLUMN `id` varbinary(36) NOT NULL, MODIFY COLUMN `user_id` varbinary(36) NOT NULL;
-- Convert existing text UUIDs to their 16-byte binary form
UPDATE `users` SET `id` = UUID_TO_BIN(`id`);
UPDATE `email_verifications` SET `id` = UUID_TO_BIN(`id`), `user_id` = UUID_TO_BIN(`user_id`);
-- Modify "users" table
ALTER TABLE `users` MODIFY COLUMN `id` binary(16) NOT NULL DEFAULT (uuid_to_bin(uuid()));
-- Modify "email_verifications" table
ALTER TABLE `email_verifications` MODIFY COLUMN `id` binary(16) NOT NULL DEFAULT (uuid_to_bin(uuid())), MODIFY COLUMN `user_id` binary(16) NOT NULL;
-- Restore the FK
ALTER TABLE `email_verifications` ADD CONSTRAINT `fk_email_verifications_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON UPDATE NO ACTION ON DELETE CASCADE;
