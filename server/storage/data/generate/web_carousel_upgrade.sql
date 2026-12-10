-- Database upgrade for existing installations.
-- Uses MySQL/MariaDB information_schema checks so the migration can be rerun.
SET @show_title_exists := (
  SELECT COUNT(*)
  FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'hg_web_carousel'
    AND COLUMN_NAME = 'show_title'
);
SET @show_title_ddl := IF(
  @show_title_exists = 0,
  'ALTER TABLE `hg_web_carousel` ADD COLUMN `show_title` tinyint(1) NOT NULL DEFAULT 1 COMMENT ''是否显示标题内容'' AFTER `aspect_ratio`',
  'SELECT 1'
);
PREPARE show_title_stmt FROM @show_title_ddl;
EXECUTE show_title_stmt;
DEALLOCATE PREPARE show_title_stmt;