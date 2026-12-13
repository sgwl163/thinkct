package gendao

import (
	"context"
	"github.com/gogf/gf/v2/container/gset"
	"github.com/gogf/gf/v2/database/gdb"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsolatedGoImportPathAndTemplateErrors(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/isolated\n\ngo 1.25\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		dir  string
		want string
	}{
		{name: "root", dir: root, want: "example.com/isolated"},
		{name: "nested", dir: filepath.Join(root, "internal", "dao"), want: "example.com/isolated/internal/dao"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := GoImportPath(test.dir)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("GoImportPath() = %q, want %q", got, test.want)
			}
		})
	}

	hotgoRoot := filepath.Join(root, "hotgo")
	if err := os.Mkdir(hotgoRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hotgoRoot, "go.mod"), []byte("module hotgo\n\ngo 1.25\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := GoImportPath(filepath.Join(hotgoRoot, "internal", "dao"))
	if err != nil {
		t.Fatal(err)
	}
	if got != "hotgo/internal/dao" {
		t.Fatalf("GoImportPath() = %q, want %q", got, "hotgo/internal/dao")
	}

	missingRoot := t.TempDir()
	if _, err := GoImportPath(missingRoot); err == nil {
		t.Fatal("GoImportPath() succeeded without go.mod")
	}

	invalidRoot := filepath.Join(root, "invalid")
	if err := os.Mkdir(invalidRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(invalidRoot, "go.mod"), []byte("module !invalid\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := GoImportPath(invalidRoot); err == nil {
		t.Fatal("GoImportPath() accepted an invalid module path")
	}

	templatePath := filepath.Join(root, "template.gohtml")
	if err := os.WriteFile(templatePath, []byte("custom"), 0o644); err != nil {
		t.Fatal(err)
	}
	gotTemplate, err := loadTemplate(templatePath, "default")
	if err != nil {
		t.Fatal(err)
	}
	if gotTemplate != "custom" {
		t.Fatalf("loadTemplate() = %q, want custom", gotTemplate)
	}
	if _, err := loadTemplate(filepath.Join(root, "missing.gohtml"), "default"); err == nil {
		t.Fatal("loadTemplate() succeeded for a missing explicit template")
	}
	emptyTemplate := filepath.Join(root, "empty.gohtml")
	if err := os.WriteFile(emptyTemplate, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadTemplate(emptyTemplate, "default"); err == nil {
		t.Fatal("loadTemplate() succeeded for an empty explicit template")
	}
}

func TestAddonDAOOfflineTemplates(t *testing.T) {
	ctx := context.Background()
	cfg := CGenDaoInput{Path: t.TempDir(), Group: "warehouse", ImportPrefix: "hotgo/addons/inventoryPlus", DaoPath: "dao", DoPath: "model/do", EntityPath: "model/entity", JsonCase: "CamelLower", TypeMapping: map[DBFieldTypeName]CustomAttributeType{"int": {Type: "int"}}, genItems: newCGenDaoInternalGenItems()}
	cfg.genItems.Scale()
	in := CGenDaoInternalInput{CGenDaoInput: cfg, TableNames: []string{"hg_stock_item"}, NewTableNames: []string{"stock_item"}, ShardingTableSet: gset.NewStrSet(), tableFields: map[string]map[string]*gdb.TableField{"hg_stock_item": {"id": {Name: "id", Type: "int"}}}}
	for _, render := range []func(context.Context, CGenDaoInternalInput) error{generateDao, generateDo, generateEntity} {
		if err := render(ctx, in); err != nil {
			t.Fatal(err)
		}
	}
	for dir, want := range map[string]string{"dao": "hotgo/addons/inventoryPlus/dao/internal", "dao/internal": "hg_stock_item", "model/do": "table:hg_stock_item", "model/entity": "type StockItem struct"} {
		data, err := os.ReadFile(filepath.Join(cfg.Path, dir, "stock_item.go"))
		if err != nil || !strings.Contains(string(data), want) {
			t.Fatalf("%s: %v %s", dir, err, data)
		}
	}
}
