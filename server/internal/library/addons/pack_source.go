package addons

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// SourceScope 列表只读取已编译的清单，不扫描文件系统。
func SourceScope(name string) string {
	m, _ := Inventory(name)
	return m.SourceScope(name)
}

func appAuthExportOnly(m Manifest) bool {
	return m.Name == "appAuth" && m.Namespace == "hg_app_" && len(m.Tables) == 0 && m.Blocked == "宿主共享应用表，禁止整表迁移" && slices.Equal(m.Shared, []string{
		"hg_app_auth",
		"hg_app_daoban",
		"hg_app_log",
		"hg_app_products",
		"hg_app_version",
	})
}

func (m Manifest) SourceScope(name string) string {
	if sourceName(name) != nil || m.Validate(name) != nil {
		return ""
	}
	if appAuthExportOnly(m) {
		return "仅导出插件源码、注册文件、后台页面及专属资源；依赖宿主共享应用表和内部模型，不含宿主模型及业务数据，不能直接导入安装"
	}
	if !m.Independent(name) {
		return ""
	}
	scope := "插件源码、注册文件、后台页面及专属资源（按项目实际文件打包）"
	if len(m.Tables) > 0 {
		if _, ok := GetModule(name).(interface{ EnsureSchema(context.Context) error }); !ok {
			return scope + "。未声明自动建表，请确认目标项目已具备所需表结构"
		}
		scope += "，含建表定义"
	}
	return scope
}

const sourceTypes = " .go .vue .ts .tsx .js .jsx .css .scss .less .html .tpl .tmpl .template .md .svg .png .jpg .jpeg .gif .webp .ico .woff .woff2 "

