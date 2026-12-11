// Copyright GoFrame gf Author(https://goframe.org). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

package gendao

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
	"golang.org/x/tools/imports"

	"github.com/gogf/gf/v2/container/garray"
	"github.com/gogf/gf/v2/container/gset"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/os/gview"
	"github.com/gogf/gf/v2/text/gregex"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"

	"hotgo/internal/library/hggen/internal/utility/mlog"
	"hotgo/internal/library/hggen/internal/utility/utils"
)

type (
	CGenDao      struct{}
	CGenDaoInput struct {
		g.Meta             `name:"dao" config:"{CGenDaoConfig}" usage:"{CGenDaoUsage}" brief:"{CGenDaoBrief}" eg:"{CGenDaoEg}" ad:"{CGenDaoAd}"`
		Path               string   `name:"path"                short:"p"  brief:"{CGenDaoBriefPath}" d:"internal"`
		Link               string   `name:"link"                short:"l"  brief:"{CGenDaoBriefLink}"`
		Tables             string   `name:"tables"              short:"t"  brief:"{CGenDaoBriefTables}"`
		TablesEx           string   `name:"tablesEx"            short:"x"  brief:"{CGenDaoBriefTablesEx}"`
		ShardingPattern    []string `name:"shardingPattern"     short:"sp" brief:"{CGenDaoBriefShardingPattern}"`
		Group              string   `name:"group"               short:"g"  brief:"{CGenDaoBriefGroup}" d:"default"`
		Prefix             string   `name:"prefix"              short:"f"  brief:"{CGenDaoBriefPrefix}"`
		RemovePrefix       string   `name:"removePrefix"        short:"r"  brief:"{CGenDaoBriefRemovePrefix}"`
		RemoveFieldPrefix  string   `name:"removeFieldPrefix"   short:"rf" brief:"{CGenDaoBriefRemoveFieldPrefix}"`
		JsonCase           string   `name:"jsonCase"            short:"j"  brief:"{CGenDaoBriefJsonCase}" d:"CamelLower"`
		ImportPrefix       string   `name:"importPrefix"        short:"i"  brief:"{CGenDaoBriefImportPrefix}"`
		DaoPath            string   `name:"daoPath"             short:"d"  brief:"{CGenDaoBriefDaoPath}" d:"dao"`
		TablePath          string   `name:"tablePath"           short:"tp" brief:"{CGenDaoBriefTablePath}" d:"table"`
		DoPath             string   `name:"doPath"              short:"o"  brief:"{CGenDaoBriefDoPath}" d:"model/do"`
		EntityPath         string   `name:"entityPath"          short:"e"  brief:"{CGenDaoBriefEntityPath}" d:"model/entity"`
		TplDaoTablePath    string   `name:"tplDaoTablePath"     short:"t0" brief:"{CGenDaoBriefTplDaoTablePath}"`
		TplDaoIndexPath    string   `name:"tplDaoIndexPath"     short:"t1" brief:"{CGenDaoBriefTplDaoIndexPath}"`
		TplDaoInternalPath string   `name:"tplDaoInternalPath"  short:"t2" brief:"{CGenDaoBriefTplDaoInternalPath}"`
		TplDaoDoPath       string   `name:"tplDaoDoPath"        short:"t3" brief:"{CGenDaoBriefTplDaoDoPathPath}"`
		TplDaoEntityPath   string   `name:"tplDaoEntityPath"    short:"t4" brief:"{CGenDaoBriefTplDaoEntityPath}"`
		StdTime            bool     `name:"stdTime"             short:"s"  brief:"{CGenDaoBriefStdTime}" orphan:"true"`
		WithTime           bool     `name:"withTime"            short:"w"  brief:"{CGenDaoBriefWithTime}" orphan:"true"`
		GJsonSupport       bool     `name:"gJsonSupport"        short:"n"  brief:"{CGenDaoBriefGJsonSupport}" orphan:"true"`
		OverwriteDao       bool     `name:"overwriteDao"        short:"v"  brief:"{CGenDaoBriefOverwriteDao}" orphan:"true"`
		DescriptionTag     bool     `name:"descriptionTag"      short:"c"  brief:"{CGenDaoBriefDescriptionTag}" orphan:"true"`
		NoJsonTag          bool     `name:"noJsonTag"           short:"k"  brief:"{CGenDaoBriefNoJsonTag}" orphan:"true"`
		NoModelComment     bool     `name:"noModelComment"      short:"m"  brief:"{CGenDaoBriefNoModelComment}" orphan:"true"`
		Clear              bool     `name:"clear"               short:"a"  brief:"{CGenDaoBriefClear}" orphan:"true"`
		GenTable           bool     `name:"genTable"            short:"gt" brief:"{CGenDaoBriefGenTable}" orphan:"true"`

		TypeMapping  map[DBFieldTypeName]CustomAttributeType  `name:"typeMapping"  short:"y"  brief:"{CGenDaoBriefTypeMapping}"  orphan:"true"`
		FieldMapping map[DBTableFieldName]CustomAttributeType `name:"fieldMapping" short:"fm" brief:"{CGenDaoBriefFieldMapping}" orphan:"true"`

		// internal usage purpose.
		genItems *CGenDaoInternalGenItems
	}
	CGenDaoOutput struct{}

	CGenDaoInternalInput struct {
		CGenDaoInput
		DB               gdb.DB
		TableNames       []string
		NewTableNames    []string
		ShardingTableSet *gset.StrSet
		tableFields      map[string]map[string]*gdb.TableField
	}
	DBTableFieldName    = string
	DBFieldTypeName     = string
	CustomAttributeType struct {
		Type   string `brief:"custom attribute type name"`
		Import string `brief:"custom import for this type"`
	}
)

