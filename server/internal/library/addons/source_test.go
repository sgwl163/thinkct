package addons

import (
	"errors"
	"hotgo/internal/model"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func sourceWorkspace(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	if err := os.Mkdir("server", 0755); err != nil {
		t.Fatal(err)
	}
	t.Chdir("server")
	if err := os.MkdirAll("addons/modules", 0755); err != nil {
		t.Fatal(err)
	}
	old := cacheResourcePath
	cacheResourcePath = "resource"
	t.Cleanup(func() { cacheResourcePath = old })
}

func sourceFixture(t *testing.T) string {
	t.Helper()
	sourceWorkspace(t)
	const templates = "resource/generate/default/addon"
	if err := createSource(templates+"/main.go.template", []byte("package @{.name}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Build(t.Context(), &BuildOption{Skeleton: Skeleton{Name: "demo", Version: "1"}, Config: &model.BuildAddonConfig{SrcPath: templates}}); err != nil {
		t.Fatal(err)
	}
	paths, _, err := SourcePlan("demo")
	if err != nil || len(paths) != 3 {
		t.Fatal(paths, err)
	}
	plan, err := RemovalSourcePlan("demo")
	if err != nil {
		t.Fatal(err)
	}
	return plan.Digest
}
func TestRebuiltSource(t *testing.T) {
	sourceFixture(t)
	data, err := os.ReadFile("addons/demo/addon.json")
	if err != nil {
		t.Fatal(err)
	}
	compiled := NewBase("demo", data, Routes{}).Manifest()
	compiled.RootPath = GetModulePath("demo")
	plan, err := RemovalSourcePlan("demo")
	if err != nil {
		t.Fatal(err)
	}
	if err := RemoveSources("demo", plan.Digest); err != nil {
		t.Fatal(err)
	}
	if sk, ready := RebuiltSource("demo"); sk != nil || ready {
		t.Fatal("deleted sources reported as rebuilt")
	}
	if err := Build(t.Context(), &BuildOption{Skeleton: Skeleton{Name: "demo", Version: "1"}, Config: &model.BuildAddonConfig{SrcPath: "resource/generate/default/addon"}}); err != nil {
		t.Fatal(err)
	}
	reg, err := os.Stat("addons/modules/demo.go")
	if err != nil {
		t.Fatal(err)
	}
	if sk, ready := rebuiltSource("demo", compiled, reg.ModTime()); sk == nil || ready {
		t.Fatal("expected pending build")
	}
	built := reg.ModTime().Add(1)
	if sk, ready := rebuiltSource("demo", compiled, built); sk == nil || !ready {
		t.Fatal("same-version rebuild not installable")
	}
	compiled.Label = "old label"
	if _, ready := rebuiltSource("demo", compiled, built); ready {
		t.Fatal("stale manifest accepted")
	}
}

func TestSourceResume(t *testing.T) {
	sourceFixture(t)
	if err := os.WriteFile("addons/demo/extra.txt", []byte("new"), 0644); err != nil {
		t.Fatal(err)
	}
	plan, err := RemovalSourcePlan("demo")
	if err != nil {
		t.Fatal(err)
	}
	if err := StageSourceDeletion("demo", "wrong"); err == nil {
		t.Fatal("accepted wrong digest")
	}
	if err := StageSourceDeletion("demo", plan.Digest); err != nil {
		t.Fatal("remove all plugin files:", err)
	}
	if err := FinishSourceDeletion("demo", plan.Digest); err != nil {
		t.Fatal(err)
	}
	for _, path := range append(sourceRoots("demo"), sourcePending("demo")) {
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatal(path, err)
		}
	}
}
func TestSourceLegacy(t *testing.T) {
	sourceFixture(t)
	if err := os.Remove(sourceRecord("demo")); err != nil {
		t.Fatal(err)
	}
	plan, err := RemovalSourcePlan("demo")
	if err != nil {
		t.Fatal(err)
	}
	if err := StageSourceDeletion("demo", plan.Digest); err != nil {
		t.Fatal(err)
	}
	if err := FinishSourceDeletion("demo", plan.Digest); err != nil {
		t.Fatal(err)
	}
}

func TestSourceLegacyDefaultV1(t *testing.T) {
	server, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	sourceWorkspace(t)
	legacyTemplates := filepath.Join(server, "resource/generate/legacy/addon-v1")
	err = filepath.WalkDir(legacyTemplates, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return walkErr
		}
		rel, err := filepath.Rel(legacyTemplates, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return createSource(filepath.Join("resource/generate/legacy/addon-v1", rel), data, 0644)
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := Build(t.Context(), &BuildOption{
		Skeleton: Skeleton{Name: "legacyFixture", Version: "1.0.0"},
		Config:   &model.BuildAddonConfig{SrcPath: filepath.Join(server, "resource/generate/legacy/addon-v1")},
	}); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(sourceRecord("legacyFixture")); err != nil {
		t.Fatal(err)
	}
	paths, _, err := SourcePlan("legacyFixture")
	if err != nil || len(paths) != 6 {
		t.Fatalf("legacy source plan: %v, %v", paths, err)
	}
	plan, err := RemovalSourcePlan("legacyFixture")
	if err != nil {
		t.Fatal(err)
	}
	if err := RemoveSources("legacyFixture", plan.Digest); err != nil {
		t.Fatal(err)
	}
}
func TestSourceRemovalDeletesChangedAndUnowned(t *testing.T) {
	sourceFixture(t)
	modifiedPath := "addons/demo/main.go"
	unownedPath := "addons/demo/custom.txt"
	if err := os.WriteFile(modifiedPath, []byte("customized"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(unownedPath, []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}
	plan, err := RemovalSourcePlan("demo")
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Items) < 2 {
		t.Fatalf("plugin files missing from preview: %#v", plan.Items)
	}
	for _, path := range []string{modifiedPath, unownedPath} {
		found := false
		for _, item := range plan.Items {
			if item.Path == path {
				found = true
			}
		}
		if !found {
			t.Fatalf("plugin file missing from removal preview: %s", path)
		}
	}
	if err := StageSourceDeletion("demo", plan.Digest); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{modifiedPath, unownedPath} {
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("plugin file still exists %s: %v", path, err)
		}
	}
	if err := FinishSourceDeletion("demo", plan.Digest); err != nil {
		t.Fatal(err)
	}
}
func TestSourceLinks(t *testing.T) {
	sourceFixture(t)
	if err := os.Link("addons/"+"demo/main.go", "other"); err != nil {
		t.Fatal(err)
	}
	plan, err := RemovalSourcePlan("demo")
	if err != nil {
		t.Fatal(err)
	}
	if err := RemoveSources("demo", plan.Digest); err != nil {
		t.Fatal("plugin removal failed:", err)
	}
	if _, err := os.Stat("other"); err != nil {
		t.Fatal("outside hard link should remain:", err)
	}
}

func recordedWebFixture(t *testing.T) {
	t.Helper()
	sourceFixture(t)
	hashes, _, err := inspectSources("demo")
	if err != nil {
		t.Fatal(err)
	}
	roots := sourceRoots("demo")
	for _, path := range []string{roots[2] + "/config/index.ts", roots[3] + "/config/system.vue", roots[3] + "/config/BasicSetting.vue"} {
		data := []byte("legacy")
		if err := createSource(path, data, 0644); err != nil {
			t.Fatal(err)
		}
		hashes[path] = sourceHash(data)
	}
	if err := os.WriteFile(sourceRecord("demo"), hashes.bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	paths, _, err := SourcePlan("demo")
	if err != nil || len(paths) != 6 {
		t.Fatal(paths, err)
	}
}

func TestSourceRecordedWeb(t *testing.T) {
	recordedWebFixture(t)
	plan, err := RemovalSourcePlan("demo")
	if err != nil {
		t.Fatal(err)
	}
	if err := RemoveSources("demo", plan.Digest); err != nil {
		t.Fatal(err)
	}
}

func TestSourceDirectoryLink(t *testing.T) {
	recordedWebFixture(t)
	path := "../web/src/api/addons"
	if err := os.Rename(path, "saved"); err != nil {
		t.Fatal(err)
	}
	target, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target+"/saved", path); err != nil {
		if runtime.GOOS != "windows" {
			t.Skip(err)
		}
		if out, e := exec.Command("cmd.exe", "/d", "/c", "mklink", "/J", filepath.FromSlash(path), "saved").CombinedOutput(); e != nil {
			t.Fatalf("junction: %v %s", e, out)
		}
	}
	if _, err := RemovalSourcePlan("demo"); err == nil {
		t.Fatal("accepted linked source directory")
	}
	if _, err := os.Stat("saved/demo/config/index.ts"); err != nil {
		t.Fatal(err)
	}
}
func TestSourceLastModule(t *testing.T) {
	sourceFixture(t)
	if err := os.WriteFile("main.go", []byte("package main; import _ `hotgo/addons/modules`"), 0644); err != nil {
		t.Fatal(err)
	}
	plan, err := RemovalSourcePlan("demo")
	if err != nil {
		t.Fatal(err)
	}
	if err := RemoveSources("demo", plan.Digest); err != nil {
		t.Fatal("plugin removal failed:", err)
	}
}
