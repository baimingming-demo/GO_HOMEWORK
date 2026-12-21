-- MySQL conversion of crud_sqlite.db
-- Target database: testdb
-- Character set: utf8mb4
-- Datetime values retain their original local wall-clock time; timezone suffixes are removed

CREATE DATABASE IF NOT EXISTS `testdb`
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_unicode_ci;
USE `testdb`;

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

DROP TABLE IF EXISTS `users`;
CREATE TABLE `users` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name` TEXT DEFAULT NULL,
  `email` VARCHAR(128) DEFAULT NULL,
  `age` TINYINT UNSIGNED DEFAULT NULL,
  `status` VARCHAR(32) DEFAULT NULL,
  `created_at` DATETIME(6) DEFAULT NULL,
  `updated_at` DATETIME(6) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_users_email` (`email`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT INTO `users` (`id`, `name`, `email`, `age`, `status`, `created_at`, `updated_at`) VALUES
  (1, 'Alice', 'alice@example.com', 31, 'vip', '2025-11-17 16:56:49.605708', '2025-11-17 17:15:36.776601'),
  (3, 'Alice2', 'alice2@example.com', 28, 'pending_review', '2025-11-17 16:56:49.605708', '2025-11-17 17:17:34.446278'),
  (4, 'Alice3', 'alice3@example.com', 28, 'pending_review', '2025-11-17 16:56:49.605708', '2025-11-17 17:17:34.446278'),
  (5, 'Bob', 'bob@example.com', 31, 'active', '2025-11-17 16:56:49.605708', '2025-11-17 16:56:49.605708'),
  (6, 'Bob1', 'bob1@example.com', 32, 'active', '2025-11-17 16:56:49.605708', '2025-11-17 16:56:49.605708'),
  (7, 'Bob2', 'bob2@example.com', 33, 'pending_review', '2025-11-17 16:56:49.605708', '2025-11-17 17:17:34.446278'),
  (8, 'Bob3', 'bob3example.com', 34, 'pending_review', '2025-11-17 16:56:49.605708', '2025-11-17 17:17:34.446278');

SET FOREIGN_KEY_CHECKS = 1;
