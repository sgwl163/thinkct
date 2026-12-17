package sys

import (
	"strings"
	"testing"
	"time"

	"hotgo/addons/webSearch/crawler"
)

func TestImageSearchSQLBindsMetadataQueryAndFilters(t *testing.T) {
	cutoff := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	for _, phrase := range []string{"电源", "电源 24%"} {
		plan := buildSearchPlan(phrase)
		query, args := imageSearchSQL(plan, []int64{3, 5}, cutoff)
		if strings.Count(query, "?") != len(args) || strings.Contains(query, phrase) {
			t.Fatalf("image search did not bind parameters: %q, %v", query, args)
		}
		if args[0] != int64(3) || args[1] != int64(5) || args[2] != phrase {
			t.Fatalf("unexpected first arguments: %v", args)
		}
		_, matchArgs := imageCandidateWhere(plan)
		if args[2+len(matchArgs)] != cutoff || args[3+len(matchArgs)] != phrase {
			t.Fatalf("time cutoff and rank placeholders are out of order: %v", args)
		}
		for _, fragment := range []string{"LOWER(i.description)", "LOWER(i.alt_text)", "LOWER(i.title)", "LOWER(d.title)", "d.status=1", "s.status=1", "s.deleted_at IS NULL", "d.fetched_at >= ?", "s.qp_weight DESC,d.fetched_at DESC,d.id ASC,i.sort ASC"} {
			if !strings.Contains(query, fragment) {
				t.Errorf("query is missing %q", fragment)
			}
		}
	}
}

func TestImageResultSetFiltersBeforeDeduplicatingAndPaging(t *testing.T) {
	allowed := searchAllowedHosts("https://example.com/", `[" CDN.Example.com. "]`)
	restricted := searchAllowedHosts("https://example.com/", `[]`)
	rows := []struct {
		row   imageSearchRow
		hosts map[string]bool
	}{
		{imageSearchRow{DocumentID: 1, ImageURL: "https://cdn.example.com/power.png"}, restricted},
		{imageSearchRow{DocumentID: 2, ImageURL: "https://CDN.example.com:443/power.png#legacy", Description: "开关电源", SourceURL: "https://example.com/product"}, allowed},
		{imageSearchRow{DocumentID: 3, ImageURL: "https://cdn.example.com/power.png"}, allowed},
		{imageSearchRow{DocumentID: 4, ImageURL: "http://example.com/non-https.png"}, allowed},
		{imageSearchRow{DocumentID: 5, Sort: 1, ImageURL: "https://example.com/model.png", AltText: "电源尺寸", Width: 240, Height: 180}, allowed},
		{imageSearchRow{DocumentID: 6, ImageURL: "https://example.com/legacy.png", SourceTitle: "电源目录"}, allowed},
	}
	for offset := 0; offset < 4; offset++ {
		set := imageResultSet{seen: make(map[[32]byte]bool), offset: int64(offset), limit: 1}
		for _, candidate := range rows {
			set.add(candidate.row, candidate.hosts)
		}
		if set.total != 3 || len(set.results) != min(1, 3-offset) {
			t.Fatalf("offset %d: total=%d results=%+v", offset, set.total, set.results)
		}
		switch offset {
		case 0:
			if r := set.results[0]; r.ID != "2-0" || r.ImageURL != "https://cdn.example.com/power.png" || r.Description != "开关电源" || r.SourceURL == "" {
				t.Fatalf("first allowed ranked duplicate should win: %+v", r)
			}
		case 1:
			if r := set.results[0]; r.ID != "5-1" || r.Description != "电源尺寸" || r.Width != 240 || r.Height != 180 {
				t.Fatalf("second page should contain the next distinct image: %+v", r)
			}
		case 2:
			if r := set.results[0]; r.Description != "" || r.SourceTitle != "电源目录" {
				t.Fatalf("legacy row should keep missing metadata distinct from source title: %+v", r)
			}
		}
	}
}

func TestSearchImageURLRejectsUnsafeTargets(t *testing.T) {
	hosts := searchAllowedHosts("https://example.com/", "cdn.example.com,127.0.0.1")
	for _, raw := range []string{
		"https://127.0.0.1/a.png", "data:image/png;base64,abc", "https://example.com@cdn.example.com/a.png",
		"https://cdn.example.com:8443/a.png", `https://example.com\a.png`, "//example.com/a.png", "https://unlisted.example.com/a.png",
	} {
		if got := searchImageURL(raw, hosts); got != "" {
			t.Errorf("searchImageURL(%q) = %q, want rejection", raw, got)
		}
	}
}

func TestIndexedImageRowsKeepCoverAndUpdateMetadataWithoutChangingHash(t *testing.T) {
	images := []crawler.Image{
		{URL: "https://example.com/first.png", Source: "og", Description: "原描述"},
		{URL: "https://example.com/second.png", AltText: "电源", Width: 800, Height: 600, Source: "img"},
	}
	first := indexedImageRows(42, images)
	images[0].Description = "新描述"
	second := indexedImageRows(42, images)
	if len(first) != 2 || first[0]["sort"] != 0 || first[1]["sort"] != 1 || first[0]["document_id"] != int64(42) {
		t.Fatalf("incorrect image rows or cover order: %+v", first)
	}
	if second[0]["description"] != "新描述" || first[0]["image_hash"] != second[0]["image_hash"] || first[0]["image_hash"] == first[1]["image_hash"] || len(first[0]["image_hash"].(string)) != 64 {
		t.Fatalf("image hash must depend on URL only: old=%+v new=%+v", first, second)
	}
	if first[1]["alt_text"] != "电源" || first[1]["width"] != 800 || first[1]["height"] != 600 || len(indexedImageRows(42, nil)) != 0 {
		t.Fatalf("dimensions or empty image set were not preserved: %+v", first)
	}
}
