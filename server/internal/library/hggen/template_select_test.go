package hggen

import (
	"context"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
	"hotgo/internal/consts"
)

func TestGenerationTemplateSelect(t *testing.T) {
	cfg := g.Cfg()
	old := cfg.GetAdapter()
	t.Cleanup(func() { cfg.SetAdapter(old) })
	fixture, err := gcfg.NewAdapterContent(`{"hggen":{"application":{"crud":{"templates":[{"group":"default"},{"group":"user"},{"group":"im","isAddon":true},{"group":"appAuth","isAddon":true},{"group":"openai","isAddon":true},{"group":"web"},{"group":"search"},{"group":"forum","isAddon":true},{"group":"addon","isAddon":true}]}}}}`)
	if err != nil {
		t.Fatal(err)
	}
	cfg.SetAdapter(fixture)
	rows, err := GenTypeSelect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, row := range rows {
		if row.Value != consts.GenCodesTypeCurd && row.Value != consts.GenCodesTypeTree {
			continue
		}
		seen++
		want := []int{0, 1, 5, 6, 8}
		if len(row.Templates) != len(want) {
			t.Fatal(row.Templates)
		}
		for i, option := range row.Templates {
			if option.Value != want[i] || option.IsAddon != (want[i] == 8) || (option.IsAddon && option.Label != "addon") {
				t.Fatal(option)
			}
		}
	}
	if seen != 2 {
		t.Fatal(seen)
	}
}
