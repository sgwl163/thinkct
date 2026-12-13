package sys

import (
	"os"
	"path/filepath"
	"testing"

	"hotgo/internal/library/hggen/views"
)

func TestGenerationTemplateEvidence(t *testing.T) {
	artifactTestRoot(t)
	m := &buildArtifactManifest{Files: map[string]buildArtifact{}}
	add := func(key string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(key), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(key, []byte("fixture"), 0644); err != nil {
			t.Fatal(err)
		}
		hash, err := artifactDigest(key)
		if err != nil {
			t.Fatal(err)
		}
		m.Files[key] = buildArtifact{Hash: hash}
	}
	add("storage/data/generate/addons/order_menu.sql")
	if got, err := ownedAddonName(m); err != nil || got != "" {
		t.Fatal(got, err)
	}
	const logic = "addons/im/logic/order.go"
	add(logic)
	if got, err := ownedAddonName(m); err != nil || got != "im" {
		t.Fatal(got, err)
	}
	id := views.TemplateIdentity{Key: "addon", Version: 1, Addon: "im"}
	if err := verifyTemplateArtifacts(m, id); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(logic, []byte("modified"), 0644); err != nil {
		t.Fatal(err)
	}
	if got, err := ownedAddonName(m); err != nil || got != "" {
		t.Fatal(got, err)
	}
	add(logic)
	add("addons/forum/logic/sys/order.go")
	if _, err := ownedAddonName(m); err == nil {
		t.Fatal("混合插件不能推断归属")
	}
	if err := verifyTemplateArtifacts(m, id); err == nil {
		t.Fatal("不允许跨插件清理")
	}
	for _, key := range []string{"internal/logic/sys/order.go", "../web/src/views/addons/forum/order/index.vue", "storage/data/generate/addons/forum/order_menu.sql"} {
		m.Files = map[string]buildArtifact{key: {}}
		if err := verifyTemplateArtifacts(m, id); err == nil {
			t.Fatal(key)
		}
	}
}
