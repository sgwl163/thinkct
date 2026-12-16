package search

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestQueryBodyRestrictsToEnabledSitesAndRanksTitle(t *testing.T) {
	q := Query{Query: "中文搜索", Page: 2, PageSize: 10, Site: " Docs.Example.com. ", Period: "week", SiteIDs: []int64{4, 9}}
	encoded, err := json.Marshal(q.requestBody())
	if err != nil {
		t.Fatal(err)
	}
	text := string(encoded)
	for _, fragment := range []string{`"site_id":[4,9]`, `"host":"docs.example.com"`, `"title^4"`, `"snippet^2"`, `"content"`, `"now-1w"`, `"from":10`, `"size":10`} {
		if !strings.Contains(text, fragment) {
			t.Errorf("query body missing %s in %s", fragment, text)
		}
	}
}

func TestSearchBoundsAndEmptyEnabledSites(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("empty enabled site set must not query index") }))
	defer server.Close()
	t.Setenv("WEBSEARCH_OPENSEARCH_URL", server.URL)
	t.Setenv("WEBSEARCH_INDEX", "test-index")
	store, err := NewOpenSearch()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.Search(context.Background(), Query{Query: "x", Page: 101, PageSize: 10, SiteIDs: []int64{1}}); err == nil {
		t.Fatal("expected max page validation")
	}
	if _, err = store.Search(context.Background(), Query{Query: "", Page: 1, PageSize: 10, SiteIDs: []int64{1}}); err == nil {
		t.Fatal("expected empty query validation")
	}
	res, err := store.Search(context.Background(), Query{Query: "valid", Page: 1, PageSize: 10})
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 0 || len(res.Results) != 0 || res.Query != "valid" {
		t.Fatalf("unexpected empty result: %#v", res)
	}
}

