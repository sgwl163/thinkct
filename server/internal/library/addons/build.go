// Package addons
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package addons

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gogf/gf/v2/text/gstr"
	"hotgo/internal/consts"
	"hotgo/internal/model"
	"hotgo/utility/validate"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type BuildOption struct {
	Skeleton Skeleton
	Config   *model.BuildAddonConfig
	Extend   []string `json:"extend" dc:"扩展功能"`
}

// Build 构建新插件
func Build(ctx context.Context, option *BuildOption) (err error) {
	sourceMu.Lock()
	defer sourceMu.Unlock()
	sk := option.Skeleton
	if err := sourceName(sk.Name); err != nil {
		return err
	}
	resourcePath := GetResourcePath(ctx)
	roots := sourceRoots(sk.Name)
	paths := map[int]string{0: GetModulePath(sk.Name), 4: resourcePath + "/addons/" + sk.Name}
	for i, path := range paths {
		abs, e := filepath.Abs(path)
		if e != nil {
			return e
		}
		want, e := filepath.Abs(roots[i])
		if e != nil {
			return e
		}
		if abs != want {
			return fmt.Errorf("unsupported addon generator path %q", path)
		}
	}
	outputs, err := renderSources(sk, option.Config.SrcPath, validate.InSlice(option.Extend, consts.AddonsExtendResourcePublic), validate.InSlice(option.Extend, consts.AddonsExtendResourceTemplate))
	if err != nil {
		return err
	}
	return publishSources(sk.Name, outputs)
}

// 创建和上传共用来源记录。先写业务文件，最后才接入 Go 注册入口。
func publishSources(name string, outputs map[string][]byte) (err error) {
	roots := sourceRoots(name)
	for _, path := range append(roots, sourceRecord(name), sourcePending(name)) {
		if _, e := sourceStat(path); !errors.Is(e, os.ErrNotExist) {
			if e != nil {
				return e
			}
			return fmt.Errorf("已有插件文件，未覆盖，请手动核对 %s", path)
		}
	}
	hashes := sourceHashes{}
	var created []string
	defer func() {
		if err == nil {
			return
		}
		for _, file := range created {
			if checkSource(file, hashes[file]) == nil {
				_ = os.Remove(file)
			}
		}
		for _, file := range created {
			for dir := filepath.ToSlash(filepath.Dir(file)); dir != "."; dir = filepath.ToSlash(filepath.Dir(dir)) {
				if dir == "addons/modules" {
					break
				}
				if os.Remove(dir) != nil || dir == roots[0] || dir == roots[2] || dir == roots[3] || dir == roots[4] {
					break
				}
			}
		}
	}()
	for file, data := range outputs {
		hashes[file] = sourceHash(data)
		if file == roots[1] {
			continue
		}
		if err = createSource(file, data, 0644); err != nil {
			return err
		}
		created = append(created, file)
	}
	if err = writeSourceRecord(sourceRecord(name), hashes); err != nil {
		return err
	}
	if err = createSource(roots[1], outputs[roots[1]], 0644); err != nil {
		_ = os.Remove(sourceRecord(name))
	}
	return err
}

func renderSources(sk Skeleton, templates string, public, view bool) (map[string][]byte, error) {
	replaces := map[string]string{
		"@{.label}":       sk.Label,
		"@{.name}":        sk.Name,
		"@{.group}":       strconv.Itoa(sk.Group),
		"@{.brief}":       sk.Brief,
		"@{.description}": sk.Description,
		"@{.author}":      sk.Author,
		"@{.version}":     sk.Version,
		"@{.hgVersion}":   consts.VersionApp, // HG 版本
	}
	sk.RootPath = ""
	meta := Manifest{Skeleton: sk, Format: 1, Namespace: "hg_addon_" + strings.ToLower(sk.Name) + "_", Tables: []string{}, Shared: []string{}}
	if err := meta.Validate(sk.Name); err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return nil, err
	}
	roots := sourceRoots(sk.Name)
	render := func(text string) []byte { return []byte(gstr.ReplaceByMap(text, replaces)) }
	files := map[string][]byte{
		roots[0] + "/addon.json": data,
		roots[1]:                 render(importModules),
	}
	if public {
		files[roots[4]+"/public/default"] = []byte(sk.Name)
	}
	if view {
		files[roots[4]+"/template/home/index.html"] = []byte(resourceTemplateHomeFile)
	}
	if templates == "" {
		return nil, fmt.Errorf("empty addon template path")
	}
	err = filepath.WalkDir(templates, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			_, err := sourceStat(path)
			return err
		}
		rel, err := filepath.Rel(templates, path)
		if err != nil {
			return err
		}
		rel = strings.TrimSuffix(filepath.ToSlash(rel), ".template")
		dest := roots[0] + "/" + rel
		if !fs.ValidPath(rel) || files[dest] != nil {
			return fmt.Errorf("invalid or duplicate template %s", path)
		}
		b, err := readSource(path)
		if err != nil {
			return err
		}
		files[dest] = render(string(b))
		return nil
	})
	return files, err
}
