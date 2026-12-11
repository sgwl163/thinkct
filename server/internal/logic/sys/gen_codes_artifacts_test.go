package sys

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"hotgo/internal/consts"
	"hotgo/internal/model/input/sysin"
)

func forgetBuildArtifacts(id int64) error { return finishBuildCleanup(id, func() error { return nil }) }

func artifactTestRoot(t *testing.T) {
	t.Helper()
	server := filepath.Join(t.TempDir(), "server")
	if err := os.Mkdir(server, 0755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(server)
}
func TestBuildArtifactCleanup(t *testing.T) {
	artifactTestRoot(t)
	const id = 41
	m, err := loadBuildArtifacts(id)
	if err != nil {
		t.Fatal(err)
	}
	if m.present {
		t.Fatal("unexpected manifest")
	}
	if err = m.save(); err != nil {
		t.Fatal(err)
	}
	empty, err := inspectBuildArtifacts(id)
	if err != nil || !empty.Manifest {
		t.Fatal(empty, err)
	}
	publish := func(key, path, content string, meth int) {
		t.Helper()
		if _, err := m.publish(key, &sysin.GenFile{Path: path, Content: content, Meth: meth}, "example"); err != nil {
			t.Fatal(err)
		}
	}
	logic := "addons/example/logic/orders.go"
	api := "api/admin/orders.go"
	skip := "api/admin/existing.go"
	cover := "api/admin/covered.go"
	publish("logic.go", logic, "generated", consts.GenCodesBuildMethCreate)
	publish("api.go", api, "v1", consts.GenCodesBuildMethCreate)
	publish("api.go", api, "v2", consts.GenCodesBuildMethCover)
	for _, p := range []string{skip, cover} {
		if err = os.WriteFile(p, []byte("original"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	publish("logic.go", skip, "ignore", consts.GenCodesBuildMethSkip)
	publish("api.go", cover, "replacement", consts.GenCodesBuildMethCover)
	publish("logic.go", logic, "new preview", consts.GenCodesBuildMethSkip)
	persisted, err := loadBuildArtifacts(id)
	if err != nil {
		t.Fatal(err)
	}
	for path, artifact := range persisted.Files {
		if artifact.AttemptAt.IsZero() || !artifact.AttemptAt.Equal(m.attempt) {
			t.Fatalf("%s has unexpected attempt timestamp %s", path, artifact.AttemptAt)
		}
	}

	if err = os.WriteFile(api, []byte("edited"), 0644); err != nil {
		t.Fatal(err)
	}
	r, err := inspectBuildArtifacts(id)
	if err != nil || r.Owned != 1 || len(r.ModifiedFiles) != 1 || r.Protected != 2 || !slices.Equal(r.LogicScopes, []string{"example"}) {
		t.Fatal(r, err)
	}
	if cleanBuildArtifacts(id, nil) == nil {
		t.Fatal("modified file allowed cleanup")
	}
	if _, err = os.Stat(logic); err != nil {
		t.Fatal("partial cleanup", err)
	}
	if err = os.Remove(api); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err = cleanBuildArtifacts(id, nil); err != nil {
			t.Fatal(err)
		}
	}
	r, err = inspectBuildArtifacts(id)
	if err != nil || !r.Manifest || r.Missing != 2 || len(r.LogicScopes) != 1 {
		t.Fatal(r, err)
	}
	for p, want := range map[string]string{skip: "original", cover: "replacement"} {
		got, err := os.ReadFile(p)
		if err != nil || string(got) != want {
			t.Fatal(p, string(got), err)
		}
	}
	if err = forgetBuildArtifacts(id); err != nil {
		t.Fatal(err)
	}
	r, err = inspectBuildArtifacts(id)
	if err != nil || r.Manifest {
		t.Fatal(r, err)
	}
}
func TestBuildArtifactOwnedOutputDirectoryCleanup(t *testing.T) {
	artifactTestRoot(t)
	if err := os.MkdirAll("api/existing", 0755); err != nil {
		t.Fatal(err)
	}
	const id = 61
	m, err := loadBuildArtifacts(id)
	if err != nil {
		t.Fatal(err)
	}
	if err = m.save(); err != nil {
		t.Fatal(err)
	}
	path := "api/existing/nested/sample/api.go"
	if _, err = m.publish("api.go", &sysin.GenFile{Path: path, Content: "generated", Meth: consts.GenCodesBuildMethCreate}, ""); err != nil {
		t.Fatal(err)
	}
	persisted, err := loadBuildArtifacts(id)
	if err != nil {
		t.Fatal(err)
	}
	if len(persisted.Dirs) != 2 {
		t.Fatalf("expected two owned dirs, got %#v", persisted.Dirs)
	}
	if err = cleanBuildArtifacts(id, nil); err != nil {
		t.Fatal(err)
	}
	if err = forgetBuildArtifacts(id); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat("api/existing"); err != nil {
		t.Fatal("pre-existing directory removed", err)
	}
	for _, dir := range []string{"api/existing/nested/sample", "api/existing/nested"} {
		if _, err = os.Lstat(dir); !os.IsNotExist(err) {
			t.Fatalf("owned directory remains %s: %v", dir, err)
		}
	}
}

func TestBuildArtifactDirectoryCleanupPreservesNonemptyAndLegacy(t *testing.T) {
	artifactTestRoot(t)
	m, err := loadBuildArtifacts(62)
	if err != nil {
		t.Fatal(err)
	}
	if err = m.save(); err != nil {
		t.Fatal(err)
	}
	path := "api/generated/sample.go"
	if _, err = m.publish("api.go", &sysin.GenFile{Path: path, Content: "generated", Meth: consts.GenCodesBuildMethCreate}, ""); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile("api/generated/user.txt", []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}
	if err = cleanBuildArtifacts(62, nil); err != nil {
		t.Fatal(err)
	}
	if err = forgetBuildArtifacts(62); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat("api/generated/user.txt"); err != nil {
		t.Fatal("nonempty generated dir content removed", err)
	}
	if _, err = os.Stat("api/generated"); err != nil {
		t.Fatal("nonempty generated dir removed", err)
	}

	if err = os.MkdirAll("storage/data/gen_codes_artifacts", 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.Mkdir("api/legacy", 0755); err != nil {
		t.Fatal(err)
	}
	legacy := `{"version":1,"id":63,"files":{"api/legacy/generated.go":{}}}`
	if err = os.WriteFile("storage/data/gen_codes_artifacts/63.json", []byte(legacy), 0600); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadBuildArtifacts(63)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Dirs != nil {
		t.Fatalf("legacy manifest unexpectedly owns directories: %#v", loaded.Dirs)
	}
	if err = cleanBuildArtifacts(63, nil); err != nil {
		t.Fatal(err)
	}
	if err = forgetBuildArtifacts(63); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat("api/legacy"); err != nil {
		t.Fatal(err)
	}
}

func TestBuildArtifactDirectorySwapIsPreserved(t *testing.T) {
	artifactTestRoot(t)
	m, err := loadBuildArtifacts(64)
	if err != nil {
		t.Fatal(err)
	}
	if err = m.save(); err != nil {
		t.Fatal(err)
	}
	path := "api/generated/nested/sample.go"
	if _, err = m.publish("api.go", &sysin.GenFile{Path: path, Content: "generated", Meth: consts.GenCodesBuildMethCreate}, ""); err != nil {
		t.Fatal(err)
	}
	dir := "api/generated/nested"
	if err = os.Rename(dir, "api/original"); err != nil {
		t.Fatal(err)
	}
	if err = os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err = cleanBuildArtifacts(64, nil); err == nil {
		t.Fatal("accepted replacement directory")
	}
	if _, err = os.Stat(dir); err != nil {
		t.Fatal("replacement directory removed", err)
	}
}

func TestBuildArtifactReplacementBlocksFileCleanup(t *testing.T) {
	for _, content := range []string{"generated", "user modified"} {
		t.Run(content, func(t *testing.T) {
			artifactTestRoot(t)
			m, err := loadBuildArtifacts(66)
			if err != nil {
				t.Fatal(err)
			}
			path := "api/generated/sample.go"
			if _, err = m.publish("api.go", &sysin.GenFile{Path: path, Content: "generated", Meth: consts.GenCodesBuildMethCreate}, ""); err != nil {
				t.Fatal(err)
			}
			if err = os.Rename("api/generated", "api/original"); err != nil {
				t.Fatal(err)
			}
			if err = os.Mkdir("api/generated", 0755); err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(path, []byte(content), 0644); err != nil {
				t.Fatal(err)
			}
			var confirmed []sysin.GenCodesModifiedFile
			if content != "generated" {
				confirmed = []sysin.GenCodesModifiedFile{{Path: path, SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(content)))}}
			}
			if err = cleanBuildArtifacts(66, confirmed); err == nil {
				t.Fatal("cleanup accepted replaced ancestor")
			}
			if data, readErr := os.ReadFile(path); readErr != nil || string(data) != content {
				t.Fatalf("replacement file changed: %q %v", data, readErr)
			}
			if data, readErr := os.ReadFile("api/original/sample.go"); readErr != nil || string(data) != "generated" {
				t.Fatalf("original file changed: %q %v", data, readErr)
			}
		})
	}
}

func TestBuildServiceDirectoryPreflightProtectsReplacement(t *testing.T) {
	artifactTestRoot(t)
	if err := os.MkdirAll("internal/logic/sys", 0755); err != nil {
		t.Fatal(err)
	}
	m, err := loadBuildArtifacts(67)
	if err != nil {
		t.Fatal(err)
	}
	path := "internal/logic/sys/generated/service.go"
	if err = m.publishGeneratedFile(path, []byte("generated")); err != nil {
		t.Fatal(err)
	}
	if err = os.Rename("internal/logic/sys/generated", "internal/logic/sys/original"); err != nil {
		t.Fatal(err)
	}
	if err = os.Mkdir("internal/logic/sys/generated", 0755); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, []byte("generated"), 0644); err != nil {
		t.Fatal(err)
	}
	if err = m.checkDirectoryIdentities("internal/logic", true); err == nil {
		t.Fatal("service refresh accepted replaced descendant")
	}
	if err = m.publishGeneratedFile(path, []byte("replacement")); err == nil {
		t.Fatal("service publication accepted replaced ancestor")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "generated" {
		t.Fatalf("replacement content changed: %q %v", data, err)
	}
}

func TestBuildCleanupStatusRetry(t *testing.T) {
	artifactTestRoot(t)
	m, err := loadBuildArtifacts(68)
	if err != nil {
		t.Fatal(err)
	}
	const path = "addons/example/logic/orders.go"
	if _, err = m.publish("logic.go", &sysin.GenFile{Path: path, Content: "generated", Meth: consts.GenCodesBuildMethCreate}, "example"); err != nil {
		t.Fatal(err)
	}
	if err = cleanBuildArtifacts(68, nil); err != nil {
		t.Fatal(err)
	}
	failure := errors.New("status write failed")
	if err = finishBuildCleanup(68, func() error {
		if _, err := os.Stat(filepath.Dir(path)); !os.IsNotExist(err) {
			t.Fatal("status set before directory cleanup", err)
		}
		return failure
	}); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	r, err := inspectBuildArtifacts(68)
	if err != nil || !r.Manifest || len(r.LogicScopes) != 0 {
		t.Fatal(r, err)
	}
	if err = forgetBuildArtifacts(68); err != nil {
		t.Fatal(err)
	}
}

func TestBuildArtifactDirectorySaveFailureRollsBack(t *testing.T) {
	artifactTestRoot(t)
	if err := os.Mkdir("api", 0755); err != nil {
		t.Fatal(err)
	}
	m := &buildArtifactManifest{Version: 1, ID: 0, Files: map[string]buildArtifact{}}
	if err := m.ensureOutputDir("api/new/nested"); err == nil {
		t.Fatal("expected manifest save failure")
	}
	if _, err := os.Lstat("api/new"); !os.IsNotExist(err) {
		t.Fatalf("created directory was not rolled back: %v", err)
	}
}

func TestBuildArtifactDirectoryCleanupRetry(t *testing.T) {
	artifactTestRoot(t)
	m, err := loadBuildArtifacts(65)
	if err != nil {
		t.Fatal(err)
	}
	const dir = "api/retry/service"
	if err = m.publishGeneratedFile(dir+"/sample.go", []byte("generated")); err != nil {
		t.Fatal(err)
	}
	if err = os.Remove(dir + "/sample.go"); err != nil {
		t.Fatal(err)
	}
	if err = os.Rename(dir, "api/original"); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(dir, []byte("manual"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = forgetBuildArtifacts(65); err == nil {
		t.Fatal("accepted replacement file")
	}
	if data, err := os.ReadFile(dir); err != nil || string(data) != "manual" {
		t.Fatal(string(data), err)
	}
	if err = os.Remove(dir); err != nil {
		t.Fatal(err)
	}
	if err = os.Rename("api/original", dir); err != nil {
		t.Fatal(err)
	}
	if err = forgetBuildArtifacts(65); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat("api/retry"); !os.IsNotExist(err) {
		t.Fatal("retry left owned directory", err)
	}
}

func TestBuildArtifactConfirmedCleanup(t *testing.T) {
	artifactTestRoot(t)
	const id = 51
	m, err := loadBuildArtifacts(id)
	if err != nil {
		t.Fatal(err)
	}
	write := func(path, content string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	const first = "api/a.go"
	const second = "../web/src/views/z.vue"
	const protected = "api/manual.go"
	for _, path := range []string{first, second, "api/unchanged.go"} {
		if _, err = m.publish(path, &sysin.GenFile{Path: path, Content: "original", Meth: consts.GenCodesBuildMethCreate}, ""); err != nil {
			t.Fatal(err)
		}
	}
	write(protected, "manual")
	if _, err = m.publish("manual", &sysin.GenFile{Path: protected, Meth: consts.GenCodesBuildMethSkip}, ""); err != nil {
		t.Fatal(err)
	}
	write(first, "edited")
	write(second, "edited again")
	inspection, err := inspectBuildArtifacts(id)
	if err != nil {
		t.Fatal(err)
	}
	a := sysin.GenCodesModifiedFile{Path: first, SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte("edited")))}
	b := sysin.GenCodesModifiedFile{Path: second, SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte("edited again")))}
	if !slices.Equal(inspection.ModifiedFiles, []sysin.GenCodesModifiedFile{b, a}) {
		t.Fatal(inspection.ModifiedFiles)
	}
	for name, files := range map[string][]sysin.GenCodesModifiedFile{
		"missing": {a}, "duplicate": {a, a}, "extra": {a, b, b}, "protected": {a, {Path: protected, SHA256: b.SHA256}}, "stale": {a, {Path: b.Path, SHA256: a.SHA256}}, "alias": {a, {Path: "api/../" + b.Path, SHA256: b.SHA256}},
	} {
		t.Run(name, func(t *testing.T) {
			if err := cleanBuildArtifacts(id, files); err == nil {
				t.Fatal("accepted invalid confirmation")
			}
			for path := range m.Files {
				if _, err := os.Stat(path); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
	confirmed, err := inspection.confirmations([]sysin.GenCodesModifiedFile{a, b})
	if err != nil {
		t.Fatal(err)
	}
	for _, content := range []string{"new edit", "original"} {
		write(first, content)
		if err := m.remove(first, confirmed); err == nil {
			t.Fatal("removed changed file")
		}
		if got, err := os.ReadFile(first); err != nil || string(got) != content {
			t.Fatal(string(got), err)
		}
	}
	write(first, "edited")
	if err = cleanBuildArtifacts(id, []sysin.GenCodesModifiedFile{a, b}); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(protected); err != nil || string(got) != "manual" {
		t.Fatal(string(got), err)
	}
	for _, path := range []string{first, second, "api/unchanged.go"} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatal(path, err)
		}
	}
	if err = cleanBuildArtifacts(id, []sysin.GenCodesModifiedFile{a, b}); err == nil {
		t.Fatal("accepted obsolete confirmations")
	}
}

func TestBuildArtifactPathAndOwnership(t *testing.T) {
	artifactTestRoot(t)
	for _, p := range []string{"../foreign.go", "go.mod", "storage/data/gen_codes_artifacts/21.json", "../web/.env"} {
		if _, err := artifactKey(p); err == nil {
			t.Fatal(p)
		}
	}
	m, err := loadBuildArtifacts(1)
	if err != nil {
		t.Fatal(err)
	}
	f := &sysin.GenFile{Path: "../web/src/views/sample/index.vue", Content: "created", Meth: consts.GenCodesBuildMethCreate}
	if _, err = m.publish("web.index.vue", f, ""); err != nil {
		t.Fatal(err)
	}
	other, err := loadBuildArtifacts(2)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = other.publish("web.index.vue", f, ""); err == nil {
		t.Fatal("stale create replaced existing file")
	}
	f.Meth = consts.GenCodesBuildMethCover
	if _, err = other.publish("web.index.vue", f, ""); err == nil {
		t.Fatal("overwrote another owner's file")
	}
	f.Meth = consts.GenCodesBuildMethSkip
	if _, err = other.publish("web.index.vue", f, ""); err != nil {
		t.Fatal(err)
	}
	if err = cleanBuildArtifacts(2, nil); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(f.Path); err != nil {
		t.Fatal(err)
	}
}
func TestBuildArtifactServiceFailureAndMenuRetry(t *testing.T) {
	logger := g.Log()
	level := logger.GetLevel()
	logger.SetLevel(0)
	t.Cleanup(func() { logger.SetLevel(level) })
	artifactTestRoot(t)
	f := &sysin.GenFile{Path: "internal/logic/sys/example.go", Content: "example", Meth: consts.GenCodesBuildMethCreate}
	menu := &sysin.GenFile{Path: "storage/data/generate/example_menu.sql", Content: " SQL ", Meth: consts.GenCodesBuildMethCreate}
	preview := &sysin.GenCodesPreviewModel{Views: map[string]*sysin.GenFile{"logic.go": f, "source.sql": menu}}
	failure := errors.New("service stage failed")
	manifest, err := loadBuildArtifacts(3)
	if err != nil {
		t.Fatal(err)
	}
	err = new(sSysGenCodes).publishBuildPreview(context.Background(), manifest, preview, "", func(context.Context) error {
		if _, e := os.Stat(f.Path); !os.IsNotExist(e) {
			t.Fatal(e)
		}
		return nil
	}, func(context.Context) error {
		if _, e := os.Stat(f.Path); e != nil {
			t.Fatal(e)
		}
		return failure
	})
	if !errors.Is(err, failure) {
		t.Fatal(err)
	}
	if _, e := os.Stat(menu.Path); !os.IsNotExist(e) {
		t.Fatal(e)
	}
	r, err := inspectBuildArtifacts(3)
	if err != nil || r.Owned != 1 || !slices.Equal(r.LogicScopes, []string{""}) {
		t.Fatal(r, err)
	}
	m, err := loadBuildArtifacts(3)
	if err != nil {
		t.Fatal(err)
	}
	if sql, e := m.publish("source.sql", menu, ""); e != nil || sql != "SQL" {
		t.Fatal(sql, e)
	}
	m, err = loadBuildArtifacts(3)
	if err != nil {
		t.Fatal(err)
	}
	menu.Meth = consts.GenCodesBuildMethSkip
	menu.Content = "new preview"
	if sql, e := m.publish("source.sql", menu, ""); e != nil || sql != "SQL" {
		t.Fatal(sql, e)
	}
	if err = os.WriteFile(menu.Path, []byte("changed externally"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err = m.publish("source.sql", menu, ""); err == nil {
		t.Fatal("modified SQL was eligible for import")
	}
}
func TestBuildArtifactSymlinkBoundary(t *testing.T) {
	artifactTestRoot(t)
	if err := os.Mkdir("api", 0755); err != nil {
		t.Fatal(err)
	}
	target := t.TempDir()
	if runtime.GOOS == "windows" {
		if output, err := exec.Command("cmd", "/c", "mklink", "/J", filepath.FromSlash("api/linked"), target).CombinedOutput(); err != nil {
			t.Fatal(err, string(output))
		}
	} else if err := os.Symlink(target, "api/linked"); err != nil {
		t.Fatal(err)
	}
	if _, err := artifactKey("api/linked/example.go"); err == nil {
		t.Fatal("followed symlink")
	}
}
