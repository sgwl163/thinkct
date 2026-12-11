// Copyright GoFrame gf Author(https://goframe.org). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

package gendao

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/gview"
	"github.com/gogf/gf/v2/text/gregex"
	"github.com/gogf/gf/v2/text/gstr"

	"hotgo/internal/library/hggen/internal/consts"
)

func generateDo(ctx context.Context, in CGenDaoInternalInput) error {
	var dirPathDo = filepath.FromSlash(gfile.Join(in.Path, in.DoPath))
	in.genItems.AppendDirPath(dirPathDo)
	in.NoJsonTag = true
	in.DescriptionTag = false
	in.NoModelComment = false
	for i, tableName := range in.TableNames {
		newTableName := in.NewTableNames[i]
		doFilePath := gfile.Join(dirPathDo, gstr.CaseSnake(newTableName)+".go")
		structName := formatFieldName(newTableName, FieldNameCaseCamel)
		structDefinition, _, err := generateStructDefinition(ctx, generateStructDefinitionInput{
			CGenDaoInternalInput: in,
			TableName:            tableName,
			StructName:           structName,
			FieldMap:             in.tableFields[tableName],
			IsDo:                 true,
		})
		if err != nil {
			return err
		}
		// replace all types to any.
		structDefinition, _ = gregex.ReplaceStringFuncMatch(
			"([A-Z]\\w*?)\\s+([\\w\\*\\.]+?)\\s+(//)",
			structDefinition,
			func(match []string) string {
				// If the type is already a pointer/slice/map, it does nothing.
				if !gstr.HasPrefix(match[2], "*") && !gstr.HasPrefix(match[2], "[]") && !gstr.HasPrefix(match[2], "map") {
					return fmt.Sprintf(`%s any %s`, match[1], match[3])
				}
				return match[0]
			},
		)
		modelContent, err := generateDoContent(ctx, in, tableName, structName, structDefinition)
		if err != nil {
			return err
		}
		in.genItems.AppendGeneratedFilePath(doFilePath)
		if err := writeGeneratedSource(doFilePath, modelContent); err != nil {
			return err
		}
	}
	return nil
}

func generateDoContent(
	ctx context.Context, in CGenDaoInternalInput, tableName, tableNameCamelCase, structDefine string,
) (string, error) {
	packageImports, err := getImportPartContent(ctx, structDefine, true, nil)
	if err != nil {
		return "", fmt.Errorf("prepare DO imports for %q: %w", tableName, err)
	}
	tplContent, err := loadTemplate(in.TplDaoDoPath, consts.TemplateGenDaoDoContent)
	if err != nil {
		return "", err
	}
	tplView.ClearAssigns()
	tplView.Assigns(gview.Params{
		tplVarTableName:          tableName,
		tplVarPackageImports:     packageImports,
		tplVarTableNameCamelCase: tableNameCamelCase,
		tplVarStructDefine:       structDefine,
		tplVarPackageName:        filepath.Base(in.DoPath),
	})
	assignDefaultVar(tplView, in)
	doContent, err := tplView.ParseContent(ctx, tplContent)
	if err != nil {
		return "", fmt.Errorf("render DO template for %q: %w", tableName, err)
	}
	return doContent, nil
}
