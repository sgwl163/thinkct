-- MySQL/MariaDB upgrade for databases that already have hg_web_channel.list_order.
-- Rerunning leaves the same default and data. ALTER TABLE may take a metadata lock.
ALTER TABLE `hg_web_channel`
  ALTER COLUMN `list_order` SET DEFAULT 'create_time';

UPDATE `hg_web_channel`
SET `list_order` = 'create_time'
WHERE `list_order` <> 'create_time';
