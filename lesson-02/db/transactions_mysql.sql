-- MySQL conversion generated from transactions_sqlite.db
-- Schema, indexes, foreign keys, and all rows are included.
-- SQLite INTEGER values are mapped to BIGINT; indexed text columns use VARCHAR(255).
-- SQLite DATETIME timezone suffixes are removed because MySQL DATETIME stores no timezone.

CREATE DATABASE IF NOT EXISTS `transactions_db` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE `transactions_db`;
SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

CREATE TABLE IF NOT EXISTS `accounts` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name` TEXT,
  `balance` BIGINT,
  `created_at` DATETIME(6),
  `updated_at` DATETIME(6),
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `transfer_records` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `reference` VARCHAR(255),
  `from_account_id` BIGINT,
  `to_account_id` BIGINT,
  `amount` BIGINT,
  `status` TEXT,
  `message` TEXT,
  `created_at` DATETIME(6),
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE UNIQUE INDEX `idx_transfer_records_reference` ON `transfer_records` (`reference`);

INSERT INTO `accounts` (`id`, `name`, `balance`, `created_at`, `updated_at`) VALUES
  (1, 'Alice Corp', 95000, '2025-11-19 15:46:23.482209', '2025-11-19 15:46:23.48541'),
  (2, 'Bob Studio', 35000, '2025-11-19 15:46:23.482209', '2025-11-19 15:46:23.487716');

INSERT INTO `transfer_records` (`id`, `reference`, `from_account_id`, `to_account_id`, `amount`, `status`, `message`, `created_at`) VALUES
  (33, 'TX-IDEMPOTENT-001', 1, 2, 5000, 'SUCCESS', '第一次转账', '2025-11-19 15:46:23.488177');


SET FOREIGN_KEY_CHECKS = 1;
