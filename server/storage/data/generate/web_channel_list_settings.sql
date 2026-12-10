-- Apply only to installations that do not yet have these columns.
-- For existing columns use web_channel_list_order_upgrade.sql instead.
ALTER TABLE hg_web_channel
  ADD COLUMN list_page_size INT NOT NULL DEFAULT 12 COMMENT '栏目列表每页条数',
  ADD COLUMN list_order VARCHAR(16) NOT NULL DEFAULT 'create_time' COMMENT '栏目列表默认排序';