package addons_test

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "hotgo/addons/forum"
	_ "hotgo/addons/modules"
	"hotgo/internal/library/addons"
)

func TestForumSource(t *testing.T) {
	t.Chdir("../../..")
	data, err := addons.PackSource("forum")
	if err != nil {
		t.Fatal(err)
	}
	if m, e := addons.ReadSource(bytes.NewReader(data), int64(len(data))); e != nil || m.Name != "forum" {
		t.Fatalf("源码包识别失败: %v", e)
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := fs.ReadFile(z, "source.json")
	if err != nil {
		t.Fatal(err)
	}
	var meta struct {
		Format string
		SHA256 map[string]string
	}
	if json.Unmarshal(raw, &meta) != nil || meta.Format != "hotgo-source/1" || len(meta.SHA256) != len(z.File)-1 {
		t.Fatal("invalid manifest")
	}
	for _, base := range []string{"server/addons/forum", "server/addons/modules/forum.go", "web/src/api/addons/forum", "web/src/views/addons/forum"} {
		err = filepath.WalkDir("../"+base, func(file string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			entry := strings.TrimPrefix(filepath.ToSlash(file), "../")
			got, e := fs.ReadFile(z, entry)
			if e != nil {
				return e
			}
			want, e := os.ReadFile(file)
			if e != nil || !bytes.Equal(got, want) {
				t.Fatal(entry)
			}
			delete(meta.SHA256, entry)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	m, _ := addons.Inventory("forum")
	for _, table := range m.Tables {
		for _, dir := range []string{"dao", "dao/internal", "model/do", "model/entity"} {
			entry := "server/addons/forum/" + dir + "/" + strings.TrimPrefix(table, "hg_") + ".go"
			if _, err := fs.Stat(z, entry); err != nil {
				t.Fatal(entry)
			}
		}
	}
	if len(meta.SHA256) != 0 {
		t.Fatal("unexpected files", meta.SHA256)
	}
	t.Log(len(z.File), "entries")
}

func TestAppAuthSourceExportOnly(t *testing.T) {
	appAuthManifest, ok := addons.Inventory("appAuth")
	if !ok || appAuthManifest.Independent("appAuth") {
		t.Fatal("appAuth must remain registered and non-independent")
	}
	scope := addons.SourceScope("appAuth")
	if scope == "" || !strings.Contains(scope, "不能直接导入安装") {
		t.Fatalf("unexpected appAuth export scope: %q", scope)
	}
	if addons.SourceScope("forum") == "" {
		t.Fatal("independent forum export scope should remain available")
	}

	t.Chdir("../../..")
	data, err := addons.PackSource("appAuth")
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	var archiveManifest addons.Manifest
	var metadata struct {
		Format  string
		Install string
		Scope   string
		SHA256  map[string]string
	}
	for _, file := range z.File {
		if strings.HasPrefix(file.Name, "server/internal/") {
			t.Fatalf("host internal source must not be exported: %s", file.Name)
		}
		if file.Name == "server/addons/appAuth/addon.json" {
			f, err := file.Open()
			if err != nil {
				t.Fatal(err)
			}
			err = json.NewDecoder(f).Decode(&archiveManifest)
			f.Close()
			if err != nil {
				t.Fatal(err)
			}
		}
		if file.Name == "source.json" {
			f, err := file.Open()
			if err != nil {
				t.Fatal(err)
			}
			err = json.NewDecoder(f).Decode(&metadata)
			f.Close()
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	if archiveManifest.Name != "appAuth" || len(archiveManifest.Tables) != 0 || len(archiveManifest.Shared) != 5 || archiveManifest.Blocked == "" {
		t.Fatalf("shared host ownership declaration was not preserved: %+v", archiveManifest)
	}
	if metadata.Format != "hotgo-source-export/1" || !strings.Contains(metadata.Install, "不支持直接导入") || metadata.Scope == "" || len(metadata.SHA256) != len(z.File)-1 {
		t.Fatalf("unexpected export metadata: %+v", metadata)
	}
	for _, required := range []string{
		"server/addons/appAuth/main.go",
		"server/addons/modules/appAuth.go",
		"web/src/api/addons/appAuth/appAuth/index.ts",
		"web/src/views/addons/appAuth/appAuth/index.vue",
	} {
		if _, err := fs.Stat(z, required); err != nil {
			t.Errorf("missing appAuth source %s: %v", required, err)
		}
	}
	if _, err := addons.OpenSource(bytes.NewReader(data), int64(len(data))); err == nil {
		t.Fatal("export-only archive must not be accepted for import")
	}
}

func TestSourceWorkspace(t *testing.T) {
	const name = "sourcefixture"
	const manifest = `{"name":"sourcefixture","version":"v1.0.0","format":1,"namespace":"hg_sourcefixture_"}`
	if _, ok := addons.Inventory(name); !ok {
		addons.RegisterModule(addons.NewBase(name, []byte(manifest), addons.Routes{}))
	}
	t.Chdir(t.TempDir())
	if err := os.Mkdir("server", 0755); err != nil {
		t.Fatal(err)
	}
	t.Chdir("server")
	write := func(file, s string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	const root = "addons/sourcefixture/"
	write(root+"addon.json", manifest)
	write(root+"main.go", "package sourcefixture\n// edited")
	reject := func(n string) {
		t.Helper()
		if _, err := addons.PackSource(n); err == nil {
			t.Fatal("unexpected success", n)
		}
	}
	reject(name)
	reject("../sourcefixture")
	write("addons/modules/sourcefixture.go", `package modules;import _ "hotgo/addons/sourcefixture"`)
	write(root+".env", "private")
	write(root+"node_modules/example/index.js", "dependency file")
	write(root+"dist/bundle.js", "built file")
	write("manifest/config/config.yaml", "private")
	write(root+"new.data", "new plugin file")
	data, err := addons.PackSource(name)
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(z.File) != 8 {
		t.Fatal("unexpected archive", err)
	}
	for _, file := range []string{"new.data", ".env", "node_modules/example/index.js", "dist/bundle.js"} {
		if _, err := fs.Stat(z, "server/"+root+file); err != nil {
			t.Fatalf("plugin file %s was not packed: %v", file, err)
		}
	}
	if err = os.Link(root+"main.go", root+"linked.go"); err == nil {
		reject(name)
		if err = os.Remove(root + "linked.go"); err != nil {
			t.Fatal(err)
		}
	}
	write(root+"large.go", "")
	if err = os.Truncate(root+"large.go", (16<<20)+1); err != nil {
		t.Fatal(err)
	}
	reject(name)
}

// 同一业务在旧工程中使用宿主模型，迁入插件后不能再打入宿主副本。
func TestGeneratedAddonArchive(t *testing.T) {
	const name = "archivefixture"
	const manifest = `{"name":"archivefixture","version":"v1.0.0","format":1,"namespace":"hg_archivefixture_","tables":["hg_archivefixture_item"]}`
	if _, ok := addons.LookupModule(name); !ok {
		addons.RegisterModule(addons.NewBase(name, []byte(manifest), addons.Routes{}))
		addons.RegisterGeneratedMenuPage(name, addons.MenuPage{Name: "item", Title: "条目"})
	}
	t.Chdir(t.TempDir())
	write := func(path, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	const root = "server/addons/archivefixture/"
	write(root+"addon.json", manifest)
	write(root+"main.go", "package archivefixture")
	write(root+"menu_item_gen.go", "package archivefixture")
	write("server/addons/modules/archivefixture.go", `package modules;import _ "hotgo/addons/archivefixture"`)
	write("web/src/api/addons/archivefixture/item/index.ts", "")
	write("web/src/views/addons/archivefixture/item/index.vue", "")
	for _, base := range []string{"server/internal/", root} {
		for _, dir := range []string{"dao", "dao/internal", "model/do", "model/entity"} {
			write(base+dir+"/archivefixture_item.go", base)
		}
		t.Chdir("server")
		data, err := addons.PackSource(name)
		if err != nil {
			t.Fatal(err)
		}
		t.Chdir("..")
		z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			t.Fatal(err)
		}
		count := 0
		for _, f := range z.File {
			if strings.HasSuffix(f.Name, "/archivefixture_item.go") {
				count++
				if !strings.HasPrefix(f.Name, base) {
					t.Fatal(f.Name)
				}
			}
		}
		if count != 4 {
			t.Fatalf("%s: %d model files", base, count)
		}
	}
}
