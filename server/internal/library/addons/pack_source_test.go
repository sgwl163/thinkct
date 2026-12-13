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
	write("manifest/config/config.yaml", "private")
	data, err := addons.PackSource(name)
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(z.File) != 4 {
		t.Fatal("unexpected archive", err)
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
