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
	paths, digest, err := SourcePlan("demo")
	if err != nil || len(paths) != 3 {
		t.Fatal(paths, err)
	}
	return digest
}
func TestSourceResume(t *testing.T) {
	digest := sourceFixture(t)
	if RemoveSources("demo", "wrong") == nil {
		t.Fatal("accepted wrong digest")
	}
	if err := os.Rename(sourceRecord("demo"), sourcePending("demo")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove("addons/modules/demo.go"); err != nil {
		t.Fatal(err)
	}
	if _, d, err := SourcePlan("demo"); err != nil || d != digest {
		t.Fatal(d, err)
	}
	if err := RemoveSources("demo", digest); err != nil {
		t.Fatal(err)
	}
	for _, path := range append(sourceRoots("demo"), sourcePending("demo")) {
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatal(path, err)
		}
	}
}
func TestSourceLegacy(t *testing.T) {
	digest := sourceFixture(t)
	if err := os.Remove(sourceRecord("demo")); err != nil {
		t.Fatal(err)
	}
	if err := RemoveSources("demo", digest); err != nil {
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
	paths, digest, err := SourcePlan("legacyFixture")
	if err != nil || len(paths) != 6 {
		t.Fatalf("legacy source plan: %v, %v", paths, err)
	}
	if err := RemoveSources("legacyFixture", digest); err != nil {
		t.Fatal(err)
	}
}
func TestSourceGuard(t *testing.T) {
	for path, data := range map[string]string{
		"../web/src/api/addons/shared.ts": "import './demo/config'",
		"addons/" + "demo/main.go":        "changed", "addons/" + "demo/extra": "mine", "other.go": "package main\nimport _ `hotgo/addons/" + "demo/sub`", "../web/src/shared.ts": "import '@/api/addons/" + "demo/config'"} {
		t.Run(path, func(t *testing.T) {
			digest := sourceFixture(t)
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(data), 0644); err != nil {
				t.Fatal(err)
			}
			if RemoveSources("demo", digest) == nil {
				t.Fatal("removed unsafe sources")
			}
			if _, err := os.Stat("addons/modules/demo.go"); err != nil {
				t.Fatal(err)
			}
		})
	}
}
func TestSourceLinks(t *testing.T) {
	digest := sourceFixture(t)
	if err := os.Link("addons/"+"demo/main.go", "other"); err != nil {
		t.Fatal(err)
	}
	if RemoveSources("demo", digest) == nil {
		t.Fatal("accepted hard link")
	}
}

func recordedWebFixture(t *testing.T) string {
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
	paths, digest, err := SourcePlan("demo")
	if err != nil || len(paths) != 6 {
		t.Fatal(paths, err)
	}
	return digest
}

func TestSourceRecordedWeb(t *testing.T) {
	digest := recordedWebFixture(t)
	if err := RemoveSources("demo", digest); err != nil {
		t.Fatal(err)
	}
}

func TestSourceDirectoryLink(t *testing.T) {
	digest := recordedWebFixture(t)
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
	if RemoveSources("demo", digest) == nil {
		t.Fatal("accepted linked ancestor")
	}
	if _, err := os.Stat("saved/demo/config/index.ts"); err != nil {
		t.Fatal(err)
	}
}
func TestSourceLastModule(t *testing.T) {
	digest := sourceFixture(t)
	if err := os.WriteFile("main.go", []byte("package main; import _ `hotgo/addons/modules`"), 0644); err != nil {
		t.Fatal(err)
	}
	if RemoveSources("demo", digest) == nil {
		t.Fatal("removed last module")
	}
	if err := os.WriteFile("addons/modules/doc.go", []byte("package modules"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := RemoveSources("demo", digest); err != nil {
		t.Fatal(err)
	}
}