var (
	createdAt          = gtime.Now()
	tplView            = gview.New()
	defaultTypeMapping = map[DBFieldTypeName]CustomAttributeType{
		"decimal": {
			Type: "float64",
		},
		"money": {
			Type: "float64",
		},
		"numeric": {
			Type: "float64",
		},
		"smallmoney": {
			Type: "float64",
		},
	}

	// tablewriter Options
	twRenderer = tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
		Borders: tw.Border{Top: tw.Off, Bottom: tw.Off, Left: tw.Off, Right: tw.Off},
		Settings: tw.Settings{
			Separators: tw.Separators{BetweenRows: tw.Off, BetweenColumns: tw.Off},
		},
		Symbols: tw.NewSymbols(tw.StyleASCII),
	}))
	twConfig = tablewriter.WithConfig(tablewriter.Config{
		Row: tw.CellConfig{
			Formatting: tw.CellFormatting{AutoWrap: tw.WrapNone},
		},
	})
)

func (c CGenDao) Dao(ctx context.Context, in CGenDaoInput) (*CGenDaoOutput, error) {
	in.genItems = newCGenDaoInternalGenItems()
	if in.Link != "" || !g.Cfg().Available(ctx) {
		if err := generate(ctx, in); err != nil {
			return nil, err
		}
	} else {
		configs, err := g.Cfg().Get(ctx, CGenDaoConfig)
		if err != nil {
			return nil, errors.New("read DAO configuration failed")
		}
		if configs.IsSlice() {
			for i, cfg := range configs.Interfaces() {
				item := in
				// Scan into item-specific values so one entry cannot change the CLI defaults.
				item.TypeMapping = maps.Clone(in.TypeMapping)
				item.FieldMapping = maps.Clone(in.FieldMapping)
				item.ShardingPattern = append([]string(nil), in.ShardingPattern...)
				if cfg == nil || gconv.Scan(cfg, &item) != nil {
					return nil, fmt.Errorf("invalid DAO configuration item %d", i+1)
				}
				if err := generate(ctx, item); err != nil {
					return nil, fmt.Errorf("generate DAO configuration item %d: %w", i+1, err)
				}
			}
		} else if err := generate(ctx, in); err != nil {
			return nil, err
		}
	}
	if err := doClear(in.genItems); err != nil {
		return nil, err
	}
	mlog.Print("done!")
	return nil, nil
}

// GenerateOne generates a single configuration for callers that stage their own output.
func GenerateOne(ctx context.Context, in CGenDaoInput) error {
	in.genItems = newCGenDaoInternalGenItems()
	return generate(ctx, in)
}

