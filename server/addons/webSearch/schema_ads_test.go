package webSearch

import (
	"encoding/json"
	"github.com/gogf/gf/v2/frame/g"
	api "hotgo/addons/webSearch/api/admin/ads"
	"hotgo/addons/webSearch/controller/admin/ads"
	"hotgo/internal/library/addons"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestAdsUpgrade(t *testing.T) {
	var m struct {
		Version string
		Tables  []string
	}
	if json.Unmarshal(metadata, &m) != nil || m.Version != "v1.0.12" || len(m.Tables) != 17 {
		t.Fatal(m)
	}
	if ddl := splitDDL(qpWeightDDL); len(ddl) != 1 || !strings.Contains(ddl[0], "ADD COLUMN qp_weight DECIMAL(5,2) NOT NULL DEFAULT 1.00") {
		t.Fatalf("QP weight upgrade missing: %v", ddl)
	}
	ddl := splitDDL(adsDDL)
	if len(ddl) != 6 {
		t.Fatal(len(ddl))
	}
	for _, s := range ddl {
		if !strings.HasPrefix(s, "CREATE TABLE IF NOT EXISTS ") || !slices.Contains(m.Tables, strings.Fields(s)[5]) {
			t.Fatal(s)
		}
	}
	for _, key := range []string{"UNIQUE KEY uk_request", "UNIQUE KEY uk_delivery", "UNIQUE KEY uk_version", "UNIQUE KEY uk_dedupe"} {
		if !strings.Contains(adsDDL, key) {
			t.Fatal(key)
		}
	}
}
func TestAdsMenuRoutes(t *testing.T) {
	menu, ok := addons.GetMenu("webSearch")
	if !ok {
		t.Fatal("missing menu")
	}
	paths := map[string]bool{}
	for _, p := range menu.Spec("webSearch").Pages {
		if strings.HasPrefix(p.Page.Permissions, "/webSearch/ads/") {
			paths[p.Page.Permissions] = true
			for _, b := range p.Buttons {
				paths[b.Permissions] = true
			}
		}
	}
	typ := reflect.TypeOf(ads.Ads)
	if typ.Kind() != reflect.Pointer {
		typ = reflect.PointerTo(typ)
	}
	if len(paths) != 31 || typ.NumMethod() != 31 {
		t.Fatal(len(paths), typ.NumMethod())
	}
	for i := 0; i < typ.NumMethod(); i++ {
		fn := typ.Method(i)
		tag := fn.Type.In(2).Elem().Field(0).Tag
		key := "/webSearch" + tag.Get("path")
		if !paths[key] || fn.Type.Out(0).Elem().Kind() != reflect.Struct {
			t.Fatal(key)
		}
		delete(paths, key)
	}
	b, e := json.Marshal(api.Response{Map: g.Map{"page": 1}})
	if e != nil || string(b) != `{"page":1}` {
		t.Fatal(string(b), e)
	}
}
