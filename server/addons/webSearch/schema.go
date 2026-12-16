package webSearch

import (
	"context"
	_ "embed"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

var legacyTableNames = map[string]string{
	"hg_addon_websearch_site":      "hg_websearch_site",
	"hg_addon_websearch_crawl_job": "hg_websearch_crawl_job",
	"hg_addon_websearch_frontier":  "hg_websearch_frontier",
	"hg_addon_websearch_document":  "hg_websearch_document",
}

var schemaStatements = []string{
	`CREATE TABLE IF NOT EXISTS hg_websearch_site (
		id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
		name VARCHAR(120) NOT NULL,
		start_url VARCHAR(2048) NOT NULL,
		allowed_hosts TEXT NOT NULL,
		include_patterns TEXT NULL,
		exclude_patterns TEXT NULL,
		status TINYINT NOT NULL DEFAULT 1,
		max_pages INT NOT NULL DEFAULT 500,
		max_depth INT NOT NULL DEFAULT 3,
		request_interval_ms INT NOT NULL DEFAULT 1500,
		last_crawled_at DATETIME NULL,
		last_error VARCHAR(1000) NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		deleted_at DATETIME NULL,
		PRIMARY KEY (id), KEY idx_status (status), KEY idx_deleted_at (deleted_at)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='网页搜索抓取站点'`,
	`CREATE TABLE IF NOT EXISTS hg_websearch_crawl_job (
		id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
		site_id BIGINT UNSIGNED NOT NULL,
		status VARCHAR(20) NOT NULL DEFAULT 'queued',
		processed_count INT UNSIGNED NOT NULL DEFAULT 0,
		indexed_count INT UNSIGNED NOT NULL DEFAULT 0,
		failed_count INT UNSIGNED NOT NULL DEFAULT 0,
		last_error VARCHAR(1000) NOT NULL DEFAULT '',
		started_at DATETIME NULL,
		finished_at DATETIME NULL,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		PRIMARY KEY (id), KEY idx_status_created (status, created_at), KEY idx_site_created (site_id, created_at)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='网页搜索抓取任务'`,
	`CREATE TABLE IF NOT EXISTS hg_websearch_frontier (
		id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
		job_id BIGINT UNSIGNED NOT NULL,
		site_id BIGINT UNSIGNED NOT NULL,
		url VARCHAR(2048) NOT NULL,
		url_hash BINARY(32) NOT NULL,
		depth INT NOT NULL DEFAULT 0,
		status TINYINT NOT NULL DEFAULT 0 COMMENT '0待处理 1租约中 2已完成 3永久排除 4等待重试',
		attempts INT NOT NULL DEFAULT 0,
		lease_owner VARCHAR(64) NOT NULL DEFAULT '',
		lease_until DATETIME NULL,
		next_attempt_at DATETIME NULL,
		last_error VARCHAR(1000) NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		PRIMARY KEY (id), UNIQUE KEY uk_job_url_hash (job_id, url_hash), KEY idx_claim (status, next_attempt_at, lease_until, id), KEY idx_site_url_hash (site_id, url_hash)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='网页搜索抓取队列'`,
	`CREATE TABLE IF NOT EXISTS hg_websearch_document (
		id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
		site_id BIGINT UNSIGNED NOT NULL,
		url VARCHAR(2048) NOT NULL,
		url_hash BINARY(32) NOT NULL,
		content_hash CHAR(64) NOT NULL,
		title VARCHAR(500) NOT NULL DEFAULT '',
		snippet VARCHAR(1000) NOT NULL DEFAULT '',
		language VARCHAR(20) NOT NULL DEFAULT '',
		published_at DATETIME NULL,
		fetched_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		index_id VARCHAR(100) NOT NULL DEFAULT '',
		status TINYINT NOT NULL DEFAULT 1 COMMENT '1已索引 2停用 3待删除',
		PRIMARY KEY (id), UNIQUE KEY uk_site_url_hash (site_id, url_hash), KEY idx_site_status (site_id, status), KEY idx_hash (content_hash), KEY idx_index_id (index_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='网页搜索文档元数据'`,
	`CREATE TABLE IF NOT EXISTS hg_websearch_document_content (
			document_id BIGINT UNSIGNED NOT NULL,
			content LONGTEXT NOT NULL,
			PRIMARY KEY (document_id), FULLTEXT KEY ft_content (content)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='网页搜索文档正文'`,
	`CREATE TABLE IF NOT EXISTS hg_websearch_document_image (
			document_id BIGINT UNSIGNED NOT NULL,
			image_url VARCHAR(2048) NOT NULL,
			PRIMARY KEY (document_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='网页搜索预览图地址'`,
}

//go:embed upgrade-v1.0.4.sql
var qualityDDL string

//go:embed upgrade-v1.0.5.sql
var adsDDL string

//go:embed upgrade-v1.0.6.sql
var officialDDL string

func qualityStatements() []string { return splitDDL(qualityDDL) }
func splitDDL(ddl string) []string {
	var statements []string
	for _, sql := range strings.Split(ddl, ";") {
		if sql = strings.TrimSpace(sql); sql != "" {
			statements = append(statements, sql)
		}
	}
	return statements
}

func (m *module) EnsureSchema(ctx context.Context) error {
	if g.DB().GetConfig().Type != "mysql" {
		return gerror.New("webSearch 插件当前仅支持 MySQL 表结构安装")
	}
	if err := migrateLegacyTableNames(ctx); err != nil {
		return err
	}
	for _, statement := range append(append(schemaStatements, qualityStatements()...), append(splitDDL(adsDDL), splitDDL(officialDDL)...)...) {
		if _, err := g.DB().Exec(ctx, statement); err != nil {
			return gerror.Wrap(err, "创建 webSearch 插件数据表失败")
		}
	}
	for _, column := range []string{"include_patterns", "exclude_patterns"} {
		count, err := g.DB().GetValue(ctx, "SELECT COUNT(*) FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name='hg_websearch_site' AND column_name=?", column)
		if err != nil {
			return gerror.Wrap(err, "检查 webSearch 站点表字段失败")
		}
		if count.Int() == 0 {
			if _, err = g.DB().Exec(ctx, "ALTER TABLE hg_websearch_site ADD COLUMN `"+column+"` TEXT NULL"); err != nil {
				return gerror.Wrapf(err, "升级 webSearch 站点字段 %s 失败", column)
			}
		}
	}
	return nil
}

func migrateLegacyTableNames(ctx context.Context) error {
	type renamePair struct{ oldName, newName string }
	var pending []renamePair
	for oldName, newName := range legacyTableNames {
		oldValue, err := g.DB().GetValue(ctx, "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema=DATABASE() AND table_name=?", oldName)
		if err != nil {
			return gerror.Wrap(err, "检查旧版 webSearch 表失败")
		}
		newValue, err := g.DB().GetValue(ctx, "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema=DATABASE() AND table_name=?", newName)
		if err != nil {
			return gerror.Wrap(err, "检查新版 webSearch 表失败")
		}
		if oldValue.Int() == 0 {
			continue
		}
		if newValue.Int() != 0 {
			return gerror.Newf("旧表 %s 与新表 %s 同时存在，请先人工核对并合并数据", oldName, newName)
		}
		pending = append(pending, renamePair{oldName: oldName, newName: newName})
	}
	for _, pair := range pending {
		if _, err := g.DB().Exec(ctx, "RENAME TABLE `"+pair.oldName+"` TO `"+pair.newName+"`"); err != nil {
			return gerror.Wrapf(err, "迁移 webSearch 数据表 %s 失败", pair.oldName)
		}
	}
	return nil
}

func (m *module) ValidateSchema(ctx context.Context) error {
	for table, columns := range map[string][]string{
		"hg_websearch_official":       {"id", "advertiser_id", "brand", "host", "owner_version", "submitted_version", "parent_id", "method", "evidence_ref", "status", "version", "applicant_id", "created_at", "reviewer_id", "reviewed_at", "expires_at", "revoker_id", "revoked_at", "reason"},
		"hg_websearch_ad_advertiser":  {"id", "created_at", "updated_at", "brand", "host", "official", "icon_path", "contact_owner", "status", "version"},
		"hg_websearch_ad_application": {"id", "created_at", "updated_at", "request_id", "receipt", "dedupe", "brand", "website", "contact", "slot", "keywords", "notes", "note", "status", "owner_id", "advertiser_id", "campaign_id", "closed_at", "cleared_at"},
		"hg_websearch_ad_campaign":    {"id", "created_at", "updated_at", "advertiser_id", "advertiser_version", "slot", "title", "description", "url", "icon_path", "image_path", "priority", "start_at", "end_at", "status", "enabled", "version", "approved_version", "reviewer_id", "reviewed_at", "reason", "asset_hash"},
		"hg_websearch_ad_keyword":     {"id", "created_at", "updated_at", "campaign_id", "version", "text", "mode", "negative", "priority"},
		"hg_websearch_ad_settings":    {"id", "options_json", "updated_at"},
		"hg_websearch_ad_event":       {"brand", "title", "id", "created_at", "delivery_hash", "campaign_id", "advertiser_id", "version", "keyword_id", "slot", "candidate_rank", "organic_rank", "selected", "impression_at", "click_at"},

		"hg_websearch_site":             {"id", "name", "start_url", "allowed_hosts", "status", "max_pages", "max_depth", "request_interval_ms", "include_patterns", "exclude_patterns", "deleted_at"},
		"hg_websearch_crawl_job":        {"id", "site_id", "status", "processed_count", "indexed_count", "failed_count"},
		"hg_websearch_frontier":         {"id", "job_id", "site_id", "url", "url_hash", "depth", "status", "attempts", "lease_owner", "lease_until", "next_attempt_at"},
		"hg_websearch_document":         {"id", "site_id", "url", "url_hash", "content_hash", "title", "snippet", "index_id", "status"},
		"hg_websearch_document_content": {"document_id", "content"},
		"hg_websearch_document_image":   {"document_id", "image_url"},
		"hg_websearch_search_event":     {"search_id", "query_hash", "query_text", "page", "page_size", "has_site_filter", "period_filter", "total", "result_count", "response_ms", "result_ids", "created_at"},
		"hg_websearch_click_event":      {"search_id", "document_id", "source", "result_position", "created_at"},
	} {
		fields, err := g.DB().TableFields(ctx, table)
		if err != nil {
			return gerror.Wrapf(err, "检查搜索表 %s 失败", table)
		}
		for _, column := range columns {
			if _, ok := fields[column]; !ok {
				return gerror.Newf("搜索表 %s 缺少字段 %s，请升级插件结构", table, column)
			}
		}
	}
	return nil
}
