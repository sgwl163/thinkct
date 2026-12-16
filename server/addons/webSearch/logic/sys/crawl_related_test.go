package sys

import (
	"context"
	"errors"
	"hotgo/addons/webSearch/crawler"
	"hotgo/addons/webSearch/model/input/sysin"
	"slices"
	"strings"
	"testing"
)

func TestRetryStartsNewJob(t *testing.T) {
	for _, status := range []string{"completed", "completed_with_errors", "failed", "cancelled", "running", "queued"} {
		job := sysin.JobModel{ID: 5, SiteID: 7, Status: status}
		calls := 0
		start := func(_ context.Context, in *sysin.SiteCrawlInp) (int64, error) {
			calls++
			if in.SiteID != 7 {
				t.Fatalf("wrong site %v", in)
			}
			return 12, nil
		}
		id, err := retryJob(t.Context(), job, start)
		if status == "running" || status == "queued" {
			if err == nil || calls != 0 {
				t.Errorf("restarted %s", status)
			}
		} else if err != nil || calls != 1 || id != 12 {
			t.Errorf("%s id=%d calls=%d err=%v", status, id, calls, err)
		}
	}
	disabled := errors.New("disabled")
	id, err := retryJob(t.Context(), sysin.JobModel{ID: 5, SiteID: 7, Status: "failed"}, func(context.Context, *sysin.SiteCrawlInp) (int64, error) { return 0, disabled })
	if id != 0 || !errors.Is(err, disabled) {
		t.Fatalf("disabled site: %d %v", id, err)
	}
}

func TestSeedScope(t *testing.T) {
	site := siteConfig{StartURL: "https://example.org#fragment", AllowedHosts: `["example.org"]`}
	if _, seed, err := site.clientAndSeed(); err != nil || seed != "https://example.org/" {
		t.Fatalf("legacy: %s %v", seed, err)
	}
	for _, rule := range []string{`["/docs/"]`, `["//host"]`, `["/ab$c"]`, `["/a#x"]`, `["/****"]`, `["/%ZZ"]`, `null`, `not-json`} {
		site.IncludePatterns = rule
		if _, _, err := site.clientAndSeed(); err == nil {
			t.Errorf("accepted %s", rule)
		}
	}
	site.IncludePatterns = `["/$"]`
	site.ExcludePatterns = `["/"]`
	if _, _, err := site.clientAndSeed(); err == nil {
		t.Fatal("accepted excluded seed")
	}
	if sysin.ValidateURLPatterns([]string{"/" + strings.Repeat("x", 300)}) == nil || sysin.ValidateURLPatterns(make([]string, 51)) == nil {
		t.Fatal("rule limits ignored")
	}
}

func TestNoIndexRemovesOnlyAffectedURLs(t *testing.T) {
	item := workItem{SiteID: 3, URL: "https://example.org/start"}
	page := crawler.Page{NoIndex: true, URL: "https://example.org/final", Links: []string{"https://example.org/next"}}
	var removed []string
	err := purgeNoIndex(t.Context(), item, page, func(_ context.Context, site int64, raw string) error {
		if site != 3 {
			t.Fatal(site)
		}
		removed = append(removed, raw)
		return nil
	})
	if err != nil || !slices.Equal(removed, []string{page.URL, item.URL}) {
		t.Fatalf("removed %v err=%v", removed, err)
	}
}

func TestRelatedResults(t *testing.T) {
	rows := []sysin.SearchResult{
		{Title: "搜索教程 - 示例站", URL: "https://example.org/a", SiteName: "示例站"},
		{Title: "搜索教程", URL: "https://example.org/a#part"},
		{Title: "站内搜索 | 使用指南", URL: "https://example.org/b"},
		{Title: "搜索", URL: "https://example.org/c"},
	}
	main, extra := splitResults(rows, 1)
	if len(main) != 1 || len(extra) != 2 || extra[0].URL != rows[2].URL {
		t.Fatalf("main=%v extra=%v", main, extra)
	}
	if got := relatedSearches("搜索", rows); !slices.Equal(got, []string{"搜索教程", "站内搜索", "使用指南"}) {
		t.Fatalf("terms=%v", got)
	}
	if _, extra = splitResults(rows, 10); len(extra) != 0 {
		t.Fatalf("unexpected extra=%v", extra)
	}
}
