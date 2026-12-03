-- Modify "users" table
ALTER TABLE `users` ADD COLUMN `password_hash` varchar(255) NOT NULL AFTER `email`, ADD COLUMN `email_verified_at` timestamp NULL AFTER `password_hash`;