func generate(ctx context.Context, in CGenDaoInput) (err error) {
	if gfile.RealPath(in.Path) == "" {
		return fmt.Errorf("DAO output directory %q does not exist", in.Path)
	}
	removePrefixArray := gstr.SplitAndTrim(in.RemovePrefix, ",")

	// Configuration and driver errors can include the database connection string.
	var db gdb.DB
	if in.Link != "" {
		db, err = gdb.New(gdb.ConfigNode{Link: in.Link})
	} else {
		err = g.Try(ctx, func(context.Context) { db = g.DB(in.Group) })
	}
	if err != nil || db == nil {
		return errors.New("DAO database initialization failed")
	}
	if in.Link != "" {
		defer func() {
			if closeErr := db.Close(ctx); closeErr != nil && err == nil {
				err = errors.New("close DAO database failed")
			}
		}()
	}

	var tableNames []string
	if in.Tables != "" {
		tableNames = gstr.SplitAndTrim(in.Tables, ",")
	} else if tableNames, err = db.Tables(ctx); err != nil {
		return errors.New("fetch DAO tables failed")
	}
	if in.TablesEx != "" {
		array := garray.NewStrArrayFrom(tableNames)
		for _, p := range gstr.SplitAndTrim(in.TablesEx, ",") {
			if gstr.Contains(p, "*") || gstr.Contains(p, "?") {
				p = gstr.ReplaceByMap(p, map[string]string{"\r": "", "\n": ""})
				p = gstr.ReplaceByMap(p, map[string]string{"*": "\r", "?": "\n"})
				p = gregex.Quote(p)
				p = gstr.ReplaceByMap(p, map[string]string{"\r": ".*", "\n": "."})
				for _, v := range array.Clone().Slice() {
					if gregex.IsMatchString(p, v) {
						array.RemoveValue(v)
					}
				}
			} else {
				array.RemoveValue(p)
			}
		}
		tableNames = array.Slice()
	}

	if in.TypeMapping == nil {
		in.TypeMapping = maps.Clone(defaultTypeMapping)
	} else {
		in.TypeMapping = maps.Clone(in.TypeMapping)
		for key, typeMapping := range defaultTypeMapping {
			if _, ok := in.TypeMapping[key]; !ok {
				in.TypeMapping[key] = typeMapping
			}
		}
	}

	var (
		newTableNames       = make([]string, 0, len(tableNames))
		selectedTables      = make([]string, 0, len(tableNames))
		shardingNewTableSet = gset.NewStrSet()
	)
	for _, tableName := range tableNames {
		if tableName == "" {
			continue
		}
		newTableName := tableName
		for _, v := range removePrefixArray {
			newTableName = gstr.TrimLeftStr(newTableName, v, 1)
		}
		skip := false
		for _, pattern := range in.ShardingPattern {
			match, matchErr := gregex.MatchString(gstr.Replace(pattern, "?", `(.+)`), newTableName)
			if matchErr != nil {
				return fmt.Errorf("invalid DAO sharding pattern: %w", matchErr)
			}
			if len(match) < 2 {
				continue
			}
			newTableName = gstr.Trim(gstr.Replace(pattern, "?", ""), `_.-`)
			if shardingNewTableSet.Contains(newTableName) {
				skip = true
				continue
			}
			shardingNewTableSet.Add(in.Prefix + newTableName)
		}
		if skip {
			continue
		}
		newTableName = in.Prefix + newTableName
		if newTableName == "" {
			return fmt.Errorf("generated name for DAO table %q is empty", tableName)
		}
		selectedTables = append(selectedTables, tableName)
		newTableNames = append(newTableNames, newTableName)
	}

	fieldsByTable := make(map[string]map[string]*gdb.TableField, len(selectedTables))
	for _, tableName := range selectedTables {
		if _, ok := fieldsByTable[tableName]; ok {
			continue
		}
		fields, err := db.TableFields(ctx, tableName)
		if err != nil {
			return fmt.Errorf("fetch DAO fields for table %q failed", tableName)
		}
		fieldsByTable[tableName] = fields
	}

	in.genItems.Scale()
	internalInput := CGenDaoInternalInput{
		CGenDaoInput:     in,
		DB:               db,
		TableNames:       selectedTables,
		NewTableNames:    newTableNames,
		ShardingTableSet: shardingNewTableSet,
		tableFields:      fieldsByTable,
	}
	if err = generateDao(ctx, internalInput); err != nil {
		return err
	}
	if err = generateTable(ctx, internalInput); err != nil {
		return err
	}
	if err = generateDo(ctx, internalInput); err != nil {
		return err
	}
	if err = generateEntity(ctx, internalInput); err != nil {
		return err
	}
	in.genItems.SetClear(in.Clear)
	return nil
}

