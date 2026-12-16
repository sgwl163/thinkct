package addons

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestImportSource(t *testing.T) {
	sourceWorkspace(t)
	for _, p := range []string{"go.mod", "../web/package.json"} {
		if err := createSource(p, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll("addons/modules", 0755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"server/addons/demo/addon.json":              `{"name":"demo","version":"v1","format":1,"namespace":"hg_demo_"}`,
		"server/addons/demo/main.go":                 "package demo",
		"server/addons/modules/demo.go":              "ignored",
		"web/src/api/addons/demo/item/index.ts":      "api",
		"web/src/views/addons/demo/item/index.vue":   "page",
		"server/resource/addons/demo/public/default": "demo",
		"server/addons/demo/.env":                    "hidden file",
		"server/addons/demo/dist/bundle.js":          "built file",
	}
	upload := func(badHash bool) error {
		var buf bytes.Buffer
		z := zip.NewWriter(&buf)
		h := sourceHashes{}
		for p, s := range files {
			w, err := z.Create(p)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = w.Write([]byte(s)); err != nil {
				t.Fatal(err)
			}
			h[p] = sourceHash([]byte(s))
		}
		if badHash {
			h["server/addons/demo/main.go"] = "wrong"
		}
		w, err := z.Create("source.json")
		if err != nil {
			t.Fatal(err)
		}
		if err = json.NewEncoder(w).Encode(map[string]any{"name": "demo", "version": "v1", "format": "hotgo-source/1", "sha256": h}); err != nil {
			t.Fatal(err)
		}
		if err = z.Close(); err != nil {
			t.Fatal(err)
		}
		a, err := OpenSource(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
		if err != nil {
			t.Fatal(err)
		}
		return a.Import()
	}
	if upload(true) == nil {
		t.Fatal("invalid checksum")
	}
	files["server/internal/unrelated.go"] = "host"
	if upload(false) == nil {
		t.Fatal("host file")
	}
	delete(files, "server/internal/unrelated.go")
	if err := upload(false); err != nil {
		t.Fatal(err)
	}
	if rows := PendingSources(); len(rows) != 1 || rows[0].Name != "demo" {
		t.Fatal(rows)
	}
	for p, want := range files {
		if p == "server/addons/modules/demo.go" {
			want = strings.ReplaceAll(importModules, "@{.name}", "demo")
		}
		if data, err := os.ReadFile("../" + p); err != nil || string(data) != want {
			t.Fatal(p, err)
		}
	}
	if _, err := os.Stat(sourceRecord("demo")); err != nil {
		t.Fatal(err)
	}
	files["server/addons/demo/main.go"] = "replacement"
	files["server/addons/demo/new.data"] = "new file"
	if err := upload(false); err != nil {
		t.Fatal("same plugin source should be replaceable:", err)
	}
	if data, err := os.ReadFile("addons/demo/main.go"); err != nil || string(data) != "replacement" {
		t.Fatal("replacement was not published", err)
	}
	if data, err := os.ReadFile("addons/demo/new.data"); err != nil || string(data) != "new file" {
		t.Fatal("new file was not imported", err)
	}
}