// PackSource exports current development files, never the deletion ledger or database rows.
func PackSource(name string) ([]byte, error) {
	m, ok := Inventory(name)
	if !ok {
		return nil, errors.New("插件清单无效或尚未编译")
	}
	scope := m.SourceScope(name)
	if scope == "" {
		return nil, errors.New("插件清单无效或含共享依赖，无法独立打包")
	}
	exportOnly := appAuthExportOnly(m)
	sourceMu.Lock()
	defer sourceMu.Unlock()
	roots := sourceRoots(name)
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	hashes := sourceHashes{}
	seen := map[string]bool{}
	remaining := int64(64 << 20)
	add := func(file string) error {
		file = filepath.ToSlash(file)
		entry := path.Join("server", file)
		key := strings.ToLower(entry)
		if !fs.ValidPath(entry) || strings.ContainsAny(entry, `\:`) || seen[key] || len(entry) > 512 || len(hashes) >= 4096 {
			return fmt.Errorf("插件文件路径重复、无效或数量超限: %s", entry)
		}
		seen[key] = true
		data, err := readSourceLimited(file, min(remaining, 16<<20))
		if err != nil {
			return fmt.Errorf("缺少插件源码或文件不可安全读取: %s (%w)", entry, err)
		}
		remaining -= int64(len(data))
		switch file {
		case roots[0] + "/addon.json":
			var disk Manifest
			if json.Unmarshal(data, &disk) != nil || disk.Validate(name) != nil || disk.Version != m.Version || disk.Namespace != m.Namespace || !slices.Equal(disk.Tables, m.Tables) || !slices.Equal(disk.Shared, m.Shared) || disk.Blocked != m.Blocked {
				return errors.New("插件声明与运行版本不一致，请重新构建后打包")
			}
		case roots[1]:
			if !bytes.Contains(data, []byte(`"hotgo/addons/`+name+`"`)) {
				return errors.New("插件注册文件不匹配")
			}
		}
		hashes[entry] = sourceHash(data)
		dst, err := w.Create(entry)
		if err != nil {
			return err
		}
		_, err = dst.Write(data)
		return err
	}
	for i, root := range roots {
		info, err := sourceStat(root)
		if i >= 2 && errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil || info.IsDir() != (i != 1) {
			return nil, fmt.Errorf("插件源码目录或注册文件缺失或不安全: %s", root)
		}
		err = filepath.WalkDir(root, func(file string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.Type()&os.ModeSymlink != 0 {
				return errors.New("插件源码不能包含链接")
			}
			if strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules" || d.Name() == "dist" {
				if d.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			if d.IsDir() {
				_, err = sourceStat(file)
				return err
			}
			ext := strings.ToLower(filepath.Ext(file))
			if filepath.ToSlash(file) != roots[0]+"/addon.json" && filepath.ToSlash(file) != roots[4]+"/public/default" && (ext == "" || !strings.Contains(sourceTypes, " "+ext+" ")) {
				return fmt.Errorf("请移出非源码文件再打包: %s", file)
			}
			return add(file)
		})
		if err != nil {
			return nil, err
		}
	}
	required := []string{roots[0] + "/addon.json", roots[0] + "/main.go"}
	if menu, ok := GetMenu(name); ok {
		for _, page := range menu.Pages {
			if hashes[path.Join("server", roots[0], "menu.go")] == "" {
				required = append(required, roots[0]+"/menu_"+page.Name+"_gen.go")
			}
			required = append(required, roots[2]+"/"+page.Name+"/index.ts", roots[3]+"/"+page.Name+"/index.vue")
		}
	}
	for _, file := range required {
		if hashes[path.Join("server", file)] == "" {
			return nil, fmt.Errorf("缺少插件文件: %s", file)
		}
	}
	// 插件内模型已随目录收集。只有旧布局才从宿主补充专属文件。
	if !exportOnly {
		for _, table := range m.Tables {
			filename := strings.TrimPrefix(table, "hg_") + ".go"
			local := hashes[path.Join("server", roots[0], "dao", filename)] != ""
			for _, dir := range []string{"dao", "dao/internal", "model/do", "model/entity"} {
				if local {
					if hashes[path.Join("server", roots[0], dir, filename)] == "" {
						return nil, fmt.Errorf("缺少插件模型: %s/%s", dir, filename)
					}
				} else if err := add("internal/" + dir + "/" + filename); err != nil {
					return nil, err
				}
			}
		}
	}
	install := "上传源码 ZIP，待编译时手动构建发布后端及管理端，再到插件管理安装。"
	format := "hotgo-source/1"
	if exportOnly {
		install = "此包仅供备份、审阅及兼容宿主中的人工合入，不支持直接导入或安装。"
		format = "hotgo-source-export/1"
	}
	meta, err := w.Create("source.json")
	if err != nil {
		return nil, err
	}
	if err = json.NewEncoder(meta).Encode(map[string]any{"format": format, "name": name, "version": m.Version, "sha256": hashes, "tables": m.Tables, "scope": scope, "install": install}); err != nil {
		return nil, err
	}
	if err = w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

type SourceArchive struct {
	Manifest
	files  []*zip.File
	hashes sourceHashes
}

func ReadSource(src io.ReaderAt, size int64) (Manifest, error) {
	a, err := OpenSource(src, size)
	return a.Manifest, err
}

func OpenSource(src io.ReaderAt, size int64) (SourceArchive, error) {
	var m SourceArchive
	z, err := zip.NewReader(src, size)
	if err != nil || len(z.File) > 4097 {
		return m, errors.New("插件源码 ZIP 无效")
	}
	var meta struct {
		Format, Name, Version string
		SHA256                sourceHashes
	}
	entry, err := fs.Stat(z, "source.json")
	if err != nil || entry.Size() > 4<<20 {
		return m, errors.New("缺少有效的源码清单")
	}
	data, err := fs.ReadFile(z, "source.json")
	if err != nil || json.Unmarshal(data, &meta) != nil || meta.Format != "hotgo-source/1" || sourceName(meta.Name) != nil {
		return m, errors.New("请上传插件源码 ZIP")
	}
	root := "server/addons/" + meta.Name + "/"
	info, err := fs.Stat(z, root+"addon.json")
	if err != nil || info.Size() > 16<<20 {
		return m, errors.New("插件声明无效")
	}
	data, err = fs.ReadFile(z, root+"addon.json")
	if err != nil || json.Unmarshal(data, &m.Manifest) != nil || m.Validate(meta.Name) != nil || m.Version != meta.Version {
		return SourceArchive{}, errors.New("插件名称或版本与清单不一致")
	}
	m.files, m.hashes = z.File, meta.SHA256
	return m, nil
}
