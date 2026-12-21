-- MySQL conversion generated from associations_basics_sqlite.db
-- Schema, indexes, foreign keys, and all rows are included.
-- SQLite INTEGER values are mapped to BIGINT; indexed text columns use VARCHAR(255).
-- SQLite DATETIME timezone suffixes are removed because MySQL DATETIME stores no timezone.

CREATE DATABASE IF NOT EXISTS `associations_basics_db` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE `associations_basics_db`;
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

INSERT INTO `order_items` (`id`, `order_id`, `product_id`, `quantity`, `unit_price`, `created_at`) VALUES
  (5, 3, 4, 1, 10800, '2025-11-18 15:51:16.35645'),
  (6, 3, 5, 1, 39900, '2025-11-18 15:51:16.35645'),
  (7, 4, 6, 2, 129900, '2025-11-18 15:51:16.35645'),
  (8, 4, 4, 1, 10800, '2025-11-18 15:51:16.35645');

INSERT INTO `orders` (`id`, `order_no`, `user_id`, `total_price`, `status`, `created_at`) VALUES
  (3, 'ORDER-20241001-001', 2, 50700, 'PAID', '2025-11-18 15:51:16.356058'),
  (4, 'ORDER-20241002-002', 2, 270600, 'PENDING', '2025-11-18 15:51:16.356058');

INSERT INTO `products` (`id`, `name`, `price`, `sku`, `created_at`, `updated_at`) VALUES
  (4, 'Go 语言圣经', 10800, 'BOOK-001', '2025-11-18 15:51:16.353192', '2025-11-18 15:51:16.353192'),
  (5, '机械键盘', 39900, 'GEAR-201', '2025-11-18 15:51:16.353192', '2025-11-18 15:51:16.353192'),
  (6, '人体工学椅', 129900, 'GEAR-301', '2025-11-18 15:51:16.353192', '2025-11-18 15:51:16.353192');

INSERT INTO `profiles` (`id`, `user_id`, `nickname`, `phone`, `address`, `created_at`, `updated_at`) VALUES
  (2, 2, '阿狸', '13800000000', '上海市徐汇区漕河泾开发区', '2025-11-18 15:51:16.355714', '2025-11-18 15:51:16.355714');

INSERT INTO `users` (`id`, `name`, `email`, `created_at`, `updated_at`) VALUES
  (2, 'Alice', 'alice@example.com', '2025-11-18 15:51:16.355018', '2025-11-18 15:51:16.355018');

ALTER TABLE `order_items` ADD CONSTRAINT `fk_order_items_order_id_orders_id` FOREIGN KEY (`order_id`) REFERENCES `orders` (`id`) ON UPDATE NO ACTION ON DELETE NO ACTION;
ALTER TABLE `order_items` ADD CONSTRAINT `fk_order_items_product_id_products_id` FOREIGN KEY (`product_id`) REFERENCES `products` (`id`) ON UPDATE NO ACTION ON DELETE NO ACTION;
ALTER TABLE `orders` ADD CONSTRAINT `fk_orders_user_id_users_id` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON UPDATE NO ACTION ON DELETE NO ACTION;
ALTER TABLE `profiles` ADD CONSTRAINT `fk_profiles_user_id_users_id` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON UPDATE NO ACTION ON DELETE NO ACTION;
ALTER TABLE `user_roles` ADD CONSTRAINT `fk_user_roles_user_id_users_id` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON UPDATE NO ACTION ON DELETE NO ACTION;
ALTER TABLE `user_roles` ADD CONSTRAINT `fk_user_roles_role_id_roles_id` FOREIGN KEY (`role_id`) REFERENCES `roles` (`id`) ON UPDATE NO ACTION ON DELETE NO ACTION;

SET FOREIGN_KEY_CHECKS = 1;
