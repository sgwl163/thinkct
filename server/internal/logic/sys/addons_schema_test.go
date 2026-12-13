package sys

import (
	"context"
	"errors"
	"hotgo/internal/library/addons"
	"testing"
)

type schemaHookTestModule struct {
	addons.Module
	called bool
	err    error
}

func (m *schemaHookTestModule) EnsureSchema(context.Context) error { m.called = true; return m.err }
func TestOptionalAddonSchemaHook(t *testing.T) {
	ctx := context.Background()
	plain := &struct{ addons.Module }{}
	if err := addons.EnsureSchema(ctx, &addonWithMenus{Module: plain, ctx: ctx}); err != nil {
		t.Fatal(err)
	}
	want := errors.New("schema check failed")
	module := &schemaHookTestModule{err: want}
	if err := addons.EnsureSchema(ctx, &addonWithMenus{Module: module, ctx: ctx}); !errors.Is(err, want) || !module.called {
		t.Fatalf("schema hook not forwarded: %v", err)
	}
}
