-- 在停写频道正文期间执行；先运行同目录 channel_content_migrate.go 保存工作区 JSON 备份。
-- LONGTEXT 使用 DEFAULT NULL，兼容不允许 TEXT 非空默认值的 MySQL 版本。
DROP PROCEDURE IF EXISTS migrate_web_channel_content;
DELIMITER $$
CREATE PROCEDURE migrate_web_channel_content()
BEGIN
  DECLARE old_exists INT DEFAULT 0;
  DECLARE bad_rows BIGINT DEFAULT 0;
  DECLARE EXIT HANDLER FOR SQLEXCEPTION BEGIN ROLLBACK; RESIGNAL; END;
  ALTER TABLE hg_web_channel MODIFY COLUMN type enum('cover','list','page','link') NOT NULL DEFAULT 'list' COMMENT '类型:cover=封面频道,list=列表频道,page=单页频道,link=跳转链接';
  IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name='hg_web_channel' AND column_name='content') THEN
    ALTER TABLE hg_web_channel ADD COLUMN content LONGTEXT NULL COMMENT '单页富文本内容';
  END IF;
  SELECT COUNT(*) INTO old_exists FROM information_schema.tables WHERE table_schema=DATABASE() AND table_name='hg_web_channel_page';
  IF old_exists > 0 THEN
    START TRANSACTION;
    UPDATE hg_web_channel_page SET content=content;
    SELECT COUNT(*) INTO bad_rows FROM hg_web_channel_page p LEFT JOIN hg_web_channel c ON c.id=p.channel_id
      WHERE c.id IS NULL OR (c.content IS NOT NULL AND c.content<>'' AND NOT (BINARY c.content <=> BINARY p.content));
    IF bad_rows > 0 THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT='Orphaned or conflicting page content; old table retained';
    END IF;
    UPDATE hg_web_channel c JOIN hg_web_channel_page p ON p.channel_id=c.id SET c.content=p.content;
    SELECT COUNT(*) INTO bad_rows FROM hg_web_channel_page p LEFT JOIN hg_web_channel c ON c.id=p.channel_id
      WHERE c.id IS NULL OR NOT (BINARY c.content <=> BINARY p.content);
    IF bad_rows > 0 THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT='Page content verification failed; old table retained';
    END IF;
    COMMIT;
    DROP TABLE hg_web_channel_page;
  END IF;
END$$
DELIMITER ;
CALL migrate_web_channel_content();
DROP PROCEDURE migrate_web_channel_content;

-- 幂等添加权限，不自动扩大现有角色授权范围。
INSERT INTO hg_admin_menu (pid,title,name,type,permissions,hidden,level,tree,status,created_at,updated_at)
SELECT p.id,'查看单页内容','channelPageView',3,'/channel/pageView',1,p.level+1,CONCAT(p.tree,'tr_',p.id,' '),1,NOW(),NOW()
FROM hg_admin_menu p WHERE p.permissions='/channel/list'
AND NOT EXISTS (SELECT 1 FROM hg_admin_menu m WHERE m.permissions='/channel/pageView');
INSERT INTO hg_admin_menu (pid,title,name,type,permissions,hidden,level,tree,status,created_at,updated_at)
SELECT p.id,'保存单页内容','channelPageEdit',3,'/channel/pageEdit',1,p.level+1,CONCAT(p.tree,'tr_',p.id,' '),1,NOW(),NOW()
FROM hg_admin_menu p WHERE p.permissions='/channel/list'
AND NOT EXISTS (SELECT 1 FROM hg_admin_menu m WHERE m.permissions='/channel/pageEdit');