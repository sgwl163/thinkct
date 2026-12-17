package consts

import (
	"hotgo/internal/library/dict"
	"hotgo/internal/model"
)

const (
	DocumentIndexed         = 1
	DocumentDisabled        = 2
	DocumentPendingDeletion = 3
)

var DocumentStatusOptions = []*model.Option{
	dict.GenSuccessOption(DocumentIndexed, "已索引"),
	dict.GenWarningOption(DocumentDisabled, "停用"),
	dict.GenErrorOption(DocumentPendingDeletion, "待删除"),
}

func init() {
	dict.RegisterEnums("WebSearchDocumentStatus", "搜索文档状态", DocumentStatusOptions)
}
