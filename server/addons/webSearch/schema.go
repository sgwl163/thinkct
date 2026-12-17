package webSearch

import (
	"context"
	"database/sql"
	_ "embed"
	"regexp"
	"slices"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/library/addons"
)

const documentImageTable = "hg_websearch_document_image"

const documentImageDDL = `CREATE TABLE IF NOT EXISTS ` + documentImageTable + ` (
		document_id BIGINT UNSIGNED NOT NULL,
		image_url VARCHAR(2048) NOT NULL,
		description TEXT NOT NULL,
		alt_text VARCHAR(1000) NOT NULL DEFAULT '',
		title VARCHAR(500) NOT NULL DEFAULT '',
		width INT UNSIGNED NOT NULL DEFAULT 0,
		height INT UNSIGNED NOT NULL DEFAULT 0,
		source VARCHAR(16) CHARACTER SET ascii COLLATE ascii_bin NOT NULL DEFAULT 'legacy',
		sort INT UNSIGNED NOT NULL DEFAULT 0,
		image_hash CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
		PRIMARY KEY (document_id, sort), UNIQUE KEY uk_document_image_hash (document_id, image_hash)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='网页图片'`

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
		qp_weight DECIMAL(5,2) NOT NULL DEFAULT 1.00,
		logo_url VARCHAR(2048) NOT NULL DEFAULT '',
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
		image_stats_version TINYINT UNSIGNED NULL DEFAULT NULL,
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
		image_candidates INT UNSIGNED NULL DEFAULT NULL,
		image_inserted INT UNSIGNED NULL DEFAULT NULL,
		image_filtered INT UNSIGNED NULL DEFAULT NULL,
		image_duplicates INT UNSIGNED NULL DEFAULT NULL,
		image_scope_filtered INT UNSIGNED NULL DEFAULT NULL,
		image_robots_filtered INT UNSIGNED NULL DEFAULT NULL,
		image_quality_filtered INT UNSIGNED NULL DEFAULT NULL,
		image_limit_filtered INT UNSIGNED NULL DEFAULT NULL,
		image_directive_filtered INT UNSIGNED NULL DEFAULT NULL,
		image_policy_error TINYINT UNSIGNED NULL DEFAULT NULL,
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
	documentImageDDL,
	`CREATE TABLE IF NOT EXISTS hg_websearch_site_link (
		id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
		site_id BIGINT UNSIGNED NOT NULL,
		title VARCHAR(120) NOT NULL,
		url VARCHAR(2048) NOT NULL,
		sort INT NOT NULL DEFAULT 0,
		status TINYINT NOT NULL DEFAULT 1 COMMENT '1启用 2停用',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		PRIMARY KEY (id), KEY idx_site_status_sort (site_id, status, sort, id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='搜索站点子链接'`,
}

//go:embed upgrade-v1.0.4.sql
var qualityDDL string

//go:embed upgrade-v1.0.5.sql
var adsDDL string

//go:embed upgrade-v1.0.6.sql
var officialDDL string

//go:embed upgrade-v1.0.7.sql
var extensionDDL string

//go:embed upgrade-v1.0.8.sql
var qpWeightDDL string

//go:embed upgrade-v1.0.9.sql
var siteDetailsDDL string

//go:embed upgrade-v1.0.10.sql
var imageMigrationSQL string

//go:embed upgrade-v1.0.12.sql
var imageStatsMigrationSQL string

