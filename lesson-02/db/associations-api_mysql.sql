-- MySQL conversion generated from associations-api_sqlite (1).db
-- Schema, indexes, foreign keys, and all rows are included.
-- SQLite INTEGER values are mapped to BIGINT; indexed text columns use VARCHAR(255).
-- SQLite DATETIME timezone suffixes are removed because MySQL DATETIME stores no timezone.

CREATE DATABASE IF NOT EXISTS `associations_api_db` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE `associations_api_db`;
SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

CREATE TABLE IF NOT EXISTS `order_items` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `order_id` BIGINT UNSIGNED,
  `product_id` BIGINT UNSIGNED,
  `quantity` BIGINT,
  `unit_price` BIGINT,
  `created_at` DATETIME(6),
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `orders` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `order_no` VARCHAR(255),
  `user_id` BIGINT UNSIGNED,
  `total_price` BIGINT,
  `status` TEXT,
  `created_at` DATETIME(6),
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `products` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name` TEXT,
  `price` BIGINT,
  `sku` VARCHAR(255),
  `created_at` DATETIME(6),
  `updated_at` DATETIME(6),
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `profiles` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT UNSIGNED,
  `nickname` TEXT,
  `phone` TEXT,
  `address` TEXT,
  `created_at` DATETIME(6),
  `updated_at` DATETIME(6),
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `roles` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name` TEXT,
  `description` TEXT,
  `created_at` DATETIME(6),
  `updated_at` DATETIME(6),
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `user_roles` (
  `role_id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  PRIMARY KEY (`role_id`, `user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `users` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name` TEXT,
  `email` VARCHAR(255),
  `created_at` DATETIME(6),
  `updated_at` DATETIME(6),
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE UNIQUE INDEX `idx_orders_order_no` ON `orders` (`order_no`);
CREATE UNIQUE INDEX `idx_products_sku` ON `products` (`sku`);
CREATE UNIQUE INDEX `idx_profiles_user_id` ON `profiles` (`user_id`);
CREATE UNIQUE INDEX `idx_roles_name` ON `roles` (`name`);

INSERT INTO `profiles` (`id`, `user_id`, `nickname`, `phone`, `address`, `created_at`, `updated_at`) VALUES
  (1, 1, '阿狸', '13800000000', '上海市徐汇区漕河泾开发区', '2025-11-18 15:57:54.763584', '2025-11-18 15:57:54.763584');

INSERT INTO `roles` (`id`, `name`, `description`, `created_at`, `updated_at`) VALUES
  (1, 'admin', '系统管理员，拥有所有权限', '2025-11-18 15:57:54.756881', '2025-11-18 15:57:54.756881'),
  (2, 'editor', '编辑者，可以创建和编辑内容', '2025-11-18 15:57:54.756881', '2025-11-18 15:57:54.756881'),
  (3, 'viewer', '查看者，只能查看内容', '2025-11-18 15:57:54.756881', '2025-11-18 15:57:54.756881');

INSERT INTO `user_roles` (`role_id`, `user_id`) VALUES
  (1, 1);

INSERT INTO `users` (`id`, `name`, `email`, `created_at`, `updated_at`) VALUES
  (1, 'Alice', 'alice@example.com', '2025-11-18 15:57:54.762911', '2025-11-18 15:57:54.773309'),
  (2, 'Charlie', 'charlie@example.com', '2025-11-18 15:57:54.765044', '2025-11-18 15:57:54.777793');

ALTER TABLE `order_items` ADD CONSTRAINT `fk_order_items_order_id_orders_id` FOREIGN KEY (`order_id`) REFERENCES `orders` (`id`) ON UPDATE NO ACTION ON DELETE NO ACTION;
ALTER TABLE `order_items` ADD CONSTRAINT `fk_order_items_product_id_products_id` FOREIGN KEY (`product_id`) REFERENCES `products` (`id`) ON UPDATE NO ACTION ON DELETE NO ACTION;
ALTER TABLE `orders` ADD CONSTRAINT `fk_orders_user_id_users_id` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON UPDATE NO ACTION ON DELETE NO ACTION;
ALTER TABLE `profiles` ADD CONSTRAINT `fk_profiles_user_id_users_id` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON UPDATE NO ACTION ON DELETE NO ACTION;
ALTER TABLE `user_roles` ADD CONSTRAINT `fk_user_roles_user_id_users_id` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON UPDATE NO ACTION ON DELETE NO ACTION;
ALTER TABLE `user_roles` ADD CONSTRAINT `fk_user_roles_role_id_roles_id` FOREIGN KEY (`role_id`) REFERENCES `roles` (`id`) ON UPDATE NO ACTION ON DELETE NO ACTION;

SET FOREIGN_KEY_CHECKS = 1;
