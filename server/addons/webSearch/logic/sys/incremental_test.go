package sys

import (
	"database/sql"
	"errors"
	"testing"
)

func TestMissingDocumentIsRecoverable(t *testing.T) {
	if !isNoRows(sql.ErrNoRows) || !isNoRows(errors.Join(sql.ErrNoRows, errors.New("wrapped"))) {
		t.Fatal("missing document should be treated as an empty prior record")
	}
	if isNoRows(errors.New("database unavailable")) {
		t.Fatal("unrelated database errors must still fail")
	}
}

func TestSingleURLRetryNeverExpands(t *testing.T) {
	item := workItem{Depth: singleURLDepth, Attempts: 1}
	for _, depth := range []int{0, 1, 8} {
		site := siteConfig{MaxDepth: depth, MaxPages: 30}
		if item.canExpand(site) || mapBudget(site, item) != 0 {
			t.Fatalf("single URL expanded at site depth %d", depth)
		}
		if (workItem{}).canExpand(site) != (depth > 0) || (workItem{Depth: depth}).canExpand(site) {
			t.Fatalf("incorrect HTML depth limit at %d", depth)
		}
	}
}

func TestCrawlDecisions(t *testing.T) {
	if needsBodyWrite("abc", "abc", true) || !needsBodyWrite("a", "b", true) || !needsBodyWrite("a", "a", false) {
		t.Fatal("body change or repair decision")
	}
	site := siteConfig{MaxDepth: 2, MaxPages: 30}
	if mapBudget(site, workItem{Attempts: 1}) != 29 || mapBudget(site, workItem{Attempts: 2}) != 0 || mapBudget(site, workItem{Attempts: 1, Depth: 2}) != 0 {
		t.Fatal("discovery must run once on a full seed")
	}
	site.MaxDepth = 0
	if mapBudget(site, workItem{Attempts: 1}) != 0 {
		t.Fatal("depth zero")
	}
}
