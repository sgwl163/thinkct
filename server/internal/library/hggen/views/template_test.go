package views

import (
	"context"
	"github.com/gogf/gf/v2/encoding/gjson"
	"hotgo/internal/library/hggen/internal/cmd/gendao"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/sysin"
	"os"
	"path/filepath"
	"testing"
)

func TestGenerationTemplateIndexes(t *testing.T) {
	c := new(model.GenerateConfig)
	for _, group := range []string{"default", "user", "im", "appAuth", "openai", "web", "search", "forum", "addon"} {
		plugin := group == "im" || group == "appAuth" || group == "openai" || group == "forum" || group == "addon"
		c.Application.Crud.Templates = append(c.Application.Crud.Templates, &model.GenerateAppCrudTemplate{Group: group, IsAddon: plugin, LogicPath: "./internal/logic/" + group})
	}
	for i, name := range map[int]string{2: "im", 3: "appAuth", 4: "openai", 7: "forum", 8: "sample"} {
		r := entity.SysGenCodes{Id: 7, GenTemplate: i, AddonName: name}
		tpl, id, err := ResolveCrudTemplate(c, &r)
		if err != nil {
			t.Fatal(err)
		}
		root := "./addons/" + name
		logic := root + "/logic/sys"
		if name == "im" || name == "openai" {
			logic = root + "/logic"
		}
		if tpl.LogicPath != logic || tpl.SqlPath != "./storage/data/generate/addons/"+name || tpl.RouterPath != root+"/router/genrouter" || id.Key != "addon" {
			t.Fatal(tpl, id)
		}
		r.GenTemplate = 8
		generic, _, err := ResolveCrudTemplate(c, &r)
		if err != nil || *tpl != *generic {
			t.Fatal(name, err)
		}
		r.Options = gjson.New(`{"other":1}`)
		if err = r.Options.Set("generationTemplate", id); err != nil {
			t.Fatal(err)
		}
		r.GenTemplate = 99
		stable, _, err := ResolveCrudTemplate(new(model.GenerateConfig), &r)
		if err != nil || *tpl != *stable || r.Options.Get("other").Int() != 1 {
			t.Fatal(name, err)
		}
	}
	for _, i := range []int{0, 1, 5, 6} {
		r := entity.SysGenCodes{Id: 1, GenTemplate: i}
		tpl, _, err := ResolveCrudTemplate(c, &r)
		if err != nil || *tpl != *c.Application.Crud.Templates[i] {
			t.Fatal(i, err)
		}
	}
	for _, r := range []entity.SysGenCodes{{GenTemplate: -1}, {GenTemplate: 15}, {GenTemplate: 2}, {GenTemplate: 2, AddonName: "forum"}, {GenTemplate: 8, AddonName: "../im"}, {GenTemplate: 0, AddonName: "im"}, {GenTemplate: 8, AddonName: "im", Options: gjson.New(`{"generationTemplate":{"key":"addon","addon":"im","version":2}}`)}} {
		if _, _, err := ResolveCrudTemplate(c, &r); err == nil {
			t.Fatalf("accepted %+v", r)
		}
	}
	c.Application.Crud.Templates[2], c.Application.Crud.Templates[4] = c.Application.Crud.Templates[4], c.Application.Crud.Templates[2]
	if _, _, err := ResolveCrudTemplate(c, &entity.SysGenCodes{Id: 3, GenTemplate: 2, AddonName: "openai"}); err == nil {
		t.Fatal("accepted reordered legacy index")
	}
}

func TestAddonDAOStage(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	if err := os.WriteFile("go.mod", []byte("module hotgo"), 0644); err != nil {
		t.Fatal(err)
	}
	in := CurdPreviewInput{In: &sysin.GenCodesPreviewInp{SysGenCodes: entity.SysGenCodes{DbName: "warehouse", AddonName: "inventoryPlus", TableName: "hg_stock_item", DaoName: "StockItem"}}, DaoConfig: gendao.CGenDaoInput{Group: "warehouse", Path: "internal", RemovePrefix: "hg_", Tables: "other", Clear: true, GenTable: true}, options: &CurdOptions{Join: []*CurdOptionsJoin{{LinkTable: "hg_store", DaoName: "Store"}, {LinkTable: "hg_store", DaoName: "Store"}}}, content: &sysin.GenCodesPreviewModel{Views: map[string]*sysin.GenFile{}}}
	var stage string
	err := in.generateAddonDAO(context.Background(), func(_ context.Context, cfg gendao.CGenDaoInput) error {
		stage = cfg.Path
		if cfg.Tables != "hg_stock_item,hg_store" || cfg.ImportPrefix != "hotgo/addons/inventoryPlus" || cfg.Clear || cfg.GenTable {
			t.Fatal("unexpected addon DAO scope")
		}
		for _, dir := range []string{cfg.DaoPath, cfg.DaoPath + "/internal", cfg.DoPath, cfg.EntityPath} {
			if err := os.MkdirAll(filepath.Join(stage, dir), 0755); err != nil {
				return err
			}
			for _, file := range []string{"stock_item.go", "store.go"} {
				if err := os.WriteFile(filepath.Join(stage, dir, file), []byte("fixture"), 0644); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stage); !os.IsNotExist(err) {
		t.Fatal("staging directory retained")
	}
	if len(in.content.Views) != 8 || in.DaoConfig.Path != "internal" {
		t.Fatal("incorrect preview scope")
	}
	for rel, file := range in.content.Views {
		if file.Path != filepath.Join(root, "addons", "inventoryPlus", rel) || file.Content != "fixture" {
			t.Fatal(file.Path)
		}
	}
	in.In.TableName = "hg_stock_item,hg_private"
	if err := in.generateAddonDAO(context.Background(), nil); err == nil {
		t.Fatal("accepted multiple main tables")
	}
}
