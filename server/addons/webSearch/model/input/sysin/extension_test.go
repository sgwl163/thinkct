package sysin

import (
	"math"
	"strings"
	"testing"
)

func validExtensionInput() ExtensionEditInp {
	return ExtensionEditInp{Name: "测试", Audience: "all", MatchMode: "exact", Keywords: "Go | 搜索", Position: 1, Content: "<p>{q}</p>", Status: 1}
}

func TestExtensionEditFilter(t *testing.T) {
	ctx := t.Context()
	in := validExtensionInput()
	in.Name, in.Keywords = strings.Repeat("名", 100), strings.Repeat("词", 1000)
	in.Status, in.Sort, in.Position = 2, math.MaxInt32, 10
	in.Content, in.SidebarContent = "<script>unused</script>", `<b style="color:red">侧栏</b>`
	if err := in.Filter(ctx); err != nil || in.Content != "" || in.SidebarContent != "<b>侧栏</b>" {
		t.Fatalf("valid sidebar-only rule: %q, %q, %v", in.Content, in.SidebarContent, err)
	}
	for name, change := range map[string]func(*ExtensionEditInp){
		"negative id":        func(in *ExtensionEditInp) { in.ID = -1 },
		"empty name":         func(in *ExtensionEditInp) { in.Name = " " },
		"long name":          func(in *ExtensionEditInp) { in.Name = strings.Repeat("名", 101) },
		"missing audience":   func(in *ExtensionEditInp) { in.Audience = "" },
		"unknown audience":   func(in *ExtensionEditInp) { in.Audience = "tablet" },
		"missing mode":       func(in *ExtensionEditInp) { in.MatchMode = "" },
		"unknown mode":       func(in *ExtensionEditInp) { in.MatchMode = "prefix" },
		"empty keywords":     func(in *ExtensionEditInp) { in.Keywords = "  " },
		"long keywords":      func(in *ExtensionEditInp) { in.Keywords = strings.Repeat("词", 1001) },
		"empty term":         func(in *ExtensionEditInp) { in.Keywords = "go| |search" },
		"trailing separator": func(in *ExtensionEditInp) { in.MatchMode, in.Keywords = "contains", "go|" },
		"invalid regex":      func(in *ExtensionEditInp) { in.MatchMode, in.Keywords = "regex", "[" },
		"missing position":   func(in *ExtensionEditInp) { in.Position = 0 },
		"high position":      func(in *ExtensionEditInp) { in.Position = 11 },
		"negative sort":      func(in *ExtensionEditInp) { in.Sort = -1 },
		"large sort":         func(in *ExtensionEditInp) { in.Sort = math.MaxInt32 + 1 },
		"missing status":     func(in *ExtensionEditInp) { in.Status = 0 },
		"unknown status":     func(in *ExtensionEditInp) { in.Status = 3 },
		"empty after filtering": func(in *ExtensionEditInp) {
			in.Content, in.SidebarContent = "<script>unused</script>", `<iframe src="javascript:void(0)"></iframe>`
		},
		"raw bytes":        func(in *ExtensionEditInp) { in.SidebarContent = strings.Repeat("词", 6667) },
		"normalized bytes": func(in *ExtensionEditInp) { in.Content = strings.Repeat("&", 5000) },
	} {
		t.Run(name, func(t *testing.T) {
			in := validExtensionInput()
			change(&in)
			if err := in.Filter(ctx); err == nil {
				t.Fatal("expected validation failure")
			}
		})
	}
}

func TestExtensionHTTPIframeFilter(t *testing.T) {
	for _, sidebar := range []bool{false, true} {
		in := validExtensionInput()
		const content = `<iframe src="http://example.org/widget?q={q}" width="440" height="70"></iframe>`
		in.Content = content
		if sidebar {
			in.Content, in.SidebarContent = "", content
		}
		if err := in.Filter(t.Context()); err != nil {
			t.Fatalf("HTTP iframe save validation (sidebar=%t): %v", sidebar, err)
		}
		if !strings.Contains(in.Content+in.SidebarContent, `src="http://example.org/widget?q={q}"`) {
			t.Fatalf("HTTP iframe lost during save: %+v", in)
		}
		preview := ExtensionPreviewInp{Query: "天气", Rule: &in}
		if err := preview.Filter(t.Context()); err != nil {
			t.Fatalf("HTTP iframe preview validation: %v", err)
		}
	}
}

func TestExtensionListAndMutationFilters(t *testing.T) {
	ctx := t.Context()
	list := ExtensionListInp{Keyword: "  搜索 ", Audience: "mobile", Status: 2, MatchMode: "regex"}
	if err := list.Filter(ctx); err != nil || list.Keyword != "搜索" || list.Page != 1 || list.PerPage != 10 {
		t.Fatalf("list defaults: %+v, %v", list, err)
	}
	for _, invalid := range []ExtensionListInp{{Status: 3}, {MatchMode: "other"}, {Audience: "other"}, {Keyword: strings.Repeat("x", 1001)}} {
		if invalid.Filter(ctx) == nil {
			t.Fatalf("invalid list filter: %+v", invalid)
		}
	}
	list.PerPage = 201
	if list.Filter(ctx) == nil {
		t.Error("oversized page accepted")
	}
	if (&ExtensionViewInp{}).Filter(ctx) == nil || (&ExtensionDeleteInp{}).Filter(ctx) == nil ||
		(&ExtensionDeleteInp{IDs: []int64{1, -1}}).Filter(ctx) == nil || (&ExtensionDeleteInp{IDs: []int64{1, 2}}).Filter(ctx) != nil ||
		(&ExtensionStatusInp{ID: 1, Status: 0}).Filter(ctx) == nil || (&ExtensionStatusInp{ID: 1, Status: 2}).Filter(ctx) != nil {
		t.Error("invalid view, delete or status validation")
	}
}

func TestExtensionPreviewFilter(t *testing.T) {
	ctx := t.Context()
	rule := validExtensionInput()
	rule.ID, rule.Status = 9, 2
	rule.MatchMode, rule.Keywords = "regex", "(?i)go|搜索"
	rule.Content = `<a href="https://example.org/{q}">{$q}</a>`
	in := ExtensionPreviewInp{Query: " Go & 搜索 ", PageSize: 25, Device: "mobile", Rule: &rule}
	if err := in.Filter(ctx); err != nil {
		t.Fatal(err)
	}
	if in.Query != "Go & 搜索" || in.Page != 1 || in.PageSize != 20 || in.Device != "mobile" || rule.Status != 1 || rule.ID != 0 ||
		rule.Content != `<a href="https://example.org/{q}">{$q}</a>` {
		t.Fatalf("unexpected draft: %+v %+v", in, rule)
	}
	rule.Content = "<p> </p>"
	if in.Filter(ctx) == nil {
		t.Error("empty draft accepted")
	}
	for _, in := range []ExtensionPreviewInp{{Query: "词", Device: "all"}, {Query: " "}, {Query: strings.Repeat("a", 201)}, {Query: "词", Page: 101}} {
		if in.Filter(ctx) == nil {
			t.Fatalf("invalid preview accepted: %+v", in)
		}
	}
	search := SearchInp{Query: "go"}
	if err := search.Filter(ctx); err != nil || search.Device != "desktop" {
		t.Fatalf("unexpected default device: %+v, %v", search, err)
	}
}
