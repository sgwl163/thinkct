package addons

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"hotgo/internal/consts"
	"hotgo/internal/model"
	"hotgo/utility/addonsettings"
)

func TestAddonTemplateDestination(t *testing.T) {
	roots := sourceRoots("demo")
	for _, tc := range []struct {
		rel, want string
	}{
		{"main.go", roots[0] + "/main.go"},
		{"web/api/home/index.ts", roots[2] + "/home/index.ts"},
		{"web/views/home/index.vue", roots[3] + "/home/index.vue"},
	} {
		got, err := addonTemplateDestination(roots, tc.rel)
		if err != nil || got != tc.want {
			t.Fatalf("%s: got %q, %v; want %q", tc.rel, got, err, tc.want)
		}
	}
	for _, rel := range []string{"web/api", "web/views/", "web/unknown/page.vue", "../escape.go", "/absolute.go", `web\\api\\home.ts`} {
		if _, err := addonTemplateDestination(roots, rel); err == nil {
			t.Fatalf("accepted invalid template path %q", rel)
		}
	}
}

func TestBuildDefaultAddon(t *testing.T) {
	server, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	sourceWorkspace(t)
	opt := BuildOption{
		Skeleton: Skeleton{Name: "minimalFixture", Version: "1.0.0"},
		Config:   &model.BuildAddonConfig{SrcPath: filepath.Join(server, "resource/generate/default/addon")},
	}
	if err := Build(t.Context(), &opt); err != nil {
		t.Fatal(err)
	}
	paths, _, err := SourcePlan(opt.Skeleton.Name)
	if err != nil {
		t.Fatal(err)
	}
	root := "addons/" + opt.Skeleton.Name
	registration := "addons/modules/" + opt.Skeleton.Name + ".go"
	want := []string{
		"../web/src/api/addons/" + opt.Skeleton.Name + "/config/index.ts",
		"../web/src/api/addons/" + opt.Skeleton.Name + "/home/index.ts",
		"../web/src/views/addons/" + opt.Skeleton.Name + "/config/index.vue",
		"../web/src/views/addons/" + opt.Skeleton.Name + "/home/index.vue",
		root + "/README.MD",
		root + "/addon.json",
		root + "/api/admin/config/config.go",
		root + "/api/admin/home/home.go",
		root + "/api/admin/index/index.go",
		root + "/api/api/index/index.go",
		root + "/api/home/index/index.go",
		root + "/api/websocket/index/index.go",
		root + "/consts/consts.go",
		root + "/controller/admin/index.go",
		root + "/controller/admin/sys/config.go",
		root + "/controller/admin/sys/home.go",
		root + "/controller/admin/sys/index.go",
		root + "/controller/api/index.go",
		root + "/controller/home/index.go",
		root + "/controller/websocket/index.go",
		root + "/crons/crons.go",
		root + "/global/global.go",
		root + "/global/init.go",
		root + "/logic/logic.go",
		root + "/logic/sys/config.go",
		root + "/logic/sys/index.go",
		root + "/main.go",
		root + "/menu.go",
		root + "/model/config.go",
		root + "/model/input/sysin/config.go",
		root + "/model/input/sysin/index.go",
		root + "/queues/queues.go",
		root + "/router/admin.go",
		root + "/router/api.go",
		root + "/router/genrouter/home.go",
		root + "/router/genrouter/init.go",
		root + "/router/home.go",
		root + "/router/websocket.go",
		root + "/service/sys.go",
		registration,
	}
	if !slices.Equal(paths, want) {
		t.Fatalf("unexpected addon layout: %v", paths)
	}
	if _, err := readSource(root + "/web/api/home/index.ts"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("web template leaked into backend root: %v", err)
	}
	manifestData, err := readSource(root + "/addon.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest Manifest
	if err := json.Unmarshal(manifestData, &manifest); err != nil || manifest.Validate(opt.Skeleton.Name) != nil {
		t.Fatalf("invalid generated manifest: %v", err)
	}
	if len(manifest.Settings) != 8 {
		t.Fatalf("expected eight example settings, got %+v", manifest.Settings)
	}
	wantTypes := map[string]string{
		"displayTitle": "text", "welcomeMessage": "textarea", "showWelcome": "switch",
		"showPluginInfo": "switch", "showRefreshButton": "switch", "welcomeType": "select", "refreshButtonText": "text", "footerText": "textarea",
	}
	for _, field := range manifest.Settings {
		if wantTypes[field.Key] != field.Type {
			t.Fatalf("unexpected setting declaration: %+v", field)
		}
		delete(wantTypes, field.Key)
	}
	if len(wantTypes) != 0 {
		t.Fatalf("missing setting types: %v", wantTypes)
	}
	values := manifest.Settings.Values(nil)
	if values["displayTitle"] != "插件首页" || values["showWelcome"] != true || values["showPluginInfo"] != true || values["welcomeType"] != "info" {
		t.Fatalf("unexpected setting defaults: %#v", values)
	}
	if err := (addonsettings.Fields{{Key: "apiToken", Label: "接口令牌", Type: "text", Default: ""}}).Validate(); err == nil {
		t.Fatal("accepted a sensitive setting")
	}
	logic, err := readSource(root + "/logic/logic.go")
	if err != nil || !strings.Contains(string(logic), "Code generated") || !strings.Contains(string(logic), "DO NOT EDIT.") {
		t.Fatalf("logic.go must remain generator-managed: %s, %v", logic, err)
	}
	if !testing.Short() {
		// Compile only this registration and its dependencies. Never run module init or the app.
		replace := map[string]string{}
		for _, path := range paths {
			abs, err := filepath.Abs(path)
			if err != nil {
				t.Fatal(err)
			}
			replace[filepath.Join(server, path)] = abs
		}
		data, err := json.Marshal(map[string]any{"Replace": replace})
		if err != nil {
			t.Fatal(err)
		}
		overlay := filepath.Join(t.TempDir(), "overlay.json")
		if err := os.WriteFile(overlay, data, 0600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.CommandContext(t.Context(), "go", "build", "-mod=readonly", "-overlay="+overlay, registration)
		cmd.Dir = server
		cmd.Env = append(os.Environ(), "GOPROXY=off", "GOWORK=off")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("build generated addon: %v\n%s", err, out)
		}
	}
	customTemplates := filepath.Join(t.TempDir(), "custom")
	if err := os.MkdirAll(customTemplates, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(customTemplates, "main.go.template"), []byte("package @{.name}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	customManifest, err := renderSources(Skeleton{Name: "customFixture", Version: "1.0.0"}, customTemplates, false, false)
	if err != nil {
		t.Fatal(err)
	}
	var customMeta Manifest
	if err := json.Unmarshal(customManifest[sourceRoots("customFixture")[0]+"/addon.json"], &customMeta); err != nil || len(customMeta.Settings) != 0 {
		t.Fatalf("custom templates unexpectedly received default settings: %+v, %v", customMeta.Settings, err)
	}
	opt.Skeleton.Name = "assetFixture"
	opt.Extend = []string{consts.AddonsExtendResourcePublic, consts.AddonsExtendResourceTemplate}
	if err := Build(t.Context(), &opt); err != nil {
		t.Fatal(err)
	}
	paths, _, err = SourcePlan(opt.Skeleton.Name)
	if err != nil || len(paths) != len(want)+2 || !slices.Contains(paths, "resource/addons/"+opt.Skeleton.Name+"/public/default") || !slices.Contains(paths, "resource/addons/"+opt.Skeleton.Name+"/template/home/index.html") {
		t.Fatal(paths, err)
	}
}