func TestSearchDecodesResultsAndRejectsPartial(t *testing.T) {
	for _, tc := range []struct {
		name, response string
		wantErr        bool
	}{
		{"complete", `{"timed_out":false,"_shards":{"failed":0},"hits":{"total":{"value":1,"relation":"eq"},"hits":[{"_id":"d1","_source":{"site_id":3,"site_name":"Docs","host":"docs.example","url":"https://docs.example/a","title":"标题","snippet":"正文"}}]}}`, false},
		{"partial", `{"timed_out":true,"_shards":{"failed":0},"hits":{"total":{"value":1,"relation":"eq"},"hits":[]}}`, true},
		{"missing-shards", `{"timed_out":false,"hits":{"total":{"value":0,"relation":"eq"},"hits":[]}}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/websearch-documents/_search" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				_, _ = w.Write([]byte(tc.response))
			}))
			defer server.Close()
			store := &OpenSearch{baseURL: server.URL, alias: defaultAlias, client: server.Client()}
			res, err := store.Search(context.Background(), Query{Query: "标题", Page: 1, PageSize: 10, SiteIDs: []int64{3}})
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected incomplete response error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if res.Total != 1 || len(res.Results) != 1 || res.Results[0].ID != "d1" || res.Results[0].SiteName != "Docs" {
				t.Fatalf("unexpected results %#v", res)
			}
		})
	}
}

func TestEnsureCreatesVersionIndexAndPreservesExistingAlias(t *testing.T) {
	created := false
	putCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/_alias/websearch-documents":
			if created {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"websearch-documents-v2":{"aliases":{"websearch-documents":{"is_write_index":true}}}}`))
			} else {
				w.WriteHeader(http.StatusNotFound)
			}
		case r.Method == http.MethodPut && r.URL.Path == "/websearch-documents-v1":
			putCount++
			var mapping map[string]any
			if err := json.NewDecoder(r.Body).Decode(&mapping); err != nil {
				t.Error(err)
			}
			encoded, _ := json.Marshal(mapping)
			for _, field := range []string{`"cjk_bigram"`, `"id":{"type":"keyword"}`, `"aliases"`} {
				if !strings.Contains(string(encoded), field) {
					t.Errorf("mapping missing %s", field)
				}
			}
			created = true
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"acknowledged":true}`))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	store := &OpenSearch{baseURL: server.URL, alias: defaultAlias, index: defaultAlias + "-v1", client: server.Client()}
	if err := store.Ensure(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := store.Ensure(context.Background()); err != nil {
		t.Fatal(err)
	}
	if putCount != 1 {
		t.Fatalf("expected one version index creation, got %d", putCount)
	}
}

func TestEnsureRejectsMalformedAliasResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/_alias/websearch-documents" {
			_, _ = w.Write([]byte(`{"one":{"aliases":{"websearch-documents":{} }},"two":{"aliases":{"websearch-documents":{} }}}`))
			return
		}
		t.Errorf("unexpected request %s", r.URL.Path)
	}))
	defer server.Close()
	store := &OpenSearch{baseURL: server.URL, alias: defaultAlias, index: defaultAlias + "-v1", client: server.Client()}
	if err := store.Ensure(context.Background()); err == nil {
		t.Fatal("expected multi-index alias to be rejected")
	}
}

func TestNewOpenSearchConfigValidation(t *testing.T) {
	for _, tc := range []struct{ name, url, index string }{
		{"query", "http://localhost:9200?x=1", ""},
		{"credentials", "http://user:pass@localhost:9200", ""},
		{"bad-alias", "http://localhost:9200", "_private"},
		{"long-alias", "http://localhost:9200", strings.Repeat("a", 254)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("WEBSEARCH_OPENSEARCH_URL", tc.url)
			t.Setenv("WEBSEARCH_INDEX", tc.index)
			if _, err := NewOpenSearch(); err == nil {
				t.Fatal("expected configuration error")
			}
		})
	}
}

func TestBulkValidatesEveryItemAndDeleteNotFound(t *testing.T) {
	for _, tc := range []struct {
		name, action, response string
		wantErr                bool
	}{
		{"index-failure", "index", `{"errors":true,"items":[{"index":{"_id":"d1","status":429,"error":{"type":"rejected"}}}]}`, true},
		{"index-missing-item", "index", `{"errors":false,"items":[]}`, true},
		{"index-errors-flag-wrong", "index", `{"errors":false,"items":[{"index":{"_id":"d1","status":500}}]}`, true},
		{"delete-failure", "delete", `{"errors":true,"items":[{"delete":{"_id":"d1","status":500,"error":{"type":"failed"}}}]}`, true},
		{"delete-idempotent-missing", "delete", `{"errors":true,"items":[{"delete":{"_id":"d1","status":404,"result":"not_found"}}]}`, false},
		{"delete-notfound-with-error", "delete", `{"errors":true,"items":[{"delete":{"_id":"d1","status":404,"result":"not_found","error":{"type":"security_exception"}}}]}`, true},
		{"delete-mixed-missing-and-success", "delete", `{"errors":true,"items":[{"delete":{"_id":"d1","status":404,"result":"not_found"}},{"delete":{"_id":"d2","status":200,"result":"deleted"}}]}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("require_alias") != "true" {
					t.Error("bulk request must require an existing alias")
				}
				if r.Header.Get("Content-Type") != "application/x-ndjson" {
					t.Errorf("unexpected content type %q", r.Header.Get("Content-Type"))
				}
				_, _ = w.Write([]byte(tc.response))
			}))
			defer server.Close()
			store := &OpenSearch{baseURL: server.URL, alias: defaultAlias, client: server.Client()}
			var err error
			if tc.action == "index" {
				err = store.Index(context.Background(), []Document{{ID: "d1", URL: "https://example.test"}})
			} else {
				if tc.name == "delete-mixed-missing-and-success" {
					err = store.Delete(context.Background(), []string{"d1", "d2"})
				} else {
					err = store.Delete(context.Background(), []string{"d1"})
				}
			}
			if (err != nil) != tc.wantErr {
				t.Fatalf("error=%v, wantErr=%v", err, tc.wantErr)
			}
		})
	}
}

func TestBulkRejectsInvalidDocumentAndCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("invalid input should not call OpenSearch") }))
	defer server.Close()
	store := &OpenSearch{baseURL: server.URL, alias: defaultAlias, client: server.Client()}
	if err := store.Index(context.Background(), []Document{{ID: "bad\nid"}}); err == nil {
		t.Fatal("expected invalid ID")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := store.Delete(ctx, []string{"d1"}); err == nil {
		t.Fatal("expected canceled request error")
	}
}

func TestEnvironmentConfigurationIsUsed(t *testing.T) {
	t.Setenv("WEBSEARCH_OPENSEARCH_URL", "http://127.0.0.1:9200")
	t.Setenv("WEBSEARCH_INDEX", "test-index")
	t.Setenv("WEBSEARCH_OPENSEARCH_USERNAME", "")
	t.Setenv("WEBSEARCH_OPENSEARCH_PASSWORD", "")
	store, err := NewOpenSearch()
	if err != nil {
		t.Fatal(err)
	}
	if store.alias != "test-index" || store.index != "test-index-v1" {
		t.Fatalf("unexpected alias/index %q/%q", store.alias, store.index)
	}
}
