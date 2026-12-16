package admin

import (
	"testing"

	"hotgo/internal/library/addons"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/adminin"
)

func TestAddonMenuDisabled(t *testing.T) {
	if _, ok := addons.GetMenu("forum"); !ok {
		t.Skip("forum addon is not registered in this package")
	}
	disabled := map[string]struct{}{"shop": {}, "forum": {}}
	generatedAddon := map[int64]string{7: "shop"}
	ordinary := map[int64]struct{}{6: {}}
	cases := []struct {
		name string
		menu *entity.AdminMenu
		want bool
	}{
		{"root", &entity.AdminMenu{Id: 1, Name: "addons_shop"}, true},
		{"canonical component", &entity.AdminMenu{Id: 2, Component: "/addons/shop/goods/index"}, true},
		{"legacy declared component", &entity.AdminMenu{Id: 3, Component: "/forum/topic/index"}, true},
		{"permission alone is not ownership", &entity.AdminMenu{Id: 4, Permissions: "/shop/goods/list"}, false},
		{"similar addon name", &entity.AdminMenu{Id: 5, Component: "/addons/shopper/goods/index"}, false},
		{"ordinary generator overrides prefix", &entity.AdminMenu{Id: 6, Permissions: "/shop/goods/list"}, false},
		{"owned by disabled addon generator", &entity.AdminMenu{Id: 7}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := addonMenuDisabled(tc.menu, disabled, generatedAddon, ordinary); got != tc.want {
				t.Fatalf("addonMenuDisabled() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestAddonDisabledMenuIDsUsesAncestorAndCyclesTerminate(t *testing.T) {
	menus := []*entity.AdminMenu{
		{Id: 1, Name: "addons_shop"},
		{Id: 2, Pid: 1, Name: "shop_goods"},
		{Id: 3, Pid: 2, Name: "shop_goodsIndex"},
		{Id: 4, Pid: 3, Name: "edit", Permissions: "/shop/goods/edit"},
		{Id: 5, Pid: 6, Name: "cycle-a"},
		{Id: 6, Pid: 5, Name: "cycle-b"},
		{Id: 7, Pid: 1, Name: "ordinaryRootChild", GenCodesId: 100},
	}
	filtered := addonDisabledMenuIDs(menus, map[string]struct{}{"shop": {}}, nil, map[int64]struct{}{7: {}})
	for _, id := range []int64{1, 2, 3, 4} {
		if _, ok := filtered[id]; !ok {
			t.Errorf("menu %d should be filtered through its addon ancestor", id)
		}
	}
	if _, ok := filtered[5]; ok {
		t.Fatal("unrelated cyclic tree should not be filtered")
	}
	if _, ok := filtered[7]; !ok {
		t.Fatal("ordinary generated menu under disabled addon root must be hidden to avoid orphaned navigation")
	}
}

func TestDeclaredLegacyComponentMatchesAddon(t *testing.T) {
	if _, ok := addons.GetMenu("forum"); !ok {
		t.Skip("forum addon is not registered in this package")
	}
	if !hasLegacyAddonComponent("/views/forum/topic/index", "forum") {
		t.Fatal("declared historical plugin page should be recognized")
	}
	if hasLegacyAddonComponent("/shop/goods/index", "forum") {
		t.Fatal("undeclared generic component must not be treated as plugin-owned")
	}
}

func TestUnknownGenerationConfigurationDoesNotGuessOwnership(t *testing.T) {
	menu := &entity.AdminMenu{Id: 9, GenCodesId: 300, Permissions: "/shop/goods/list"}
	if addonMenuDisabled(menu, map[string]struct{}{"shop": {}}, nil, nil) {
		t.Fatal("missing generator configuration must not be guessed as addon-owned")
	}
}

func TestMarkAddonDisabledMenuTreePreservesConfiguredStatus(t *testing.T) {
	tree := []*adminin.MenuTree{
		{AdminMenu: entity.AdminMenu{Id: 1, Status: 1}, Children: []*adminin.MenuTree{
			{AdminMenu: entity.AdminMenu{Id: 2, Status: 1}},
			{AdminMenu: entity.AdminMenu{Id: 3, Status: 2}},
		}},
		{AdminMenu: entity.AdminMenu{Id: 4, Status: 1}},
	}

	markAddonDisabledMenuTree(tree, map[int64]struct{}{1: {}, 2: {}})

	if !tree[0].AddonDisabled || !tree[0].Children[0].AddonDisabled {
		t.Fatal("disabled plugin menus should be marked effectively disabled")
	}
	if tree[0].Children[1].AddonDisabled {
		t.Fatal("manually disabled child must not receive plugin-disabled marker")
	}
	if tree[0].Children[1].AddonDisabled || tree[1].AddonDisabled {
		t.Fatal("manually disabled and unrelated menus must not be marked as plugin-disabled")
	}
	if tree[0].Status != 1 || tree[0].Children[0].Status != 1 || tree[0].Children[1].Status != 2 {
		t.Fatal("effective status marking must preserve configured menu status")
	}
}
