package views

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"hotgo/internal/consts"
	"hotgo/internal/model"
	"hotgo/internal/model/input/sysin"
)

func TestGenerateAddonMenu(t *testing.T) {
	root := t.TempDir()
	in := &CurdPreviewInput{
		In:       new(sysin.GenCodesPreviewInp),
		template: &model.GenerateAppCrudTemplate{IsAddon: true, RouterPath: filepath.Join(root, "router", "genrouter")},
		options:  &CurdOptions{RoutePrefix: "tenantOrder", Step: &CurdStep{}},
		content:  &sysin.GenCodesPreviewModel{Views: map[string]*sysin.GenFile{}},
	}
	in.In.AddonName, in.In.TableComment = "shop", "订单\"\n管理"
	if err := in.generateAddonMenu(); err != nil || len(in.content.Views) != 0 {
		t.Fatalf("未勾选时不应生成菜单: %v", err)
	}
	in.options.Step = &CurdStep{HasMenu: true, HasEdit: true, HasMaxSort: true, HasStatus: true, IsTreeTable: true}
	if err := in.generateAddonMenu(); err != nil {
		t.Fatal(err)
	}
	const name = "menu_tenantOrder_gen.go"
	f := in.content.Views[name]
	if f == nil || len(in.content.Views) != 1 || f.Path != filepath.Join(root, name) || f.Meth != consts.GenCodesBuildMethCreate || !strings.Contains(f.Content, `RegisterGeneratedMenuPage("shop",`) || !strings.Contains(f.Content, `[]string{"list", "view", "edit", "maxSort", "status", "treeOption"}`) {
		t.Fatalf("声明与接口不匹配: %+v", f)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), name, f.Content, 0); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f.Path, []byte(f.Content), 0600); err != nil {
		t.Fatal(err)
	}
	if err := in.generateAddonMenu(); err != nil || in.content.Views[name].Meth != consts.GenCodesBuildMethSkip {
		t.Fatalf("重复生成应跳过已有文件: %v", err)
	}
	in.options.RoutePrefix = "stock"
	if err := in.generateAddonMenu(); err != nil || len(in.content.Views) != 2 {
		t.Fatalf("多业务声明冲突: %v", err)
	}
}
