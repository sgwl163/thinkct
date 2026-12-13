package genservice

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerationFlatService(t *testing.T) {
	cfg := CGenServiceInput{SrcFolder: t.TempDir(), DstFolder: t.TempDir(), StPattern: `^s([A-Z]\w+)$`}
	manual := `package service
 type IImOld interface { List() }
 func ImOld() IImOld {return nil}
 func RegisterImOld(v IImOld) {}`
	write := func(path, data string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	old := filepath.Join(cfg.DstFolder, "service.go")
	write(old, manual)
	write(filepath.Join(cfg.SrcFolder, "old.go"), `package im
 type sImOld struct{}
 func (*sImOld) List(){}`)
	fresh := filepath.Join(cfg.SrcFolder, "new.go")
	write(fresh, `package im
 import "context"
 type sImNew struct{}
 func (*sImNew) List(ctx context.Context) error{return nil}`)
	gen := CGenService{}
	target := filepath.Join(cfg.DstFolder, "hggen_flat.go")
	for range 2 {
		if err := gen.FlatService(cfg); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(target)
		if err != nil || !strings.Contains(string(b), "RegisterImNew") || strings.Contains(string(b), "ImOld") {
			t.Fatal(err, string(b))
		}
	}
	if err := os.Remove(fresh); err != nil {
		t.Fatal(err)
	}
	cfg.Clear = true
	if err := gen.FlatService(cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(old); err != nil || string(b) != manual {
		t.Fatal("手写接口被修改")
	}
}
