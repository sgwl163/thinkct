package sys

import (
	"testing"

	"hotgo/internal/library/addons"
	"hotgo/internal/model/entity"
)

func TestResolveAddonMenuTitle(t *testing.T) {
	declaration := addons.MenuDeclaration{Pages: []addons.MenuPage{{Name: "config", Title: "插件配置", Operations: []string{"list", "update"}}}}
	item := declaration.Spec("webSearch").Pages[0]
	for _, menu := range []*entity.AdminMenu{item.Page, item.Buttons[0]} {
		menu.Pid = 20
		original := *menu
		other := &entity.AdminMenu{Id: 3, Pid: 10, Name: "other", Title: menu.Title, Path: menu.Path}
		if err := resolveAddonMenuTitle("webSearch", menu, []*entity.AdminMenu{other}); err != nil {
			t.Fatal(err)
		}
		if menu.Title != "webSearch-"+original.Title || other.Title != original.Title || menu.Name != original.Name || menu.Permissions != original.Permissions || menu.Path != original.Path {
			t.Fatalf("unexpected rename: %+v", menu)
		}
	}
	page := declaration.Spec("webSearch").Pages[0].Page
	page.Pid = 20
	for _, existing := range [][]*entity.AdminMenu{
		{{Pid: 10, Name: page.Name}},
		{{Pid: 20, Path: page.Path}},
		{{Pid: 20, Title: page.Title}},
		{{Pid: 10, Title: "webSearch-插件配置"}, {Pid: 11, Title: page.Title}},
	} {
		if err := resolveAddonMenuTitle("webSearch", page, existing); err == nil {
			t.Fatalf("accepted conflicting menu: %+v", existing[0])
		}
	}
}

func TestFindDeclaredMenuPageHonorsGenerationOwnership(t *testing.T) {
	declaration := addons.MenuDeclaration{Pages: []addons.MenuPage{{Name: "goods", Operations: []string{"list", "edit"}}}}
	spec := declaration.Pages[0]
	menus := []*entity.AdminMenu{
		{Id: 1, Type: 2, Name: "goodsIndex", Component: "/addons/shop/goods/index", Permissions: "/shop/goods/list"},
	}

	if page, err := findDeclaredMenuPage("shop", declaration, spec, menus, map[int64]string{1: "other"}, nil); err != nil || page != nil {
		t.Fatalf("other addon's generated page should not be claimed: page=%v err=%v", page, err)
	}
	if page, err := findDeclaredMenuPage("shop", declaration, spec, menus, nil, map[int64]struct{}{1: {}}); err != nil || page != nil {
		t.Fatalf("ordinary generated page should not be claimed: page=%v err=%v", page, err)
	}
	if page, err := findDeclaredMenuPage("shop", declaration, spec, menus, map[int64]string{1: "shop"}, nil); err != nil || page != menus[0] {
		t.Fatalf("same addon's generated page should be claimed: page=%v err=%v", page, err)
	}
	if page, err := findDeclaredMenuPage("shop", declaration, spec, menus, nil, nil); err != nil || page != menus[0] {
		t.Fatalf("unowned canonical addon component should remain compatible: page=%v err=%v", page, err)
	}
}

func TestFindDeclaredMenuPageAcceptsMatchingAddonGeneratorForLegacyAlias(t *testing.T) {
	declaration := addons.MenuDeclaration{Pages: []addons.MenuPage{{Name: "topic", RequireParent: true, LegacyComponents: []string{"/forum/topic/index"}, Operations: []string{"list"}}}}
	spec := declaration.Pages[0]
	menu := &entity.AdminMenu{Id: 5, Pid: 10, Type: 2, Name: "topicIndex", Component: "/forum/topic/index"}
	if page, err := findDeclaredMenuPage("forum", declaration, spec, []*entity.AdminMenu{menu}, map[int64]string{5: "forum"}, nil); err != nil || page != menu {
		t.Fatalf("matching plugin generator should establish legacy ownership, page=%v err=%v", page, err)
	}
}

func TestFindDeclaredMenuPageDoesNotClaimGenericLegacyWithoutEvidence(t *testing.T) {
	declaration := addons.MenuDeclaration{Pages: []addons.MenuPage{{Name: "goods", RequireParent: true, LegacyComponents: []string{"/goods/index"}, Operations: []string{"list"}}}}
	spec := declaration.Pages[0]
	menu := &entity.AdminMenu{Id: 1, Pid: 10, Type: 2, Name: "goodsIndex", Component: "/goods/index", Permissions: "/goods/list"}
	if page, err := findDeclaredMenuPage("shop", declaration, spec, []*entity.AdminMenu{menu}, nil, nil); err == nil || page != nil {
		t.Fatalf("ambiguous generic legacy page should be rejected, page=%v err=%v", page, err)
	}
}

func TestUniqueAddonGenerationIDRequiresUniquePluginCRUDConfig(t *testing.T) {
	records := []*entity.SysGenCodes{
		{Id: 11, AddonName: "forum", VarName: "Topic", GenType: 10},
		{Id: 12, AddonName: "forum", VarName: "Other", GenType: 10},
	}
	if id, err := uniqueAddonGenerationID("forum", "topic", records); err != nil || id != 11 {
		t.Fatalf("unique match = %d, %v; want 11, nil", id, err)
	}
	records = append(records, &entity.SysGenCodes{Id: 13, AddonName: "forum", VarName: "topic", GenType: 10})
	if id, err := uniqueAddonGenerationID("forum", "topic", records); err == nil || id != 0 {
		t.Fatalf("ambiguous match = %d, %v; want error", id, err)
	}
}

func TestHasPathSegmentRequiresExactSegment(t *testing.T) {
	if !hasPathSegment("/admin/shop/menu", "shop") {
		t.Fatal("expected exact path segment to match")
	}
	if hasPathSegment("/admin/shopper/menu", "shop") {
		t.Fatal("substring path segment must not match")
	}
}
