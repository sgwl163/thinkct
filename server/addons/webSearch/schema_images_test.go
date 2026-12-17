package webSearch

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"

	"hotgo/internal/library/addons"
)

func TestDocumentImageUpgradeRegistration(t *testing.T) {
	var manifest struct {
		Version string
		Tables  []string
	}
	if err := json.Unmarshal(metadata, &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.Version != "v1.0.12" || len(manifest.Tables) != 17 || !slices.Contains(manifest.Tables, documentImageTable) {
		t.Fatalf("image schema manifest: version=%s tables=%d", manifest.Version, len(manifest.Tables))
	}

	m := &module{Base: addons.NewBase("webSearch", metadata, addons.Routes{})}
	for _, tc := range []struct {
		from     string
		versions []string
	}{
		{from: "v1.0.3", versions: []string{"v1.0.10", "v1.0.12"}},
		{from: "v1.0.9", versions: []string{"v1.0.10", "v1.0.12"}},
		{from: "v1.0.10", versions: []string{"v1.0.12"}},
		{from: "v1.0.11", versions: []string{"v1.0.12"}},
	} {
		steps, err := addons.UpgradePlan(m, tc.from)
		if err != nil || len(steps) != len(tc.versions) {
			t.Fatalf("unexpected upgrade plan from %s: steps=%+v err=%v", tc.from, steps, err)
		}
		for i, version := range tc.versions {
			if steps[i].Version != version || steps[i].Apply == nil {
				t.Fatalf("unexpected upgrade step from %s: steps=%+v", tc.from, steps)
			}
		}
	}
}

func TestDocumentImageMigrationSQL(t *testing.T) {
	statements := splitDDL(imageMigrationSQL)
	checks := [][]string{
		{
			"ALTER TABLE hg_websearch_document_image",
			"ADD COLUMN description TEXT NULL",
			"ADD COLUMN alt_text VARCHAR(1000) NOT NULL DEFAULT ''",
			"ADD COLUMN title VARCHAR(500) NOT NULL DEFAULT ''",
			"ADD COLUMN width INT UNSIGNED NOT NULL DEFAULT 0",
			"ADD COLUMN height INT UNSIGNED NOT NULL DEFAULT 0",
			"ADD COLUMN source VARCHAR(16) CHARACTER SET ascii COLLATE ascii_bin NOT NULL DEFAULT 'legacy'",
			"ADD COLUMN sort INT UNSIGNED NOT NULL DEFAULT 0",
			"ADD COLUMN image_hash CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NULL",
		},
		{
			"UPDATE hg_websearch_document_image",
			"SET description = '', image_hash = LOWER(SHA2(CAST(image_url AS BINARY), 256))",
			"WHERE description IS NULL AND image_hash IS NULL",
		},
		{
			"SELECT EXISTS (",
			"sort <> 0 OR CAST(source AS BINARY) <> 'legacy' OR width <> 0 OR height <> 0",
			"description IS NULL OR OCTET_LENGTH(description) <> 0",
			"OCTET_LENGTH(alt_text) <> 0 OR OCTET_LENGTH(title) <> 0",
			"image_hash IS NULL OR CAST(image_hash AS BINARY) <> LOWER(SHA2(CAST(image_url AS BINARY), 256))",
		},
		{
			"ALTER TABLE hg_websearch_document_image",
			"MODIFY COLUMN description TEXT NOT NULL",
			"MODIFY COLUMN image_hash CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL",
			"DROP PRIMARY KEY",
			"ADD PRIMARY KEY (document_id, sort)",
			"ADD UNIQUE KEY uk_document_image_hash (document_id, image_hash)",
		},
	}
	if len(statements) != len(checks) {
		t.Fatalf("expected %d migration statements, got %d", len(checks), len(statements))
	}
	if strings.Contains(strings.ToUpper(imageMigrationSQL), "DROP TABLE") || strings.Contains(strings.ToUpper(imageMigrationSQL), "DELETE FROM") {
		t.Fatal("migration must retain the existing image table and rows")
	}
	for i, fragments := range checks {
		for _, fragment := range fragments {
			if !strings.Contains(statements[i], fragment) {
				t.Errorf("migration statement %d missing %q", i+1, fragment)
			}
		}
	}
}

func TestDocumentImageInstallSchema(t *testing.T) {
	if !slices.Contains(schemaStatements, documentImageDDL) {
		t.Fatal("new installs must create the final image table")
	}
	for _, expected := range []string{
		"CREATE TABLE IF NOT EXISTS hg_websearch_document_image (",
		"document_id BIGINT UNSIGNED NOT NULL",
		"image_url VARCHAR(2048) NOT NULL",
		"description TEXT NOT NULL",
		"alt_text VARCHAR(1000) NOT NULL DEFAULT ''",
		"title VARCHAR(500) NOT NULL DEFAULT ''",
		"width INT UNSIGNED NOT NULL DEFAULT 0",
		"height INT UNSIGNED NOT NULL DEFAULT 0",
		"source VARCHAR(16) CHARACTER SET ascii COLLATE ascii_bin NOT NULL DEFAULT 'legacy'",
		"sort INT UNSIGNED NOT NULL DEFAULT 0",
		"image_hash CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL",
		"PRIMARY KEY (document_id, sort)",
		"UNIQUE KEY uk_document_image_hash (document_id, image_hash)",
	} {
		if !strings.Contains(documentImageDDL, expected) {
			t.Errorf("install schema missing %q", expected)
		}
	}
}

func TestClassifyDocumentImageSchemaStages(t *testing.T) {
	legacyColumns := map[string]imageColumn{
		"document_id": {sqlType: "bigint unsigned"},
		"image_url":   {sqlType: "varchar(2048)", charset: "utf8mb4"},
	}
	if stage, err := classifyImageSchema(legacyColumns, legacyImageIndexes); err != nil || stage != imageSchemaLegacy {
		t.Fatalf("legacy shape: stage=%v err=%v", stage, err)
	}

	currentColumns := maps.Clone(legacyColumns)
	maps.Copy(currentColumns, extraImageColumns)
	stagedColumns := maps.Clone(currentColumns)
	for _, name := range []string{"description", "image_hash"} {
		column := stagedColumns[name]
		column.nullable = true
		stagedColumns[name] = column
	}
	if stage, err := classifyImageSchema(stagedColumns, legacyImageIndexes); err != nil || stage != imageSchemaStaged {
		t.Fatalf("staged shape: stage=%v err=%v", stage, err)
	}
	if stage, err := classifyImageSchema(currentColumns, currentImageIndexes); err != nil || stage != imageSchemaCurrent {
		t.Fatalf("current shape: stage=%v err=%v", stage, err)
	}

	for _, tt := range []struct {
		name   string
		mutate func(map[string]imageColumn, []imageIndexColumn)
	}{
		{"partial migration", func(cols map[string]imageColumn, _ []imageIndexColumn) { delete(cols, "description") }},
		{"signed document ID", func(cols map[string]imageColumn, _ []imageIndexColumn) {
			cols["document_id"] = imageColumn{sqlType: "bigint"}
		}},
		{"hash with a default", func(cols map[string]imageColumn, _ []imageIndexColumn) {
			col := cols["image_hash"]
			col.defaultValue.Valid = true
			cols["image_hash"] = col
		}},
		{"nullable description in final shape", func(cols map[string]imageColumn, _ []imageIndexColumn) {
			col := cols["description"]
			col.nullable = true
			cols["description"] = col
		}},
		{"generated hash column", func(cols map[string]imageColumn, _ []imageIndexColumn) {
			col := cols["image_hash"]
			col.hasExtra = true
			cols["image_hash"] = col
		}},
		{"binary hash", func(cols map[string]imageColumn, _ []imageIndexColumn) {
			cols["image_hash"] = imageColumn{sqlType: "binary(32)"}
		}},
		{"nonbinary hash collation", func(cols map[string]imageColumn, _ []imageIndexColumn) {
			col := cols["image_hash"]
			col.collation = "ascii_general_ci"
			cols["image_hash"] = col
		}},
		{"wrong primary key order", func(_ map[string]imageColumn, keys []imageIndexColumn) { keys[0], keys[1] = keys[1], keys[0] }},
		{"nonunique hash index", func(_ map[string]imageColumn, keys []imageIndexColumn) { keys[2].unique, keys[3].unique = false, false }},
		{"prefixed hash index", func(_ map[string]imageColumn, keys []imageIndexColumn) { keys[3].fullBTREE = false }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cols, keys := maps.Clone(currentColumns), slices.Clone(currentImageIndexes)
			tt.mutate(cols, keys)
			if stage, err := classifyImageSchema(cols, keys); stage != imageSchemaUnknown || err == nil || !strings.Contains(err.Error(), documentImageTable) {
				t.Fatalf("unexpected shape: stage=%v err=%v", stage, err)
			}
		})
	}
	if _, err := classifyImageSchema(currentColumns, legacyImageIndexes); err == nil {
		t.Fatal("current columns with legacy indexes should be rejected")
	}
}

