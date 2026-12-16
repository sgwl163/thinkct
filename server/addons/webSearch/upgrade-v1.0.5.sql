CREATE TABLE IF NOT EXISTS hg_websearch_ad_advertiser (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  brand VARCHAR(100) NOT NULL,
  host VARCHAR(253) NOT NULL,
  official TINYINT NOT NULL DEFAULT 0,
  icon_path VARCHAR(512) NOT NULL DEFAULT '',
  contact_owner VARCHAR(100) NOT NULL DEFAULT '',
  status TINYINT NOT NULL DEFAULT 2,
  version BIGINT NOT NULL DEFAULT 1,
  KEY idx_host (host)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS hg_websearch_ad_application (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  request_id CHAR(36) NOT NULL,
  receipt CHAR(32) NOT NULL,
  dedupe BINARY(32) NULL,
  brand VARCHAR(100) NOT NULL,
  website VARCHAR(1000) NOT NULL,
  contact VARCHAR(150) NOT NULL,
  slot VARCHAR(8) NOT NULL,
  keywords VARCHAR(300) NOT NULL DEFAULT '',
  notes VARCHAR(500) NOT NULL DEFAULT '',
  note VARCHAR(1000) NOT NULL DEFAULT '',
  status VARCHAR(16) NOT NULL DEFAULT 'new',
  owner_id BIGINT NOT NULL DEFAULT 0,
  advertiser_id BIGINT NOT NULL DEFAULT 0,
  campaign_id BIGINT NOT NULL DEFAULT 0,
  closed_at DATETIME NULL,
  cleared_at DATETIME NULL,
  UNIQUE KEY uk_request (request_id),
  UNIQUE KEY uk_dedupe (dedupe),
  KEY idx_status (status,created_at),
  KEY idx_cleanup (cleared_at,closed_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS hg_websearch_ad_campaign (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  advertiser_id BIGINT NOT NULL,
  advertiser_version BIGINT NOT NULL DEFAULT 0,
  slot VARCHAR(8) NOT NULL,
  title VARCHAR(120) NOT NULL DEFAULT '',
  description VARCHAR(300) NOT NULL DEFAULT '',
  url VARCHAR(2048) NOT NULL DEFAULT '',
  icon_path VARCHAR(512) NOT NULL DEFAULT '',
  image_path VARCHAR(512) NOT NULL DEFAULT '',
  priority INT NOT NULL DEFAULT 0,
  start_at DATETIME NULL,
  end_at DATETIME NULL,
  status VARCHAR(16) NOT NULL DEFAULT 'draft',
  enabled TINYINT NOT NULL DEFAULT 0,
  version BIGINT NOT NULL DEFAULT 1,
  approved_version BIGINT NOT NULL DEFAULT 0,
  reviewer_id BIGINT NOT NULL DEFAULT 0,
  reviewed_at DATETIME NULL,
  reason VARCHAR(500) NOT NULL DEFAULT '',
  asset_hash CHAR(64) NOT NULL DEFAULT '',
  KEY idx_active (status,enabled,end_at,start_at),
  KEY idx_owner (advertiser_id,status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS hg_websearch_ad_keyword (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  campaign_id BIGINT NOT NULL,
  version BIGINT NOT NULL,
  text VARCHAR(100) NOT NULL,
  mode VARCHAR(8) NOT NULL,
  negative TINYINT NOT NULL DEFAULT 0,
  priority INT NOT NULL DEFAULT 0,
  UNIQUE KEY uk_version (campaign_id,version,text,mode,negative)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS hg_websearch_ad_event (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  delivery_hash BINARY(32) NOT NULL,
  campaign_id BIGINT NOT NULL,
  advertiser_id BIGINT NOT NULL,
  version BIGINT NOT NULL,
  keyword_id BIGINT NOT NULL,
  slot VARCHAR(8) NOT NULL,
  brand VARCHAR(100) NOT NULL,
  title VARCHAR(120) NOT NULL,
  candidate_rank INT NOT NULL,
  organic_rank INT NULL,
  selected TINYINT NOT NULL,
  impression_at DATETIME(3) NULL,
  click_at DATETIME(3) NULL,
  UNIQUE KEY uk_delivery (delivery_hash),
  KEY idx_created (created_at),
  KEY idx_impression (impression_at),
  KEY idx_keyword (keyword_id,created_at),
  KEY idx_campaign (campaign_id,version,created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS hg_websearch_ad_settings (
  id TINYINT NOT NULL PRIMARY KEY,
  options_json TEXT NOT NULL,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
