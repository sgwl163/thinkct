// Copyright GoFrame gf Author(https://goframe.org). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

package gendao

import (
	"fmt"

	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/text/gstr"
)

func doClear(items *CGenDaoInternalGenItems) error {
	var allGeneratedFilePaths = make([]string, 0)
	for _, item := range items.Items {
		allGeneratedFilePaths = append(allGeneratedFilePaths, item.GeneratedFilePaths...)
	}
	for i, v := range allGeneratedFilePaths {
		allGeneratedFilePaths[i] = gfile.RealPath(v)
	}
	for _, item := range items.Items {
		if !item.Clear {
			continue
		}
		if err := doClearItem(item, allGeneratedFilePaths); err != nil {
			return err
		}
	}
	return nil
}

func doClearItem(item CGenDaoInternalGenItem, allGeneratedFilePaths []string) error {
	var generatedFilePaths = make([]string, 0)
	for _, dirPath := range item.StorageDirPaths {
		filePaths, err := gfile.ScanDirFile(dirPath, "*.go", true)
		if err != nil {
			return fmt.Errorf("scan generated files in %q: %w", dirPath, err)
		}
		generatedFilePaths = append(generatedFilePaths, filePaths...)
	}
	for _, filePath := range generatedFilePaths {
		if !gstr.InArray(allGeneratedFilePaths, filePath) {
			if err := gfile.RemoveFile(filePath); err != nil {
				return fmt.Errorf("remove generated file %q: %w", filePath, err)
			}
		}
	}
	return nil
}
