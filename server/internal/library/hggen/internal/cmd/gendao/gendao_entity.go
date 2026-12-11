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
	"github.com/gogf/gf/v2/text/gstr"

	"hotgo/internal/library/hggen/internal/consts"
)

func generateEntity(ctx context.Context, in CGenDaoInternalInput) error {
	var dirPathEntity = gfile.Join(in.Path, in.EntityPath)
	in.genItems.AppendDirPath(dirPathEntity)
	for i, tableName := range in.TableNames {
		newTableName := in.NewTableNames[i]
		entityFilePath := filepath.FromSlash(gfile.Join(dirPathEntity, gstr.CaseSnake(newTableName)+".go"))
		structName := formatFieldName(newTableName, FieldNameCaseCamel)
		structDefinition, appendImports, err := generateStructDefinition(ctx, generateStructDefinitionInput{
			CGenDaoInternalInput: in,
			TableName:            tableName,
			StructName:           structName,
			FieldMap:             in.tableFields[tableName],
		})
		if err != nil {
			return err
		}
		entityContent, err := generateEntityContent(ctx, in, newTableName, structName, structDefinition, appendImports)
		if err != nil {
			return err
		}
		in.genItems.AppendGeneratedFilePath(entityFilePath)
		if err := writeGeneratedSource(entityFilePath, entityContent); err != nil {
			return err
		}
	}
	return nil
}

func generateEntityContent(
	ctx context.Context, in CGenDaoInternalInput, tableName, tableNameCamelCase, structDefine string, appendImports []string,
) (string, error) {
	tplContent, err := loadTemplate(in.TplDaoEntityPath, consts.TemplateGenDaoEntityContent)
	if err != nil {
		return "", err
	}
	packageImports, err := getImportPartContent(ctx, structDefine, false, appendImports)
	if err != nil {
		return "", fmt.Errorf("prepare entity imports for %q: %w", tableName, err)
	}
	tplView.ClearAssigns()
	tplView.Assigns(gview.Params{
		tplVarTableName:          tableName,
		tplVarPackageImports:     packageImports,
		tplVarTableNameCamelCase: tableNameCamelCase,
		tplVarStructDefine:       structDefine,
		tplVarPackageName:        filepath.Base(in.EntityPath),
	})
	assignDefaultVar(tplView, in)
	entityContent, err := tplView.ParseContent(ctx, tplContent)
	if err != nil {
		return "", fmt.Errorf("render entity template for %q: %w", tableName, err)
	}
	return entityContent, nil
}
