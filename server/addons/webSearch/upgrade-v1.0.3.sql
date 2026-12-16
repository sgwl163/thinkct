-- MySQL: manual fallback only. Back up the target database and stop workers first.
-- Prefer the addon upgrade. Verify the selected database and existing table before proceeding.
SELECT DATABASE() AS target_database;
SHOW COLUMNS FROM `hg_websearch_site` WHERE `Field` IN ('include_patterns', 'exclude_patterns');

-- Run only the statement(s) for missing columns. Uncomment after checking the result above.
-- ALTER TABLE `hg_websearch_site` ADD COLUMN `include_patterns` TEXT NULL;
-- ALTER TABLE `hg_websearch_site` ADD COLUMN `exclude_patterns` TEXT NULL;
