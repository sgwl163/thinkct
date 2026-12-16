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

func TestDefaultAddonTemplateRelativePath(t *testing.T) {
	t.Chdir("../../..")
	const path = "./resource/generate/default/addon/"
	if isDefaultAddonTemplate("customresource/generate/default/addon") {
		t.Fatal("matched a partial directory name")
	}
	sk := Skeleton{Name: "relativeFixture", Version: "1.0.0"}
	files, err := renderSources(sk, path, false, false)
	if err != nil {
		t.Fatal(err)
	}
	var manifest Manifest
	if err := json.Unmarshal(files[sourceRoots(sk.Name)[0]+"/addon.json"], &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.Settings.CountFields() != 8 {
		t.Fatalf("relative default template generated %d settings, want 8", manifest.Settings.CountFields())
	}
	if manifest.Settings[0].Key != "basic" || manifest.Settings[0].Name != "基本设置" || manifest.Settings[1].Key != "welcome" || manifest.Settings[2].Key != "refresh" {
		t.Fatalf("relative default template lost setting groups: %+v", manifest.Settings)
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
	registration := "addons/modules/" + opt.Skeleton.Name + ".go"
	if _, err := os.Stat(registration); err != nil {
		t.Fatal(err)
	}
	paths, _, err := SourcePlan(opt.Skeleton.Name)
	if err != nil {
		t.Fatal(err)
	}
	root := "addons/" + opt.Skeleton.Name
	if err := os.WriteFile(root+"/custom.data", []byte("custom"), 0644); err != nil {
		t.Fatal(err)
	}
	opt.Skeleton.Version = "1.0.1"
	if err := Build(t.Context(), &opt); err != nil {
		t.Fatal("rebuild must overwrite the same plugin files:", err)
	}
	if data, err := os.ReadFile(root + "/custom.data"); err != nil || string(data) != "custom" {
		t.Fatal("rebuild removed an extra plugin file", err)
	}
	want := []string{
		"../web/src/api/addons/" + opt.Skeleton.Name + "/config/index.ts",
		"../web/src/api/addons/" + opt.Skeleton.Name + "/home/index.ts",
		"../web/src/views/addons/" + opt.Skeleton.Name + "/config/index.vue",
		"../web/src/views/addons/" + opt.Skeleton.Name + "/config/state.ts",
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
		root + "/logic/register.go",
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
	if manifest.Settings.CountFields() != 8 {
		t.Fatalf("expected eight example settings, got %+v", manifest.Settings)
	}
	wantTypes := map[string]string{
		"displayTitle": "text", "welcomeMessage": "textarea", "showWelcome": "switch",
		"showPluginInfo": "switch", "showRefreshButton": "switch", "welcomeType": "select", "refreshButtonText": "text", "footerText": "textarea",
	}
	for _, field := range manifest.Settings.Flatten() {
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
	wantGroups := map[string][]string{"basic": {"displayTitle", "showPluginInfo", "footerText"}, "welcome": {"welcomeMessage", "showWelcome", "welcomeType"}, "refresh": {"showRefreshButton", "refreshButtonText"}}
	for _, group := range manifest.Settings {
		if len(wantGroups[group.Key]) == 0 || group.Name == "" {
			t.Errorf("unexpected group: %+v", group)
			continue
		}
		for _, field := range group.Fields {
			if !slices.Contains(wantGroups[group.Key], field.Key) {
				t.Errorf("field %s in unexpected group %s", field.Key, group.Key)
			}
		}
		delete(wantGroups, group.Key)
	}
	if len(wantGroups) != 0 {
		t.Fatalf("missing grouped settings: %v", wantGroups)
	}
	configPage, err := readSource("../web/src/views/addons/minimalFixture/config/index.vue")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(configPage), "保存全部配置") || !strings.Contains(string(configPage), "activeFields") {
		t.Fatal("generated config page lacks grouped full-form behavior")
	}
	if _, err := readSource("../web/src/views/addons/minimalFixture/config/state.ts"); err != nil {
		t.Fatalf("generated config page lacks shared draft state: %v", err)
	}
	if err := (addonsettings.Settings{{Key: "basic", Name: "基本", Fields: addonsettings.Fields{{Key: "apiToken", Label: "接口令牌", Type: "text", Default: ""}}}}).Validate(); err == nil {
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
		deps := exec.CommandContext(t.Context(), "go", "list", "-deps", "-mod=readonly", "-overlay="+overlay, registration)
		deps.Dir = server
		deps.Env = append(os.Environ(), "GOPROXY=off", "GOWORK=off")
		out, err := deps.CombinedOutput()
		if err != nil || !slices.Contains(strings.Fields(string(out)), "hotgo/"+root+"/logic/sys") {
			t.Fatalf("generated addon does not load logic/sys: %v\n%s", err, out)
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
