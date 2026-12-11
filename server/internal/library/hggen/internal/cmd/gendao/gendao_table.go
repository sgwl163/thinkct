// Copyright GoFrame gf Author(https://goframe.org). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

package gendao

import (
	"bytes"
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"strconv"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/gview"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"

	"hotgo/internal/library/hggen/internal/consts"
)

// generateTable generates field metadata files for the selected tables.
func generateTable(ctx context.Context, in CGenDaoInternalInput) error {
	dirPathTable := gfile.Join(in.Path, in.TablePath)
	if !in.GenTable {
		if gfile.Exists(dirPathTable) {
			in.genItems.AppendDirPath(dirPathTable)
		}
		return nil
	}
	in.genItems.AppendDirPath(dirPathTable)
	for i, tableName := range in.TableNames {
		if err := generateTableSingle(ctx, generateTableSingleInput{
			CGenDaoInternalInput: in,
			TableName:            tableName,
			NewTableName:         in.NewTableNames[i],
			DirPathTable:         dirPathTable,
		}); err != nil {
			return err
		}
	}
	return nil
}

// generateTableSingleInput is the input parameter for generateTableSingle.
type generateTableSingleInput struct {
	CGenDaoInternalInput
	// TableName specifies the table name of the table.
	TableName string
	// NewTableName specifies the prefix-stripped or custom edited name of the table.
	NewTableName string
	DirPathTable string
}

// generateTableSingle generates the field metadata file for a single table.
func generateTableSingle(ctx context.Context, in generateTableSingleInput) error {
	tableNameSnakeCase := gstr.CaseSnake(in.NewTableName)
	fileName := gstr.Trim(tableNameSnakeCase, "-_.")
	if len(fileName) > 5 && fileName[len(fileName)-5:] == "_test" {
		// Add suffix to avoid the table name which contains "_test",
		// which would make the go file a testing file.
		fileName += "_table"
	}
	path := filepath.FromSlash(gfile.Join(in.DirPathTable, fileName+".go"))
	in.genItems.AppendGeneratedFilePath(path)
	if !in.OverwriteDao && gfile.Exists(path) {
		return nil
	}
	tplContent, err := loadTemplate(in.TplDaoTablePath, consts.TemplateGenTableContent)
	if err != nil {
		return err
	}
	tplView.ClearAssigns()
	tplView.Assigns(gview.Params{
		tplVarGroupName:          in.Group,
		tplVarTableName:          in.TableName,
		tplVarTableNameCamelCase: formatFieldName(in.NewTableName, FieldNameCaseCamel),
		tplVarPackageName:        filepath.Base(in.TablePath),
		tplVarTableFields:        generateTableFields(in.tableFields[in.TableName]),
	})
	content, err := tplView.ParseContent(ctx, tplContent)
	if err != nil {
		return fmt.Errorf("render table metadata template for %q: %w", in.TableName, err)
	}
	return writeGeneratedSource(path, content)
}

// generateTableFields generates and returns the field definition content for specified table.
func generateTableFields(fields map[string]*gdb.TableField) string {
	var buf bytes.Buffer
	fieldNames := make([]string, 0, len(fields))
	for fieldName := range fields {
		fieldNames = append(fieldNames, fieldName)
	}
	sort.Slice(fieldNames, func(i, j int) bool {
		return fields[fieldNames[i]].Index < fields[fieldNames[j]].Index // asc
	})
	for index, fieldName := range fieldNames {
		field := fields[fieldName]
		buf.WriteString("    " + strconv.Quote(field.Name) + ": {\n")
		buf.WriteString("        Index:   " + gconv.String(field.Index) + ",\n")
		buf.WriteString("        Name:    " + strconv.Quote(field.Name) + ",\n")
		buf.WriteString("        Type:    " + strconv.Quote(field.Type) + ",\n")
		buf.WriteString("        Null:    " + gconv.String(field.Null) + ",\n")
		buf.WriteString("        Key:     " + strconv.Quote(field.Key) + ",\n")
		buf.WriteString("        Default: " + generateDefaultValue(field.Default) + ",\n")
		buf.WriteString("        Extra:   " + strconv.Quote(field.Extra) + ",\n")
		buf.WriteString("        Comment: " + strconv.Quote(field.Comment) + ",\n")
		buf.WriteString("    },")
		if index != len(fieldNames)-1 {
			buf.WriteString("\n")
		}
	}
	return buf.String()
}

// generateDefaultValue generates and returns the default value definition for specified field.
func generateDefaultValue(value interface{}) string {
	if value == nil {
		return "nil"
	}
	switch v := value.(type) {
	case string:
		return strconv.Quote(v)
	default:
		return gconv.String(v)
	}
}
