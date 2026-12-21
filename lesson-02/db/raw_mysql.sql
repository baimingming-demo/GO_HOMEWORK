-- MySQL conversion generated from raw_sqlite.db
-- Schema, indexes, foreign keys, and all rows are included.
-- SQLite INTEGER values are mapped to BIGINT; indexed text columns use VARCHAR(255).
-- SQLite DATETIME timezone suffixes are removed because MySQL DATETIME stores no timezone.

CREATE DATABASE IF NOT EXISTS `raw_db` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE `raw_db`;
SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

CREATE TABLE IF NOT EXISTS `users` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name` TEXT,
  `age` BIGINT,
  `status` TEXT,
  `created_at` DATETIME(6),
  `last_login_at` DATETIME(6),
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;


INSERT INTO `users` (`id`, `name`, `age`, `status`, `created_at`, `last_login_at`) VALUES
  (1, 'Alice', 28, 'active', '2025-11-08 11:41:24.518112', '2025-11-13 11:41:24.518112'),
  (2, 'Bob', 35, 'inactive', '2025-10-29 11:41:24.518112', '2025-10-09 11:41:24.518112'),
  (3, 'Celine', 25, 'inactive', '2025-11-03 11:41:24.518112', '2025-09-19 11:41:24.518112');


SET FOREIGN_KEY_CHECKS = 1;
