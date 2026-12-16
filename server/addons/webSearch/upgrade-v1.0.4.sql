-- MySQL v1.0.3 -> v1.0.4. Prefer the addon upgrade. Stop workers and back up first.
-- Check SELECT DATABASE() and SHOW CREATE TABLE for any pre-existing tables.
-- Embedded by EnsureSchema. Only additive CREATE statements belong in this file.
CREATE TABLE IF NOT EXISTS hg_websearch_search_event (
  search_id CHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  query_hash BINARY(32) NULL,
  query_text VARCHAR(200) NOT NULL DEFAULT '',
  page INT UNSIGNED NOT NULL,
  page_size INT UNSIGNED NOT NULL,
  has_site_filter TINYINT UNSIGNED NOT NULL,
  period_filter VARCHAR(8) NOT NULL DEFAULT '',
  total BIGINT UNSIGNED NOT NULL,
  result_count INT UNSIGNED NOT NULL,
  response_ms BIGINT UNSIGNED NOT NULL,
  result_ids TEXT NOT NULL,
  created_at DATETIME(3) NOT NULL,
  PRIMARY KEY (search_id),
  KEY idx_created (created_at),
  KEY idx_first_page (page, created_at, query_hash)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='搜索请求，UTC，保留30天';

CREATE TABLE IF NOT EXISTS hg_websearch_click_event (
  search_id CHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  document_id BIGINT UNSIGNED NOT NULL,
  source VARCHAR(16) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  result_position INT UNSIGNED NOT NULL,
  created_at DATETIME(3) NOT NULL,
  PRIMARY KEY (search_id, source, document_id),
  KEY idx_created (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='搜索结果去重点击，UTC，保留30天';
