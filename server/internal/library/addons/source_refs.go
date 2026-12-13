package addons

import (
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Include tests and build-tagged Go files. Only the generated blank import
// belongs to this addon. Never edit another package or shared registration.
func checkSourceReferences(name string, roots []string) error {
	target := "hotgo/addons/" + name
	ref := regexp.MustCompile(`(?i)(?:^|[/"'\x60])addons/` + name + `(?:[^a-z0-9_-]|$)`)
	relative := regexp.MustCompile(`["\x27\x60]((?:\.\.?/)+[^"\x27\x60\n]+)["\x27\x60]`)
	usesModules, hasModule := false, false
	for _, base := range []string{".", "../web/src"} {
		if _, err := sourceStat(base); err != nil {
			if base == "../web/src" && errors.Is(err, os.ErrNotExist) {
				continue
			}
			return err
		}
		err := filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			path = filepath.ToSlash(path)
			if d.IsDir() {
				switch d.Name() {
				case ".git", "node_modules", ".sources":
					return fs.SkipDir
				}
				for _, root := range roots {
					if path == root {
						return fs.SkipDir
					}
				}
				info, err := d.Info()
				if err != nil {
					return err
				}
				if sourceReparse(info) {
					return fmt.Errorf("linked source directory %s", path)
				}
				return nil
			}
			if path == roots[1] {
				return nil
			}
			if d.Type()&os.ModeSymlink != 0 {
				return fmt.Errorf("linked source path %s", path)
			}
			ext := strings.ToLower(filepath.Ext(path))
			if base == "." && ext != ".go" {
				return nil
			}
			switch ext {
			case ".go", ".vue", ".js", ".ts", ".tsx", ".jsx", ".mjs", ".css", ".scss", ".less":
			default:
				return nil
			}
			data, err := readSource(path)
			if err != nil {
				return err
			}
			if ext == ".go" {
				file, err := parser.ParseFile(token.NewFileSet(), path, data, parser.ImportsOnly)
				if err != nil {
					return err
				}
				if filepath.ToSlash(filepath.Dir(path)) == "addons/modules" && file.Name.Name == "modules" && !strings.HasSuffix(path, "_test.go") {
					hasModule = true
				}
				for _, imp := range file.Imports {
					p, err := strconv.Unquote(imp.Path.Value)
					if err != nil {
						return err
					}
					if p == target || strings.HasPrefix(p, target+"/") {
						return fmt.Errorf("addon imported by %s", path)
					}
					if p == "hotgo/addons/modules" {
						usesModules = true
					}
				}
			}
			if base != "." {
				for _, match := range relative.FindAllSubmatch(data, -1) {
					resolved := filepath.ToSlash(filepath.Join(filepath.Dir(path), string(match[1])))
					if ref.MatchString(resolved) {
						return fmt.Errorf("relative addon reference in %s", path)
					}
				}
			}
			if ref.Match(data) {
				return fmt.Errorf("addon referenced by %s", path)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	if usesModules && !hasModule {
		return fmt.Errorf("removal would leave imported addons/modules empty")
	}
	return nil
}
