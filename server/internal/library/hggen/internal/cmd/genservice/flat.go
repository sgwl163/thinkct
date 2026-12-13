package genservice

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"

	"github.com/gogf/gf/v2/container/garray"
	"github.com/gogf/gf/v2/container/gmap"
	"golang.org/x/tools/imports"
)

// FlatService 处理插件根 logic 包。保留已有手写接口，只维护单独的增量文件。
func (c CGenService) FlatService(in CGenServiceInput) error {
	const output = "hggen_flat.go"
	target := filepath.Join(in.DstFolder, output)
	entries, err := os.ReadDir(in.DstFolder)
	if err != nil {
		return err
	}
	declared := map[string]bool{}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		path := filepath.Join(in.DstFolder, name)
		if name == output {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if !bytes.Contains(data, []byte("Code generated")) || !bytes.Contains(data, []byte("DO NOT EDIT.")) {
				return fmt.Errorf("服务文件 %s 由人工维护", path)
			}
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		for _, d := range file.Decls {
			switch decl := d.(type) {
			case *ast.FuncDecl:
				if decl.Recv == nil {
					declared[decl.Name.Name] = true
				}
			case *ast.GenDecl:
				for _, spec := range decl.Specs {
					if typ, ok := spec.(*ast.TypeSpec); ok {
						declared[typ.Name.Name] = true
					}
				}
			}
		}
	}
	entries, err = os.ReadDir(in.SrcFolder)
	if err != nil {
		return err
	}
	functions := gmap.NewListMap()
	packages := garray.NewSortedStrArray().SetUnique(true)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		pkgs, _, methods, err := c.parseItemsInSrc(filepath.Join(in.SrcFolder, entry.Name()))
		if err != nil {
			return err
		}
		if err = c.calculateFuncItems(in, methods, functions); err != nil {
			return err
		}
		if err = c.calculateImportedItems(in, pkgs, methods, packages); err != nil {
			return err
		}
	}
	if err = c.validateServiceInterface("logic", functions); err != nil {
		return err
	}
	for _, key := range functions.Keys() {
		name := key.(string)
		if declared[name] && declared["Register"+name] && declared["I"+name] {
			functions.Remove(key)
			continue
		}
		if declared[name] || declared["Register"+name] || declared["I"+name] {
			return fmt.Errorf("已有服务 %s 声明不完整，请核对手写接口", name)
		}
	}
	if functions.Size() == 0 {
		if in.Clear {
			if err = os.Remove(target); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
		return nil
	}
	var buf bytes.Buffer
	c.generatePackageImports(&buf, "service", packages.Slice())
	c.generateType(&buf, functions, "service")
	c.generateVar(&buf, functions)
	c.generateFunc(&buf, functions)
	data, err := imports.Process(target, buf.Bytes(), nil)
	if err != nil {
		return err
	}
	return os.WriteFile(target, data, 0644)
}
