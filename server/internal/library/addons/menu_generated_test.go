package addons

import "testing"

func TestGeneratedMenuPages(t *testing.T) {
	const name = "menuFixture"
	t.Cleanup(func() {
		delete(menuDeclarations, name)
		delete(generatedMenuPages, name)
	})
	page := MenuPage{Name: "order", Title: "订单", Operations: []string{"list", "edit"}}
	RegisterGeneratedMenuPage(name, page)
	RegisterGeneratedMenuPage(name, page)
	page.Operations[1] = "changed"
	d, ok := GetMenu(name)
	if !ok || len(d.Pages) != 1 || d.RootTitle != name {
		t.Fatalf("生成页面重复或缺失: %+v", d)
	}
	plan := d.Spec(name)
	if plan.Pages[0].Page.Component != "/addons/menuFixture/order/index" || len(plan.Pages[0].Buttons) != 1 || plan.Pages[0].Buttons[0].Permissions != "/menuFixture/order/edit" {
		t.Fatalf("未按插件关联页面权限: %+v", plan)
	}
	RegisterMenu(name, MenuDeclaration{RootTitle: "自定义", ModuleDirectories: true, Pages: []MenuPage{{Name: "order", Title: "自定义订单", Operations: []string{"audit"}}}})
	RegisterGeneratedMenuPage(name, MenuPage{Name: "stock", Operations: []string{"list"}})
	for range 2 {
		d, _ = GetMenu(name)
		if d.RootTitle != "自定义" || !d.ModuleDirectories || len(d.Pages) != 2 || d.Pages[0].Title != "自定义订单" || d.Pages[0].Operations[0] != "audit" || d.Pages[1].Name != "stock" || d.Pages[1].Operations[0] != "list" {
			t.Fatalf("合并菜单失败: %+v", d)
		}
		d.Pages[0].Operations[0], d.Pages[1].Operations[0] = "changed", "changed"
	}
}
