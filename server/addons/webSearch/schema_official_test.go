package webSearch

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"hotgo/addons/webSearch/controller/admin/official"
	"hotgo/addons/webSearch/service"
	"hotgo/internal/library/addons"
)

func TestOfficialLifecycleAndPermissions(t *testing.T) {
	logicRegistered := service.SysOfficial() != nil
	var m struct {
		Tables  []string
		Version string
	}
	ddl := splitDDL(officialDDL)
	if json.Unmarshal(metadata, &m) != nil || m.Version != "v1.0.12" || !logicRegistered || !slices.Contains(m.Tables, "hg_websearch_official") || len(ddl) != 1 || !strings.HasPrefix(ddl[0], "CREATE TABLE IF NOT EXISTS hg_websearch_official (") {
		t.Fatal("unexpected official schema")
	}
	for _, field := range []string{"submitted_version", "owner_version", "expires_at", "reviewer_id", "revoker_id", "idx_expiry", "idx_owner_status"} {
		if !strings.Contains(ddl[0], field) {
			t.Fatal(field)
		}
	}
	menu, ok := addons.GetMenu("webSearch")
	if !ok {
		t.Fatal("missing plugin menu")
	}
	paths := map[string]bool{}
	for _, p := range menu.Spec("webSearch").Pages {
		if p.Page.Permissions != "/webSearch/official/list" {
			continue
		}
		if p.Page.Component != "/addons/webSearch/official/index" || p.Page.Path != "official" {
			t.Fatal(p.Page.Component)
		}
		paths[p.Page.Permissions] = true
		for _, button := range p.Buttons {
			paths[button.Permissions] = true
		}
	}
	typ := reflect.TypeOf(official.Official)
	if typ.NumMethod() != 7 || len(paths) != 7 {
		t.Fatal(paths)
	}
	for i := 0; i < typ.NumMethod(); i++ {
		tag := typ.Method(i).Type.In(2).Elem().Field(0).Tag
		path := tag.Get("path")
		want := "post"
		if path == "/official/list" || path == "/official/view" {
			want = "get"
		}
		if !paths["/webSearch"+path] || tag.Get("method") != want {
			t.Fatal(path)
		}
		delete(paths, "/webSearch"+path)
	}
}
