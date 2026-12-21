-- MySQL conversion generated from ecommerce_sqlite.db
-- Schema, indexes, foreign keys, and all rows are included.
-- SQLite INTEGER values are mapped to BIGINT; indexed text columns use VARCHAR(255).
-- SQLite DATETIME timezone suffixes are removed because MySQL DATETIME stores no timezone.

CREATE DATABASE IF NOT EXISTS `ecommerce_db` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE `ecommerce_db`;
SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

CREATE TABLE IF NOT EXISTS `order_items` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `order_id` BIGINT UNSIGNED NOT NULL,
  `product_id` BIGINT UNSIGNED NOT NULL,
  `quantity` BIGINT NOT NULL,
  `unit_price` BIGINT NOT NULL,
  `created_at` DATETIME(6),
  `updated_at` DATETIME(6),
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `orders` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `order_no` VARCHAR(255) NOT NULL,
  `user_id` BIGINT NOT NULL,
  `total_amount` BIGINT NOT NULL,
  `status` TEXT NOT NULL,
  `paid_at` DATETIME(6),
  `created_at` DATETIME(6),
  `updated_at` DATETIME(6),
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `products` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name` TEXT NOT NULL,
  `sku` VARCHAR(255) NOT NULL,
  `price` BIGINT NOT NULL,
  `stock` BIGINT NOT NULL,
  `created_at` DATETIME(6),
  `updated_at` DATETIME(6),
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `users` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `email` VARCHAR(255) NOT NULL,
  `name` TEXT NOT NULL,
  `created_at` DATETIME(6),
  `updated_at` DATETIME(6),
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE INDEX `idx_order_items_order_id` ON `order_items` (`order_id`);
CREATE INDEX `idx_order_items_product_id` ON `order_items` (`product_id`);
CREATE UNIQUE INDEX `idx_orders_order_no` ON `orders` (`order_no`);
CREATE INDEX `idx_orders_user_id` ON `orders` (`user_id`);
CREATE INDEX `idx_orders_status` ON `orders` (`status`);
CREATE INDEX `idx_orders_paid_at` ON `orders` (`paid_at`);
CREATE UNIQUE INDEX `idx_products_sku` ON `products` (`sku`);
CREATE UNIQUE INDEX `idx_users_email` ON `users` (`email`);

INSERT INTO `order_items` (`id`, `order_id`, `product_id`, `quantity`, `unit_price`, `created_at`, `updated_at`) VALUES
  (1, 1, 1, 1, 13800, '2025-11-13 16:27:23.162466', '2025-11-13 16:27:23.162466'),
  (2, 1, 2, 2, 39900, '2025-11-13 16:27:23.162466', '2025-11-13 16:27:23.162466'),
  (3, 2, 1, 1, 13800, '2025-11-13 16:31:31.715987', '2025-11-13 16:31:31.715987'),
  (4, 2, 2, 2, 39900, '2025-11-13 16:31:31.715987', '2025-11-13 16:31:31.715987');

INSERT INTO `orders` (`id`, `order_no`, `user_id`, `total_amount`, `status`, `paid_at`, `created_at`, `updated_at`) VALUES
  (1, 'ORD-20251113-9058', 1, 93600, 'PAID', '2025-11-13 16:27:23.164018', '2025-11-13 16:27:23.1622', '2025-11-13 16:27:23.164026'),
  (2, 'ORD-20251113-8331', 1, 93600, 'PAID', '2025-11-13 16:31:31.718129', '2025-11-13 16:31:31.715691', '2025-11-13 16:31:31.71814');

INSERT INTO `products` (`id`, `name`, `sku`, `price`, `stock`, `created_at`, `updated_at`) VALUES
  (1, 'Go 语言权威指南', 'BOOK-001', 13800, 48, '2025-11-13 16:27:23.160241', '2025-11-13 16:27:23.160241'),
  (2, '机械键盘', 'GEAR-201', 39900, 16, '2025-11-13 16:27:23.160241', '2025-11-13 16:27:23.160241'),
  (3, '人体工学鼠标', 'GEAR-301', 22900, 15, '2025-11-13 16:27:23.160241', '2025-11-13 16:27:23.160241');

INSERT INTO `users` (`id`, `email`, `name`, `created_at`, `updated_at`) VALUES
  (1, 'alice@example.com', 'Alice', '2025-11-13 16:27:23.158854', '2025-11-13 16:27:23.158854'),
  (2, 'bob@example.com', 'Bob', '2025-11-13 16:27:23.158854', '2025-11-13 16:27:23.158854');

ALTER TABLE `order_items` ADD CONSTRAINT `fk_order_items_order_id_orders_id` FOREIGN KEY (`order_id`) REFERENCES `orders` (`id`) ON UPDATE NO ACTION ON DELETE NO ACTION;
ALTER TABLE `order_items` ADD CONSTRAINT `fk_order_items_product_id_products_id` FOREIGN KEY (`product_id`) REFERENCES `products` (`id`) ON UPDATE NO ACTION ON DELETE NO ACTION;

SET FOREIGN_KEY_CHECKS = 1;