var wantImageStatsTypes = map[string]map[string]string{
	"hg_websearch_crawl_job": {"image_stats_version": "TINYINT"},
	"hg_websearch_frontier": {
		"image_candidates":         "INT",
		"image_inserted":           "INT",
		"image_filtered":           "INT",
		"image_duplicates":         "INT",
		"image_scope_filtered":     "INT",
		"image_robots_filtered":    "INT",
		"image_quality_filtered":   "INT",
		"image_limit_filtered":     "INT",
		"image_directive_filtered": "INT",
		"image_policy_error":       "TINYINT",
	},
}

func TestImageStatsInstallAndUpgradeDDL(t *testing.T) {
	fresh := make(map[string][]string)
	for _, ddl := range schemaStatements {
		for table := range wantImageStatsTypes {
			if strings.HasPrefix(ddl, "CREATE TABLE IF NOT EXISTS "+table+" (") {
				for _, line := range strings.Split(ddl, "\n") {
					if def := strings.TrimSpace(line); strings.HasPrefix(def, "image_") {
						fresh[table] = append(fresh[table], strings.TrimSuffix(def, ","))
					}
				}
			}
		}
	}

	pending, err := planImageStatsDDL(nil, false)
	if err != nil || !slices.Equal(pending, splitDDL(imageStatsMigrationSQL)) || len(pending) != len(wantImageStatsTypes) {
		t.Fatalf("unmigrated schema: pending=%v err=%v", pending, err)
	}
	for _, ddl := range pending {
		header, body, _ := strings.Cut(ddl, "\n")
		table := strings.TrimPrefix(header, "ALTER TABLE ")
		var migrated []string
		for _, clause := range strings.Split(body, ",") {
			migrated = append(migrated, strings.TrimPrefix(strings.TrimSpace(clause), "ADD COLUMN "))
		}
		var expected []string
		for name, typ := range wantImageStatsTypes[table] {
			expected = append(expected, name+" "+typ+" UNSIGNED NULL DEFAULT NULL")
		}
		slices.Sort(expected)
		slices.Sort(migrated)
		slices.Sort(fresh[table])
		if len(expected) == 0 || !slices.Equal(fresh[table], expected) || !slices.Equal(migrated, expected) {
			t.Errorf("%s definitions: fresh=%v upgrade=%v want=%v", table, fresh[table], migrated, expected)
		}
		delete(fresh, table)
	}
	if len(fresh) != 0 {
		t.Fatalf("fresh stats tables without a migration: %v", fresh)
	}
}

