package views

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gogf/gf/v2/text/gstr"
	"hotgo/internal/library/hggen/internal/cmd/gendao"
	"hotgo/internal/model/input/sysin"
)

var addonTableName = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

// generateAddonDAO 只暂存当前主表和关联表，由常规预览、发布清单统一处理覆盖和清理。
func (in *CurdPreviewInput) generateAddonDAO(ctx context.Context, generate func(context.Context, gendao.CGenDaoInput) error) error {
	cfg := in.DaoConfig
	if cfg.Group != in.In.DbName || cfg.Group == "" {
		return fmt.Errorf("插件 DAO 数据库分组不匹配")
	}
	root, err := filepath.Abs(filepath.Join("addons", in.In.AddonName))
	if err != nil {
		return err
	}
	mod, err := GetModName(ctx)
	if err != nil {
		return err
	}
	cfg.ImportPrefix = mod + "/addons/" + in.In.AddonName
	cfg.DaoPath, cfg.DoPath, cfg.EntityPath = "dao", "model/do", "model/entity"
	cfg.GenTable, cfg.Clear = false, false
	cfg.TablesEx, cfg.ShardingPattern = "", nil
	var tables []string
	files := make(map[string]string)
	add := func(table, dao string) error {
		if !addonTableName.MatchString(table) {
			return fmt.Errorf("无效的插件表名 %q", table)
		}
		name := table
		for _, prefix := range gstr.SplitAndTrim(cfg.RemovePrefix, ",") {
			name = strings.TrimPrefix(name, prefix)
		}
		name = cfg.Prefix + name
		if !addonTableName.MatchString(name) || gstr.CaseCamel(name) != dao {
			return fmt.Errorf("插件表 %s 的 DAO 名称与生成配置不一致", table)
		}
		base := gstr.CaseSnake(name)
		if !filepath.IsLocal(base+".go") || strings.Trim(base, "_") != base {
			return fmt.Errorf("无效的 DAO 文件名 %q", base)
		}
		if old, ok := files[base]; ok {
			if old != table {
				return fmt.Errorf("插件表 %s 和 %s 的 DAO 文件名冲突", old, table)
			}
			return nil
		}
		files[base] = table
		tables = append(tables, table)
		return nil
	}
	if err = add(in.In.TableName, in.In.DaoName); err != nil {
		return err
	}
	for _, join := range in.options.Join {
		if err = add(join.LinkTable, join.DaoName); err != nil {
			return err
		}
	}
	cfg.Tables = strings.Join(tables, ",")
	cfg.Path, err = os.MkdirTemp("", "hotgo-addon-dao-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(cfg.Path)
	if err = generate(ctx, cfg); err != nil {
		return err
	}
	for base := range files {
		for _, dir := range []string{"dao", "dao/internal", "model/do", "model/entity"} {
			filename := base
			if strings.HasSuffix(base, "_test") && strings.HasPrefix(dir, "dao") {
				filename += "_table"
			}
			rel := dir + "/" + filename + ".go"
			data, err := os.ReadFile(filepath.Join(cfg.Path, rel))
			if err != nil {
				return err
			}
			file := &sysin.GenFile{Content: string(data)}
			in.setGeneratedFilePath(file, filepath.Join(root, rel))
			in.content.Views[rel] = file
		}
	}
	return nil
}