// GoImportPath resolves the import path of a DAO output directory without creating it.
func GoImportPath(dir string) (string, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("resolve DAO output directory: %w", err)
	}
	for parent := absDir; ; parent = filepath.Dir(parent) {
		modPath := filepath.Join(parent, "go.mod")
		contents, err := os.ReadFile(modPath)
		if err == nil {
			modulePath := modfile.ModulePath(contents)
			if err := module.CheckImportPath(modulePath); err != nil {
				return "", fmt.Errorf("missing or invalid module directive in %q: %w", modPath, err)
			}
			suffix, err := filepath.Rel(parent, absDir)
			if err != nil {
				return "", fmt.Errorf("resolve DAO import path: %w", err)
			}
			if suffix == "." {
				return modulePath, nil
			}
			return modulePath + "/" + filepath.ToSlash(suffix), nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("read go.mod: %w", err)
		}
		if filepath.Dir(parent) == parent {
			return "", fmt.Errorf("go.mod not found for DAO output directory %q", dir)
		}
	}
}

func writeGeneratedSource(path, source string) error {
	formatted, err := imports.Process(path, []byte(strings.TrimSpace(source)), nil)
	if err != nil {
		return fmt.Errorf("format generated Go source %q: %w", path, err)
	}
	if err = gfile.PutBytes(path, formatted); err != nil {
		return fmt.Errorf("write generated file %q: %w", path, err)
	}
	mlog.Print("generated:", gfile.RealPath(path))
	return nil
}

func getImportPartContent(ctx context.Context, source string, isDo bool, appendImports []string) (string, error) {
	var packageImportsArray = garray.NewStrArray()
	if isDo {
		packageImportsArray.Append(`"github.com/gogf/gf/v2/frame/g"`)
	}

	// Time package recognition.
	if strings.Contains(source, "gtime.Time") {
		packageImportsArray.Append(`"github.com/gogf/gf/v2/os/gtime"`)
	} else if strings.Contains(source, "time.Time") {
		packageImportsArray.Append(`"time"`)
	}

	// Json type.
	if strings.Contains(source, "gjson.Json") {
		packageImportsArray.Append(`"github.com/gogf/gf/v2/encoding/gjson"`)
	}

	// Check and update imports in go.mod
	if len(appendImports) > 0 {
		goModPath := utils.GetModPath()
		if goModPath == "" {
			return "", errors.New("go.mod not found in current project")
		}
		contents, err := os.ReadFile(goModPath)
		if err != nil {
			return "", fmt.Errorf("read go.mod: %w", err)
		}
		mod, err := modfile.Parse(goModPath, contents, nil)
		if err != nil {
			return "", fmt.Errorf("parse go.mod: %w", err)
		}
		for _, appendImport := range appendImports {
			found := false
			for _, require := range mod.Require {
				if gstr.Contains(appendImport, require.Mod.Path) {
					found = true
					break
				}
			}
			if !found {
				if err = exec.CommandContext(ctx, "go", "get", "--", appendImport).Run(); err != nil {
					return "", fmt.Errorf("go get %q: %w", appendImport, err)
				}
			}
			packageImportsArray.Append(fmt.Sprintf(`"%s"`, appendImport))
		}
	}

	// Generate and write content to golang file.
	packageImportsStr := ""
	if packageImportsArray.Len() > 0 {
		packageImportsStr = fmt.Sprintf("import(\n%s\n)", packageImportsArray.Join("\n"))
	}
	return packageImportsStr, nil
}

func assignDefaultVar(view *gview.View, in CGenDaoInternalInput) {
	var (
		tplCreatedAtDatetimeStr string
		tplDatetimeStr          = createdAt.String()
	)
	if in.WithTime {
		tplCreatedAtDatetimeStr = fmt.Sprintf(`Created at %s`, tplDatetimeStr)
	}
	view.Assigns(g.Map{
		tplVarDatetimeStr:          tplDatetimeStr,
		tplVarCreatedAtDatetimeStr: tplCreatedAtDatetimeStr,
	})
}

func sortFieldKeyForDao(fieldMap map[string]*gdb.TableField) []string {
	names := make(map[int]string)
	for _, field := range fieldMap {
		names[field.Index] = field.Name
	}
	var (
		i      = 0
		j      = 0
		result = make([]string, len(names))
	)
	for {
		if len(names) == 0 {
			break
		}
		if val, ok := names[i]; ok {
			result[j] = val
			j++
			delete(names, i)
		}
		i++
	}
	return result
}

func loadTemplate(filePath, defaultContent string) (string, error) {
	if filePath == "" {
		return defaultContent, nil
	}
	contents, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("read DAO template: %w", err)
	}
	if len(contents) == 0 {
		return "", fmt.Errorf("DAO template %q is empty", filePath)
	}
	return string(contents), nil
}