func TestPlanImageStatsUpgrade(t *testing.T) {
	current := make(map[string]map[string]imageStatsColumn)
	for table, types := range wantImageStatsTypes {
		current[table] = make(map[string]imageStatsColumn)
		for name, typ := range types {
			baseType := strings.ToLower(typ)
			current[table][name] = imageStatsColumn{baseType, baseType + " unsigned", true, true, true}
		}
	}
	version := current[crawlJobTable]["image_stats_version"]
	version.columnType = "tinyint(3) unsigned" // Older MySQL metadata includes a display width.
	current[crawlJobTable]["image_stats_version"] = version
	counter := current[frontierTable]["image_candidates"]
	counter.columnType = "int(10) unsigned"
	current[frontierTable]["image_candidates"] = counter
	if pending, err := planImageStatsDDL(current, false); err != nil || len(pending) != 0 {
		t.Fatalf("already migrated: pending=%v err=%v", pending, err)
	}

	partial := maps.Clone(current)
	partial[frontierTable] = maps.Clone(current[frontierTable])
	delete(partial[frontierTable], "image_duplicates")
	delete(partial[frontierTable], "image_policy_error")
	want := []string{"ALTER TABLE hg_websearch_frontier\n  ADD COLUMN image_duplicates INT UNSIGNED NULL DEFAULT NULL,\n  ADD COLUMN image_policy_error TINYINT UNSIGNED NULL DEFAULT NULL"}
	if pending, err := planImageStatsDDL(partial, false); err != nil || !slices.Equal(pending, want) {
		t.Fatalf("partially migrated: pending=%v err=%v", pending, err)
	}

	// Place the bad definition in the second table; even the first ALTER must not be returned.
	for _, tc := range []struct {
		name string
		edit func(*imageStatsColumn)
	}{
		{"signed", func(c *imageStatsColumn) { c.columnType = "int(11)" }},
		{"zerofill", func(c *imageStatsColumn) { c.columnType = "int(10) unsigned zerofill" }},
		{"wrong size", func(c *imageStatsColumn) { c.dataType, c.columnType = "bigint", "bigint unsigned" }},
		{"wrong metadata type", func(c *imageStatsColumn) { c.dataType = "bigint" }},
		{"not nullable", func(c *imageStatsColumn) { c.nullable = false }},
		{"non-null default", func(c *imageStatsColumn) { c.nullDefault = false }},
		{"not a regular column", func(c *imageStatsColumn) { c.plain = false }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := current[frontierTable]["image_candidates"]
			tc.edit(&bad)
			for _, table := range []string{frontierTable, "hg_addon_websearch_frontier"} {
				cols := map[string]map[string]imageStatsColumn{table: {"image_candidates": bad}}
				if pending, err := planImageStatsDDL(cols, table != frontierTable); len(pending) != 0 || err == nil || !strings.Contains(err.Error(), table+".image_candidates") {
					t.Fatalf("incompatible schema: pending=%v err=%v", pending, err)
				}
			}
		})
	}
}
