package webSearch

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	api "hotgo/addons/webSearch/api/admin/extension"
	"hotgo/addons/webSearch/consts"
	"hotgo/addons/webSearch/controller/admin/extension"
	"hotgo/addons/webSearch/service"
	"hotgo/internal/library/addons"
	"hotgo/internal/library/dict"
)

func TestExtensionSchemaAndRoutes(t *testing.T) {
	var manifest struct {
		Version string
		Tables  []string
	}
	if err := json.Unmarshal(metadata, &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.Version != "v1.0.12" || len(manifest.Tables) != 17 || !slices.Contains(manifest.Tables, "hg_websearch_extension") {
		t.Fatalf("manifest contract: version=%s tables=%d", manifest.Version, len(manifest.Tables))
	}
	ddl := splitDDL(extensionDDL)
	if len(ddl) != 1 || !strings.HasPrefix(ddl[0], "CREATE TABLE IF NOT EXISTS hg_websearch_extension (") {
		t.Fatalf("extension DDL missing: %v", ddl)
	}
	for _, column := range []string{"id BIGINT", "name VARCHAR(100)", "audience VARCHAR(10)", "match_mode VARCHAR(10)", "keywords VARCHAR(1000)", "position TINYINT", "content TEXT", "sidebar_content TEXT", "sort INT", "status TINYINT", "created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP", "updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP", "idx_status_sort"} {
		if !strings.Contains(ddl[0], column) {
			t.Errorf("extension table missing %q", column)
		}
	}
	if service.SysExtension() == nil {
		t.Fatal("extension service not registered")
	}
	if got := dict.GetEnumsOptions("WebSearchExtensionAudience"); !reflect.DeepEqual(got, consts.ExtensionAudienceOptions) {
		t.Fatalf("audience enum: %+v", got)
	}
	if got := dict.GetEnumsOptions("WebSearchExtensionMatchMode"); !reflect.DeepEqual(got, consts.ExtensionMatchModeOptions) {
		t.Fatalf("match enum: %+v", got)
	}
	menu, ok := addons.GetMenu("webSearch")
	if !ok {
		t.Fatal("missing plugin menu")
	}
	pages := menu.Spec("webSearch").Pages
	found := false
	for _, page := range pages {
		if page.Page.Permissions != "/webSearch/extension/list" {
			continue
		}
		found = true
		if page.Page.Title != "扩展管理" || page.Page.Path != "extension" || page.Page.Component != "/addons/webSearch/extension/index" {
			t.Fatalf("menu page mismatch: %+v", page.Page)
		}
		paths := map[string]bool{page.Page.Permissions: true}
		for _, button := range page.Buttons {
			paths[button.Permissions] = true
		}
		typ := reflect.TypeOf(extension.Extension)
		if typ.NumMethod() != 6 || len(paths) != 6 {
			t.Fatalf("extension menu paths %v, methods %d", paths, typ.NumMethod())
		}
		for i := 0; i < typ.NumMethod(); i++ {
			method := typ.Method(i)
			request := method.Type.In(2).Elem()
			tag := request.Field(0).Tag
			path, verb := tag.Get("path"), tag.Get("method")
			permission := "/webSearch" + path
			if !paths[permission] || (path == "/extension/list" || path == "/extension/view") != (verb == "get") {
				t.Fatalf("route does not match menu: %s %s", verb, permission)
			}
			delete(paths, permission)
		}
		if len(paths) != 0 {
			t.Fatalf("unmatched permissions: %v", paths)
		}
	}
	if !found {
		t.Fatal("extension menu page missing")
	}
	if _, ok = reflect.TypeOf(api.ListRes{}).FieldByName("PageRes"); !ok {
		t.Fatal("list response must include standard pagination")
	}
}
