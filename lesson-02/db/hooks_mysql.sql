-- MySQL conversion generated from hooks_sqlite.db
-- Schema, indexes, foreign keys, and all rows are included.
-- SQLite INTEGER values are mapped to BIGINT; indexed text columns use VARCHAR(255).
-- SQLite DATETIME timezone suffixes are removed because MySQL DATETIME stores no timezone.

CREATE DATABASE IF NOT EXISTS `hooks_db` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE `hooks_db`;
SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

CREATE TABLE IF NOT EXISTS `articles` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `title` TEXT NOT NULL,
  `content` TEXT,
  `version` BIGINT,
  `created_by` TEXT,
  `updated_by` TEXT,
  `deleted_by` TEXT,
  `deleted_at` DATETIME(6),
  `created_at` DATETIME(6),
  `updated_at` DATETIME(6),
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE INDEX `idx_articles_deleted_at` ON `articles` (`deleted_at`);

INSERT INTO `articles` (`id`, `title`, `content`, `version`, `created_by`, `updated_by`, `deleted_by`, `deleted_at`, `created_at`, `updated_at`) VALUES
  (1, 'GORM 钩子与软删除', '演示如何在 GORM 中使用钩子与乐观锁。', 0, 'alice', 'alice', '', NULL, '2025-12-29 15:27:15.205375', '2025-12-29 15:27:15.205375'),
  (2, '原始标题', '内容更新 +1', 0, 'alice', 'bob', '', NULL, '2025-12-29 15:28:39.74052', '2025-12-29 15:28:39.74232'),
  (3, '待删除的文章', '这篇文章将被删除', 0, 'alice', 'charlie', 'charlie', '2025-12-29 15:30:32.64868', '2025-12-29 15:30:32.645491', '2025-12-29 15:30:32.647253'),
  (4, '软删除测试', '测试软删除功能', 0, 'alice', 'alice', '', '2025-12-29 15:32:31.278319', '2025-12-29 15:32:31.276901', '2025-12-29 15:32:31.276901'),
  (5, '待删除的文章', '这篇文章将被删除', 0, 'alice', 'charlie', 'charlie', '2025-12-29 15:36:23.827543', '2025-12-29 15:36:23.824952', '2025-12-29 15:36:23.826639'),
  (6, '待删除的文章', '这篇文章将被删除', 0, 'alice', 'charlie', 'charlie', NULL, '2025-12-29 15:36:55.585767', '2025-12-29 15:36:55.587576'),
  (7, '待删除的文章', '这篇文章将被删除', 0, 'alice', 'charlie', 'charlie', '2025-12-29 15:37:14.082689', '2025-12-29 15:37:14.080123', '2025-12-29 15:37:14.08161'),
  (8, '待删除的文章', '这篇文章将被删除', 0, 'alice', 'charlie', 'charlie', '2025-12-29 15:37:35.61433', '2025-12-29 15:37:35.611472', '2025-12-29 15:37:35.613305'),
  (9, '待删除的文章', '这篇文章将被删除', 0, 'alice', 'charlie', 'charlie', '2025-12-29 15:38:25.079595', '2025-12-29 15:38:25.076791', '2025-12-29 15:38:25.078688'),
  (10, '待删除的文章', '这篇文章将被删除', 0, 'alice', 'alice', '', '2025-12-29 15:39:03.532817', '2025-12-29 15:39:03.531092', '2025-12-29 15:39:03.531092'),
  (11, 'GORM 钩子与软删除', '演示如何在 GORM 中使用钩子与乐观锁。', 0, 'alice', 'alice', '', NULL, '2025-12-29 15:48:14.900596', '2025-12-29 15:48:14.900596'),
  (12, '原始标题', '内容更新 +1', 0, 'alice', 'bob', '', NULL, '2025-12-29 15:49:30.418691', '2025-12-29 15:49:30.422'),
  (13, '待删除的文章', '这篇文章将被删除', 0, 'alice', 'charlie', 'charlie', '2025-12-29 15:50:18.919376', '2025-12-29 15:50:18.913892', '2025-12-29 15:50:18.917356'),
  (14, '待删除的文章', '这篇文章将被删除', 0, 'alice', 'charlie', 'charlie', '2025-12-29 15:52:02.866437', '2025-12-29 15:52:02.86219', '2025-12-29 15:52:02.864229'),
  (15, '软删除测试', '测试软删除功能', 0, 'alice', 'alice', '', '2025-12-29 15:53:01.075836', '2025-12-29 15:53:01.073799', '2025-12-29 15:53:01.073799'),
  (17, '乐观锁测试', '内容更新 +1', 1, 'alice', 'bob', '', NULL, '2025-12-29 15:59:25.663294', '2025-12-29 15:59:25.667933');


SET FOREIGN_KEY_CHECKS = 1;
