package sys

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"hotgo/addons/webSearch/consts"
	"hotgo/addons/webSearch/global"
	"hotgo/addons/webSearch/model/input/sysin"
	"hotgo/addons/webSearch/service"
	"hotgo/internal/library/addons"
	core "hotgo/internal/service"
)

func TestExtensionMatches(t *testing.T) {
	for _, tc := range []struct {
		mode, terms, query string
		want               bool
	}{
		{"exact", "中文 | Go ", " go ", true}, {"exact", "Go", "Golang", false},
		{"contains", "go|测试", "LEARN GO", true}, {"contains", "go|测试", "测试中", true},
		{"contains", "| ", "anything", false}, {"regex", "^Go$", "Go", true},
		{"regex", "^Go$", "go", false}, {"regex", "^go$", "Go", false},
		{"regex", "(?i)^go$", "Go", true}, {"regex", "[", "Go", false},
		{"other", "go", "go", false},
	} {
		rule := sysin.ExtensionModel{MatchMode: tc.mode, Keywords: tc.terms, Status: 1, Audience: "all", Position: 1}
		if got := extensionMatches(rule, tc.query, "desktop"); got != tc.want {
			t.Errorf("%+v: got %v", tc, got)
		}
	}
}

func TestMatchExtensionsOrderAndFilters(t *testing.T) {
	ctx := t.Context()
	in := &sysin.SearchInp{Page: 1, Device: "desktop", Query: "Go"}
	base := sysin.ExtensionModel{MatchMode: "exact", Keywords: "go", Audience: "all", Status: 1, Position: 1, Content: `<b>{q}</b>`}
	rows := make([]sysin.ExtensionModel, 10)
	for i := range rows {
		rows[i] = base
		rows[i].ID = int64(i + 1)
	}
	rows[0].Sort = 5
	rows[1].Audience = "mobile"
	rows[2].Status = 2
	rows[3].Position = 11
	rows[4].Content = `<script>ignored</script>`
	rows[5].Content = strings.Repeat("x", 20001)
	rows[6].ID, rows[6].Audience = 9007199254740993, "desktop"
	rows[7].Position, rows[7].Content, rows[7].SidebarContent = 10, "", `side {$q}`
	rows[8].Position = 0
	rows[9].MatchMode, rows[9].Keywords = "regex", "["
	got, err := matchExtensions(ctx, rows, in)
	if err != nil || len(got) != 3 || got[0].ID != "8" || got[1].ID != "9007199254740993" || got[2].ID != "1" ||
		got[0].Position != 10 || got[0].SidebarContent != "side Go" || got[1].Content != "<b>Go</b>" {
		t.Fatalf("unexpected extensions: %+v, %v", got, err)
	}
	in.Page = 2
	if got, err = service.SysExtension().Match(ctx, in); err != nil || got == nil || len(got) != 0 {
		t.Fatalf("page 2: %v, %v", got, err)
	}
	in.Page = 1
	if got, err = matchExtensions(ctx, make([]sysin.ExtensionModel, consts.ExtensionLimit+1), in); err == nil || got != nil {
		t.Error("excess rules should return an error without partial results")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err = matchExtensions(canceled, rows, in); !errors.Is(err, context.Canceled) {
		t.Errorf("cancellation: %v", err)
	}
	large := make([]sysin.ExtensionModel, 60)
	for i := range large {
		large[i] = base
		large[i].ID = int64(i + 1)
		large[i].Content = strings.Repeat("x", 19000)
	}
	if got, err := matchExtensions(ctx, large, in); err == nil || got != nil {
		t.Errorf("oversized aggregate rendered output accepted: %d results, %v", len(got), err)
	}
}

type extensionMatchStub struct {
	service.ISysExtension
	calls int
	err   error
}

func (s *extensionMatchStub) Match(context.Context, *sysin.SearchInp) ([]sysin.SearchExtension, error) {
	s.calls++
	return []sysin.SearchExtension{{ID: "9", Content: "extra"}}, s.err
}

func TestAttachExtensionsPreservesSearch(t *testing.T) {
	stub := &extensionMatchStub{ISysExtension: service.SysExtension()}
	service.RegisterSysExtension(stub)
	t.Cleanup(func() { service.RegisterSysExtension(stub.ISysExtension) })
	in := &sysin.SearchInp{Page: 1, Query: "word"}
	empty := &sysin.SearchModel{Results: []sysin.SearchResult{}}
	attachExtensions(t.Context(), in, empty)
	if len(empty.Extensions) != 1 || len(empty.Results) != 0 || empty.Total != 0 {
		t.Fatalf("empty search: %+v", empty)
	}
	organic := sysin.SearchModel{Total: 25, SearchID: "search", HasMore: true, Results: []sysin.SearchResult{{ID: "2"}, {ID: "1"}},
		Recommendations: []sysin.SearchResult{{ID: "3"}}, Sponsored: []sysin.Sponsored{{Brand: "brand"}}}
	want := idsForPage(&organic)
	result := organic
	attachExtensions(t.Context(), in, &result)
	if len(result.Extensions) != 1 || !reflect.DeepEqual(idsForPage(&result), want) {
		t.Fatalf("unexpected analytics IDs: %+v", result)
	}
	result.Extensions = nil
	stub.err = context.DeadlineExceeded
	attachExtensions(t.Context(), in, &result)
	if !reflect.DeepEqual(result, organic) {
		t.Fatalf("failed extension changed search: %+v", result)
	}
	in.Page = 2
	attachExtensions(t.Context(), in, &result)
	if stub.calls != 3 {
		t.Errorf("unexpected match count: %d", stub.calls)
	}
}

type extensionSettingsStub struct{ core.ISysAddonsConfig }

func (extensionSettingsStub) GetSettings(context.Context, string) (map[string]any, error) {
	return map[string]any{"blockedTerms": "blocked"}, nil
}

func TestDraftPreviewAndBlockedSearch(t *testing.T) {
	ctx := t.Context()
	global.Init(ctx, &addons.Skeleton{Name: "webSearch"})
	core.RegisterSysAddonsConfig(extensionSettingsStub{})
	t.Cleanup(func() {
		global.Init(ctx, nil)
		core.RegisterSysAddonsConfig(nil)
	})
	in := &sysin.ExtensionPreviewInp{Query: "Go & 搜索", Device: "mobile", Rule: &sysin.ExtensionEditInp{
		ID: 3, Name: "draft", Status: 2, Audience: "mobile", Position: 1, MatchMode: "contains", Keywords: "go", Content: `<p>{q}</p>`, SidebarContent: `{$q}`,
	}}
	got, err := service.SysExtension().Preview(ctx, in)
	if err != nil || got.MatchedCount != 1 || len(got.Extensions) != 1 || got.Extensions[0].ID != "0" || got.Extensions[0].Content != `<p>Go &amp; 搜索</p>` || got.Extensions[0].SidebarContent != `Go &amp; 搜索` {
		t.Fatalf("draft: %+v, %v", got, err)
	}
	in.Page = 2
	got, err = service.SysExtension().Preview(ctx, in)
	body, marshalErr := json.Marshal(got)
	if err != nil || marshalErr != nil || string(body) != `{"extensions":[],"matchedCount":0}` {
		t.Fatalf("empty preview: %s, %v, %v", body, err, marshalErr)
	}
	in.Query, in.Page = "Go BLOCKED", 1
	if _, err = service.SysExtension().Preview(ctx, in); err == nil || !strings.Contains(err.Error(), "屏蔽词") {
		t.Errorf("blocked preview: %v", err)
	}
	if _, err = service.SysSearch().Search(ctx, &sysin.SearchInp{Query: in.Query}); err == nil || !strings.Contains(err.Error(), "屏蔽词") {
		t.Errorf("blocked search: %v", err)
	}
}
