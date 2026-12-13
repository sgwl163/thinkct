package addons

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"hotgo/internal/consts"
	"hotgo/internal/model"
)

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
		root + "/README.MD",
		root + "/addon.json",
		root + "/logic/logic.go",
		root + "/main.go",
		root + "/router/genrouter/init.go",
		registration,
	}
	if !slices.Equal(paths, want) {
		t.Fatalf("unexpected addon layout: %v", paths)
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
