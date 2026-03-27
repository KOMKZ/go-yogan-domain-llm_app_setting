CREATE TABLE IF NOT EXISTS `app_settings` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `category` VARCHAR(64) NOT NULL,
    `scope_type` VARCHAR(32) NOT NULL DEFAULT 'global',
    `scope_id` VARCHAR(128) NOT NULL DEFAULT '',
    `key` VARCHAR(256) NOT NULL,
    `value` TEXT,
    `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (`id`),
    UNIQUE INDEX `idx_cat_scope_key` (`category`, `scope_type`, `scope_id`, `key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
