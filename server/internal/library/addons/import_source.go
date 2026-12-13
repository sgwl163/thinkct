package addons

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// 只允许本插件的独立目录。旧包中的宿主模型需人工合入。
func importPath(entry string, roots []string) (string, error) {
	if len(entry) > 512 || !fs.ValidPath(entry) || strings.ContainsAny(entry, `\:`) || !filepath.IsLocal(entry) {
		return "", errors.New("源码路径无效")
	}
	for _, part := range strings.Split(entry, "/") {
		if strings.HasPrefix(part, ".") || strings.TrimRight(part, ". ") != part || part == "node_modules" || part == "dist" {
			return "", errors.New("源码路径无效")
		}
	}
	for i, root := range roots {
		prefix := path.Join("server", root)
		if i == 1 {
			if entry == prefix {
				return root, nil
			}
			continue
		}
		if rest, ok := strings.CutPrefix(entry, prefix+"/"); ok {
			ext := strings.ToLower(path.Ext(rest))
			if (i == 0 && rest == "addon.json") || (i == 4 && rest == "public/default") || (ext != "" && strings.Contains(sourceTypes, " "+ext+" ")) {
				return root + "/" + rest, nil
			}
		}
	}
	return "", fmt.Errorf("文件不在插件独立源码范围内，请手动合入：%s", entry)
}

// Import 校验完整包后再发布。注册文件由本地模板生成，不直接使用包里的注册代码。
func (a SourceArchive) Import() error {
	if sourceName(a.Name) != nil || !a.Independent(a.Name) || len(a.hashes)+1 != len(a.files) {
		return errors.New("请上传完整的独立插件源码包")
	}
	if _, ok := LookupModule(a.Name); ok {
		return errors.New("已有同名插件，请手动核对版本")
	}
	for _, file := range []string{"go.mod", "../web/package.json"} {
		if info, err := sourceStat(file); err != nil || !info.Mode().IsRegular() {
			return errors.New("请从包含前后端源码的项目 server 目录运行后台")
		}
	}
	roots := sourceRoots(a.Name)
	outputs := map[string][]byte{}
	seen := map[string]bool{}
	remaining := int64(64 << 20)
	for _, f := range a.files {
		key := strings.ToLower(f.Name)
		if seen[key] || !f.Mode().IsRegular() {
			return errors.New("源码包包含重复路径或非普通文件")
		}
		seen[key] = true
		if f.Name == "source.json" {
			continue
		}
		dest, err := importPath(f.Name, roots)
		if err != nil {
			return err
		}
		limit := min(remaining, 16<<20)
		if f.UncompressedSize64 > uint64(limit) {
			return errors.New("插件源码超过大小限制")
		}
		r, err := f.Open()
		if err != nil {
			return err
		}
		data, err := io.ReadAll(io.LimitReader(r, limit+1))
		r.Close()
		if err != nil || int64(len(data)) > limit || sourceHash(data) != a.hashes[f.Name] {
			return fmt.Errorf("插件文件校验失败：%s", f.Name)
		}
		remaining -= int64(len(data))
		outputs[dest] = data
	}
	if len(outputs[roots[0]+"/main.go"]) == 0 || len(outputs[roots[1]]) == 0 {
		return errors.New("插件缺少入口或注册文件")
	}
	outputs[roots[1]] = []byte(strings.ReplaceAll(importModules, "@{.name}", a.Name))
	sourceMu.Lock()
	defer sourceMu.Unlock()
	return publishSources(a.Name, outputs)
}

// 待编译仅用于管理列表，不加入运行时注册表，也不写安装记录。
func PendingSources() []*Skeleton {
	entries, _ := os.ReadDir("addons/modules")
	var pending []*Skeleton
	for _, entry := range entries {
		name, ok := strings.CutSuffix(entry.Name(), ".go")
		if !ok || sourceName(name) != nil || !entry.Type().IsRegular() {
			continue
		}
		if _, compiled := LookupModule(name); compiled {
			continue
		}
		data, err := readSourceLimited("addons/"+name+"/addon.json", 16<<20)
		var m Manifest
		if err == nil && json.Unmarshal(data, &m) == nil && m.Validate(name) == nil {
			pending = append(pending, &Skeleton{Name: name, Label: m.Label, Group: m.Group, Version: m.Version})
		}
	}
	return pending
}
