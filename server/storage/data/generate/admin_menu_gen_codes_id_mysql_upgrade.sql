-- Run once on existing MySQL/MariaDB databases before importing generated menus.
-- Safe to re-run on MySQL 5.7+ and MariaDB versions without ADD COLUMN IF NOT EXISTS.
-- Set @menu_table_name to the actual prefixed table name before running when
-- the application uses a non-empty table prefix. Default HotGo prefix is hg_.
SET @menu_table_name := IFNULL(@menu_table_name, 'hg_admin_menu');
SET @has_gen_codes_id := (
    SELECT COUNT(*) FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE()
      AND TABLE_NAME = @menu_table_name
      AND COLUMN_NAME = 'gen_codes_id'
);
SET @ddl := IF(@has_gen_codes_id = 0,
    CONCAT('ALTER TABLE `', REPLACE(@menu_table_name, '`', '``'), '` ADD COLUMN `gen_codes_id` BIGINT NULL DEFAULT NULL COMMENT ''生成配置归属ID'''),
    'SELECT 1');
PREPARE menu_owner_stmt FROM @ddl;
EXECUTE menu_owner_stmt;
DEALLOCATE PREPARE menu_owner_stmt;
SET @has_menu_owner_index := (
    SELECT COUNT(*) FROM information_schema.STATISTICS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = @menu_table_name
      AND INDEX_NAME = 'idx_menu_gen_codes_id'
);
SET @ddl := IF(@has_menu_owner_index = 0,
    CONCAT('ALTER TABLE `', REPLACE(@menu_table_name, '`', '``'), '` ADD INDEX `idx_menu_gen_codes_id` (`gen_codes_id`)'),
    'SELECT 1');
PREPARE menu_owner_stmt FROM @ddl;
EXECUTE menu_owner_stmt;
DEALLOCATE PREPARE menu_owner_stmt;
