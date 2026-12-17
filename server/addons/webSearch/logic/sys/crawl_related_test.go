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

func TestApplyCrawlResultPersistsZeroAndNoIndexResults(t *testing.T) {
	for _, tc := range []struct {
		name      string
		page      crawler.Page
		fetchErr  error
		wantSave  bool
		wantState int
	}{
		{name: "successful zero images", page: crawler.Page{}, wantSave: true, wantState: frontierDone},
		{name: "noindex cleanup", page: crawler.Page{NoIndex: true}, fetchErr: crawler.ErrExcluded, wantSave: true, wantState: frontierExcluded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var saved, enqueued, finished bool
			var state int
			err := applyCrawlResult(tc.page, tc.fetchErr, crawlResultActions{
				save:    func() error { saved = true; return nil },
				enqueue: func() error { enqueued = true; return nil },
				finish:  func(status int, _ string) error { finished, state = true, status; return nil },
				retry:   func(error, imagePolicyState) error { return errors.New("unexpected retry") },
			})
			if err != nil || !saved || !enqueued || !finished || state != tc.wantState {
				t.Fatalf("saved=%t enqueued=%t finished=%t state=%d err=%v", saved, enqueued, finished, state, err)
			}
		})
	}
}

func TestApplyCrawlResultKeepsRetrySeparateFromSavedSnapshot(t *testing.T) {
	var saveCalls, retryCalls int
	var gotPolicy imagePolicyState
	err := applyCrawlResult(crawler.Page{ImageStats: crawler.ImageStats{PolicyError: true}}, crawler.ErrImagePolicyUnavailable, crawlResultActions{
		save:    func() error { saveCalls++; return nil },
		enqueue: func() error { return nil },
		finish:  func(int, string) error { return errors.New("unexpected finish") },
		retry:   func(_ error, policy imagePolicyState) error { retryCalls++; gotPolicy = policy; return nil },
	})
	if err != nil || saveCalls != 0 || retryCalls != 1 || gotPolicy != imagePolicyUnavailable {
		t.Fatalf("save=%d retry=%d policy=%d err=%v", saveCalls, retryCalls, gotPolicy, err)
	}
}

func TestApplyCrawlResultDoesNotFinishAfterSaveFailure(t *testing.T) {
	saveErr := errors.New("save failed")
	var retries, finishes int
	err := applyCrawlResult(crawler.Page{}, nil, crawlResultActions{
		save:    func() error { return saveErr },
		enqueue: func() error { return nil },
		finish:  func(int, string) error { finishes++; return nil },
		retry: func(got error, policy imagePolicyState) error {
			retries++
			if !errors.Is(got, saveErr) || policy != imagePolicyClear {
				t.Fatalf("retry got=%v policy=%d", got, policy)
			}
			return nil
		},
	})
	if err != nil || retries != 1 || finishes != 0 {
		t.Fatalf("retries=%d finishes=%d err=%v", retries, finishes, err)
	}
}

func TestApplyCrawlResultEnqueueFailureRetriesAfterSavedSnapshot(t *testing.T) {
	enqueueErr := errors.New("enqueue failed")
	var events []string
	var retryPolicy imagePolicyState
	err := applyCrawlResult(crawler.Page{}, nil, crawlResultActions{
		save:    func() error { events = append(events, "save"); return nil },
		enqueue: func() error { events = append(events, "enqueue"); return enqueueErr },
		finish:  func(int, string) error { events = append(events, "finish"); return nil },
		retry: func(got error, policy imagePolicyState) error {
			events = append(events, "retry")
			if !errors.Is(got, enqueueErr) {
				t.Fatalf("retry error=%v", got)
			}
			retryPolicy = policy
			return nil
		},
	})
	if err != nil || !slices.Equal(events, []string{"save", "enqueue", "retry"}) || retryPolicy != imagePolicyClear {
		t.Fatalf("events=%v policy=%d err=%v", events, retryPolicy, err)
	}
}

func TestApplyCrawlResultDoesNotRetryWhenLeaseWasLost(t *testing.T) {
	var retries int
	err := applyCrawlResult(crawler.Page{}, nil, crawlResultActions{
		save:    func() error { return errFrontierLeaseLost },
		enqueue: func() error { return nil },
		finish:  func(int, string) error { return nil },
		retry:   func(error, imagePolicyState) error { retries++; return nil },
	})
	if !errors.Is(err, errFrontierLeaseLost) || retries != 0 {
		t.Fatalf("err=%v retries=%d", err, retries)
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