func (m *module) Upgrades() []addons.UpgradeStep {
	// Earlier schema changes run in EnsureSchema before the versioned upgrade steps.
	// v1.0.11 changes no schema; the version bump lets installed plugins sync new menu entries.
	return []addons.UpgradeStep{
		{Version: "v1.0.10", Apply: upgradeDocumentImages},
		{Version: "v1.0.12", Apply: upgradeImageStats},
	}
}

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
	db, err := g.DB().Master()
	if err != nil {
		return gerror.Wrap(err, "读取 webSearch 数据库连接失败")
	}
	// HotGo calls EnsureSchema before versioned upgrades. Check existing definitions before any DDL.
	if _, err = inspectImageStatsSchema(ctx, db, true); err != nil {
		return err
	}
	if err := migrateLegacyTableNames(ctx); err != nil {
		return err
	}
	statements := append(schemaStatements, qualityStatements()...)
	for _, ddl := range []string{adsDDL, officialDDL, extensionDDL, siteDetailsDDL} {
		statements = append(statements, splitDDL(ddl)...)
	}
	for _, statement := range statements {
		if _, err := g.DB().Exec(ctx, statement); err != nil {
			return gerror.Wrap(err, "创建 webSearch 插件数据表失败")
		}
	}
	for _, migration := range []struct{ column, ddl string }{
		{"include_patterns", "ALTER TABLE hg_websearch_site ADD COLUMN include_patterns TEXT NULL"},
		{"exclude_patterns", "ALTER TABLE hg_websearch_site ADD COLUMN exclude_patterns TEXT NULL"},
		{"qp_weight", qpWeightDDL},
		{"logo_url", "ALTER TABLE hg_websearch_site ADD COLUMN logo_url VARCHAR(2048) NOT NULL DEFAULT ''"},
	} {
		count, err := g.DB().GetValue(ctx, "SELECT COUNT(*) FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name='hg_websearch_site' AND column_name=?", migration.column)
		if err != nil {
			return gerror.Wrapf(err, "检查 webSearch 站点字段 %s 失败", migration.column)
		}
		if count.Int() == 0 {
			for _, statement := range splitDDL(migration.ddl) {
				if _, err = g.DB().Exec(ctx, statement); err != nil {
					return gerror.Wrapf(err, "升级 webSearch 站点字段 %s 失败", migration.column)
				}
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

type imageSchemaStage uint8

const (
	imageSchemaUnknown imageSchemaStage = iota
	imageSchemaLegacy
	imageSchemaStaged
	imageSchemaCurrent
)

type imageColumn struct {
	sqlType, charset, collation string
	defaultValue                sql.NullString
	nullable, hasExtra          bool
}

type imageIndexColumn struct {
	name, column      string
	unique, fullBTREE bool
}

var legacyImageColumns = map[string]imageColumn{
	"document_id": {sqlType: "bigint unsigned"},
	"image_url":   {sqlType: "varchar(2048)", charset: "utf8mb4"},
}

var extraImageColumns = map[string]imageColumn{
	"description": {sqlType: "text", charset: "utf8mb4"},
	"alt_text":    {sqlType: "varchar(1000)", charset: "utf8mb4", defaultValue: sql.NullString{Valid: true}},
	"title":       {sqlType: "varchar(500)", charset: "utf8mb4", defaultValue: sql.NullString{Valid: true}},
	"width":       {sqlType: "int unsigned", defaultValue: sql.NullString{String: "0", Valid: true}},
	"height":      {sqlType: "int unsigned", defaultValue: sql.NullString{String: "0", Valid: true}},
	"source":      {sqlType: "varchar(16)", charset: "ascii", collation: "ascii_bin", defaultValue: sql.NullString{String: "legacy", Valid: true}},
	"sort":        {sqlType: "int unsigned", defaultValue: sql.NullString{String: "0", Valid: true}},
	"image_hash":  {sqlType: "char(64)", charset: "ascii", collation: "ascii_bin"},
}

var legacyImageIndexes = []imageIndexColumn{{"PRIMARY", "document_id", true, true}}
var currentImageIndexes = []imageIndexColumn{
	{"PRIMARY", "document_id", true, true},
	{"PRIMARY", "sort", true, true},
	{"uk_document_image_hash", "document_id", true, true},
	{"uk_document_image_hash", "image_hash", true, true},
}

func unexpectedImageSchema(detail string) error {
	return gerror.Newf("%s 表结构异常：%s，请核对后重试插件升级", documentImageTable, detail)
}

func classifyImageSchema(columns map[string]imageColumn, indexes []imageIndexColumn) (imageSchemaStage, error) {
	matchesColumn := func(name string, want imageColumn) bool {
		got, ok := columns[name]
		if want.collation == "" {
			got.collation = "" // Allow the database's utf8mb4 collation.
		}
		return ok && got == want
	}
	for name, want := range legacyImageColumns {
		if !matchesColumn(name, want) {
			return imageSchemaUnknown, unexpectedImageSchema("原有字段 " + name + " 缺失或定义不符")
		}
	}
	if len(columns) == len(legacyImageColumns) {
		if !slices.Equal(indexes, legacyImageIndexes) {
			return imageSchemaUnknown, unexpectedImageSchema("旧版应仅有主键 (document_id)")
		}
		return imageSchemaLegacy, nil
	}
	if len(columns) != len(legacyImageColumns)+len(extraImageColumns) {
		return imageSchemaUnknown, unexpectedImageSchema("列数量与旧版或 v1.0.10 不符")
	}
	stage := imageSchemaCurrent
	expectedIndexes := currentImageIndexes
	if columns["image_hash"].nullable {
		stage = imageSchemaStaged
		expectedIndexes = legacyImageIndexes
	}
	for name, want := range extraImageColumns {
		want.nullable = stage == imageSchemaStaged && (name == "description" || name == "image_hash")
		if !matchesColumn(name, want) {
			return imageSchemaUnknown, unexpectedImageSchema("新增字段 " + name + " 缺失或定义不符")
		}
	}
	if !slices.Equal(indexes, expectedIndexes) {
		return imageSchemaUnknown, unexpectedImageSchema("主键或 uk_document_image_hash 唯一索引与迁移阶段不符")
	}
	return stage, nil
}

type imageSchemaReader interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func readImageSchema(ctx context.Context, db imageSchemaReader) (imageSchemaStage, error) {
	var engine, collation string
	err := db.QueryRowContext(ctx, `SELECT ENGINE, TABLE_COLLATION FROM information_schema.TABLES
		WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME=? AND TABLE_TYPE='BASE TABLE'`, documentImageTable).Scan(&engine, &collation)
	if err == sql.ErrNoRows || (err == nil && (!strings.EqualFold(engine, "InnoDB") || !strings.HasPrefix(collation, "utf8mb4_"))) {
		return imageSchemaUnknown, unexpectedImageSchema("需要 InnoDB 数据表且默认字符集为 utf8mb4")
	}
	if err != nil {
		return imageSchemaUnknown, gerror.Wrapf(err, "检查 %s 数据表失败", documentImageTable)
	}

	// Ignore the deprecated display width of integer types, but require unsigned.
	rows, err := db.QueryContext(ctx, `SELECT COLUMN_NAME,
		CASE WHEN DATA_TYPE IN ('bigint', 'int') AND COLUMN_TYPE LIKE '% unsigned'
			THEN CONCAT(DATA_TYPE, ' unsigned') ELSE COLUMN_TYPE END,
		COALESCE(CHARACTER_SET_NAME, ''), COALESCE(COLLATION_NAME, ''), COLUMN_DEFAULT,
		IS_NULLABLE='YES', EXTRA<>''
		FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME=?`, documentImageTable)
	if err != nil {
		return imageSchemaUnknown, gerror.Wrapf(err, "检查 %s 字段失败", documentImageTable)
	}
	defer rows.Close()
	columns := make(map[string]imageColumn)
	for rows.Next() {
		var name string
		var c imageColumn
		if err = rows.Scan(&name, &c.sqlType, &c.charset, &c.collation, &c.defaultValue, &c.nullable, &c.hasExtra); err != nil {
			return imageSchemaUnknown, gerror.Wrapf(err, "读取 %s 字段失败", documentImageTable)
		}
		columns[name] = c
	}
	if err = rows.Err(); err != nil {
		return imageSchemaUnknown, gerror.Wrapf(err, "读取 %s 字段失败", documentImageTable)
	}

	indexes, err := db.QueryContext(ctx, `SELECT INDEX_NAME, COALESCE(COLUMN_NAME, ''), NON_UNIQUE=0,
		COALESCE(INDEX_TYPE='BTREE' AND COLLATION='A' AND SUB_PART IS NULL, 0)
		FROM information_schema.STATISTICS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME=?
		ORDER BY INDEX_NAME, SEQ_IN_INDEX`, documentImageTable)
	if err != nil {
		return imageSchemaUnknown, gerror.Wrapf(err, "检查 %s 索引失败", documentImageTable)
	}
	defer indexes.Close()
	var keys []imageIndexColumn
	for indexes.Next() {
		var key imageIndexColumn
		if err = indexes.Scan(&key.name, &key.column, &key.unique, &key.fullBTREE); err != nil {
			return imageSchemaUnknown, gerror.Wrapf(err, "读取 %s 索引失败", documentImageTable)
		}
		keys = append(keys, key)
	}
	if err = indexes.Err(); err != nil {
		return imageSchemaUnknown, gerror.Wrapf(err, "读取 %s 索引失败", documentImageTable)
	}
	return classifyImageSchema(columns, keys)
}

func upgradeDocumentImages(ctx context.Context, conn *sql.Conn) error {
	stage, err := readImageSchema(ctx, conn)
	if err != nil || stage == imageSchemaCurrent {
		return err
	}
	statements := splitDDL(imageMigrationSQL)
	if len(statements) != 4 {
		return gerror.New("webSearch v1.0.10 图片迁移脚本不完整")
	}
	if stage == imageSchemaLegacy {
		if _, err = conn.ExecContext(ctx, statements[0]); err != nil {
			return gerror.Wrap(err, "添加 webSearch 图片字段失败")
		}
	}
	// The staged shape persists across a restart. Fill only untouched rows.
	if _, err = conn.ExecContext(ctx, statements[1]); err != nil {
		return gerror.Wrap(err, "补齐 webSearch 旧预览图哈希失败")
	}
	var inconsistent bool
	if err = conn.QueryRowContext(ctx, statements[2]).Scan(&inconsistent); err != nil {
		return gerror.Wrap(err, "检查 webSearch 旧预览图迁移数据失败")
	}
	if inconsistent {
		return gerror.Newf("%s 中的旧预览图数据与迁移阶段不符，请核对后重试", documentImageTable)
	}
	if _, err = conn.ExecContext(ctx, statements[3]); err != nil {
		return gerror.Wrap(err, "更新 webSearch 图片主键和唯一索引失败")
	}
	return validateImageSchema(ctx, conn)
}

func validateImageSchema(ctx context.Context, db imageSchemaReader) error {
	stage, err := readImageSchema(ctx, db)
	if err != nil {
		return err
	}
	if stage != imageSchemaCurrent {
		return unexpectedImageSchema("尚未完成 v1.0.10 升级")
	}
	return nil
}

const crawlJobTable = "hg_websearch_crawl_job"
const frontierTable = "hg_websearch_frontier"

var imageStatsAddColumn = regexp.MustCompile(`^ADD COLUMN (image_[a-z_]+) (TINYINT|INT) UNSIGNED NULL DEFAULT NULL$`)
var imageStatsUnsignedType = regexp.MustCompile(`^(tinyint|int)(\([0-9]+\))? unsigned$`)

type imageStatsColumn struct {
	dataType, columnType         string
	nullable, nullDefault, plain bool
}

func (c imageStatsColumn) matches(wantType string) bool {
	// MySQL versions differ in whether they report a deprecated integer display width.
	match := imageStatsUnsignedType.FindStringSubmatch(c.columnType)
	return c.dataType == wantType && match != nil && match[1] == wantType &&
		c.nullable && c.nullDefault && c.plain
}

func readImageStatsColumns(ctx context.Context, db imageSchemaReader, beforeRename bool) (map[string]map[string]imageStatsColumn, error) {
	query := `SELECT TABLE_NAME, LOWER(COLUMN_NAME), DATA_TYPE, COLUMN_TYPE,
		IS_NULLABLE='YES', COLUMN_DEFAULT IS NULL, EXTRA='' AND GENERATION_EXPRESSION=''
		FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME IN (?, ?`
	args := []any{crawlJobTable, frontierTable}
	if beforeRename {
		query += ", ?, ?"
		args = append(args, "hg_addon_websearch_crawl_job", "hg_addon_websearch_frontier")
	}
	rows, err := db.QueryContext(ctx, query+")", args...)
	if err != nil {
		return nil, gerror.Wrap(err, "检查 webSearch 图片统计字段失败")
	}
	defer rows.Close()
	columns := make(map[string]map[string]imageStatsColumn)
	for rows.Next() {
		var table, name string
		var col imageStatsColumn
		if err = rows.Scan(&table, &name, &col.dataType, &col.columnType, &col.nullable, &col.nullDefault, &col.plain); err != nil {
			return nil, gerror.Wrap(err, "读取 webSearch 图片统计字段失败")
		}
		if columns[table] == nil {
			columns[table] = make(map[string]imageStatsColumn)
		}
		columns[table][name] = col
	}
	if err = rows.Err(); err != nil {
		return nil, gerror.Wrap(err, "读取 webSearch 图片统计字段失败")
	}
	return columns, nil
}

// Plan all ALTERs before executing any; compatible columns can survive a partial upgrade.
func planImageStatsDDL(columns map[string]map[string]imageStatsColumn, beforeRename bool) ([]string, error) {
	statements := splitDDL(imageStatsMigrationSQL)
	if len(statements) != 2 {
		return nil, gerror.New("webSearch v1.0.12 图片统计迁移脚本不完整")
	}
	var pending []string
	for _, statement := range statements {
		header, clauses, hasClauses := strings.Cut(statement, "\n")
		table, isAlter := strings.CutPrefix(strings.TrimSpace(header), "ALTER TABLE ")
		if !hasClauses || !isAlter || (table != crawlJobTable && table != frontierTable) {
			return nil, gerror.New("webSearch v1.0.12 图片统计迁移脚本不完整")
		}
		checkTables := []string{table}
		if beforeRename {
			for oldName, newName := range legacyTableNames {
				if table == newName {
					checkTables = append(checkTables, oldName)
				}
			}
		}
		var missing []string
		for _, clause := range strings.Split(clauses, ",") {
			clause = strings.TrimSpace(clause)
			match := imageStatsAddColumn.FindStringSubmatch(clause)
			if match == nil {
				return nil, gerror.New("webSearch v1.0.12 图片统计迁移脚本包含无效字段定义")
			}
			name, wantType := match[1], strings.ToLower(match[2])
			for _, physicalTable := range checkTables {
				if col, exists := columns[physicalTable][name]; exists && !col.matches(wantType) {
					return nil, gerror.Newf("%s.%s 字段定义不符：应为 %s UNSIGNED NULL DEFAULT NULL，请核对后重试插件升级", physicalTable, name, match[2])
				}
			}
			if _, exists := columns[table][name]; !exists {
				missing = append(missing, clause)
			}
		}
		if len(missing) > 0 {
			pending = append(pending, header+"\n  "+strings.Join(missing, ",\n  "))
		}
	}
	return pending, nil
}

func inspectImageStatsSchema(ctx context.Context, db imageSchemaReader, beforeRename bool) ([]string, error) {
	columns, err := readImageStatsColumns(ctx, db, beforeRename)
	if err != nil {
		return nil, err
	}
	return planImageStatsDDL(columns, beforeRename)
}

func upgradeImageStats(ctx context.Context, conn *sql.Conn) error {
	statements, err := inspectImageStatsSchema(ctx, conn, false)
	if err != nil || len(statements) == 0 {
		return err
	}
	for _, statement := range statements {
		if _, err = conn.ExecContext(ctx, statement); err != nil {
			return gerror.Wrap(err, "添加 webSearch 图片统计字段失败")
		}
	}
	return validateImageStatsSchema(ctx, conn)
}

func validateImageStatsSchema(ctx context.Context, db imageSchemaReader) error {
	missing, err := inspectImageStatsSchema(ctx, db, false)
	if err != nil {
		return err
	}
	if len(missing) != 0 {
		return gerror.New("webSearch 图片统计字段缺失，请完成 v1.0.12 结构升级")
	}
	return nil
}

func (m *module) ValidateSchema(ctx context.Context) error {
	db, err := g.DB().Master()
	if err != nil {
		return gerror.Wrap(err, "读取 webSearch 数据库连接失败")
	}
	if err = validateImageSchema(ctx, db); err != nil {
		return err
	}
	if err = validateImageStatsSchema(ctx, db); err != nil {
		return err
	}
	for table, columns := range map[string][]string{
		"hg_websearch_extension":      {"id", "name", "audience", "match_mode", "keywords", "position", "content", "sidebar_content", "sort", "status", "created_at", "updated_at"},
		"hg_websearch_official":       {"id", "advertiser_id", "brand", "host", "owner_version", "submitted_version", "parent_id", "method", "evidence_ref", "status", "version", "applicant_id", "created_at", "reviewer_id", "reviewed_at", "expires_at", "revoker_id", "revoked_at", "reason"},
		"hg_websearch_ad_advertiser":  {"id", "created_at", "updated_at", "brand", "host", "official", "icon_path", "contact_owner", "status", "version"},
		"hg_websearch_ad_application": {"id", "created_at", "updated_at", "request_id", "receipt", "dedupe", "brand", "website", "contact", "slot", "keywords", "notes", "note", "status", "owner_id", "advertiser_id", "campaign_id", "closed_at", "cleared_at"},
		"hg_websearch_ad_campaign":    {"id", "created_at", "updated_at", "advertiser_id", "advertiser_version", "slot", "title", "description", "url", "icon_path", "image_path", "priority", "start_at", "end_at", "status", "enabled", "version", "approved_version", "reviewer_id", "reviewed_at", "reason", "asset_hash"},
		"hg_websearch_ad_keyword":     {"id", "created_at", "updated_at", "campaign_id", "version", "text", "mode", "negative", "priority"},
		"hg_websearch_ad_settings":    {"id", "options_json", "updated_at"},
		"hg_websearch_ad_event":       {"brand", "title", "id", "created_at", "delivery_hash", "campaign_id", "advertiser_id", "version", "keyword_id", "slot", "candidate_rank", "organic_rank", "selected", "impression_at", "click_at"},

		"hg_websearch_site":             {"id", "name", "start_url", "logo_url", "allowed_hosts", "status", "max_pages", "max_depth", "request_interval_ms", "include_patterns", "exclude_patterns", "qp_weight", "deleted_at"},
		"hg_websearch_site_link":        {"id", "site_id", "title", "url", "sort", "status", "created_at", "updated_at"},
		"hg_websearch_crawl_job":        {"id", "site_id", "status", "processed_count", "indexed_count", "failed_count"},
		"hg_websearch_frontier":         {"id", "job_id", "site_id", "url", "url_hash", "depth", "status", "attempts", "lease_owner", "lease_until", "next_attempt_at"},
		"hg_websearch_document":         {"id", "site_id", "url", "url_hash", "content_hash", "title", "snippet", "index_id", "status"},
		"hg_websearch_document_content": {"document_id", "content"},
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
