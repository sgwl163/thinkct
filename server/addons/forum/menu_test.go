package forum

import (
	"hotgo/internal/library/addons"

	"testing"
)

func TestForumDefinitionMenus(t *testing.T) {
	manifest, ok := addons.Inventory("forum")
	menu, hasMenu := addons.GetMenu("forum")
	if !ok || !hasMenu || len(manifest.Tables) != 6 || len(menu.Pages) != 4 {
		t.Fatal("incomplete forum definition")
	}
	spec := menu.Spec("forum")
	first := spec.Pages[0]
	if spec.Root.Name != "addons_forum" || first.Directory.Name != "forum_category" || first.Directory.Redirect != first.Page.Component || first.Page.Name != "forum_categoryIndex" || first.Page.ActiveMenu != first.Directory.Name || first.Page.Hidden != 1 || first.Page.Permissions != "/forum/category/list" {
		t.Fatal("forum menu changed")
	}
	count := 1
	for _, item := range spec.Pages {
		count += 2 + len(item.Buttons)
		for _, button := range item.Buttons {
			if button.Permissions == item.Page.Permissions || button.Type != 3 {
				t.Fatal(button.Name)
			}
		}
	}
	if count != 27 {
		t.Fatalf("got %d rows", count)
	}
	menu.Pages[0].Operations[0] = "changed"
	manifest.Tables[0] = "changed"
	manifest, _ = addons.Inventory("forum")
	menu, _ = addons.GetMenu("forum")
	if menu.Pages[0].Operations[0] != "list" || manifest.Tables[0] == "changed" {
		t.Fatal("registration mutated")
	}
	menu.ModuleDirectories = false
	flat := menu.Spec("forum").Pages[0]
	if flat.Directory != nil || flat.Page.Name != "addons_forum_category" || flat.Page.Hidden != 0 || flat.Buttons[0].Name != "addons_forum_category_view" {
		t.Fatal("flat menu changed")
	}
}
