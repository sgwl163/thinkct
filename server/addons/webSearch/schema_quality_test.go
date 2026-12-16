package webSearch

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestQualityUpgrade(t *testing.T) {
	var manifest struct {
		Tables []string `json:"tables"`
	}
	if err := json.Unmarshal(metadata, &manifest); err != nil {
		t.Fatal(err)
	}
	ddl := qualityStatements()
	if len(ddl) != 2 {
		t.Fatal("expected two independent statements")
	}
	for i, table := range []string{"hg_websearch_search_event", "hg_websearch_click_event"} {
		if !slices.Contains(manifest.Tables, table) || !strings.Contains(ddl[i], "CREATE TABLE IF NOT EXISTS "+table+" (") || !strings.Contains(ddl[i], "KEY idx_created (created_at)") {
			t.Fatal(table)
		}
	}
	if !strings.Contains(ddl[1], "PRIMARY KEY (search_id, source, document_id)") {
		t.Fatal("missing click deduplication")
	}
}
