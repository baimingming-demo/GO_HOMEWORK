-- MySQL conversion generated from query_sqlite.db
-- Schema, indexes, foreign keys, and all rows are included.
-- SQLite INTEGER values are mapped to BIGINT; indexed text columns use VARCHAR(255).
-- SQLite DATETIME timezone suffixes are removed because MySQL DATETIME stores no timezone.

CREATE DATABASE IF NOT EXISTS `query_db` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE `query_db`;
SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

CREATE TABLE IF NOT EXISTS `users` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name` TEXT,
  `email` VARCHAR(255),
  `age` BIGINT,
  `status` TEXT,
  `created_at` DATETIME(6),
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;


INSERT INTO `users` (`id`, `name`, `email`, `age`, `status`, `created_at`) VALUES
  (1, 'Alice', 'alice@example.com', 28, 'active', '2025-11-18 11:30:21.938212'),
  (2, 'Bob', 'bob@example.com', 35, 'pending', '2025-11-18 11:30:21.938212'),
  (3, 'Celine', 'celine@example.com', 25, 'active', '2025-11-18 11:30:21.938212'),
  (4, 'David', 'david@example.com', 31, 'inactive', '2025-11-18 11:30:21.938212');


SET FOREIGN_KEY_CHECKS = 1;
