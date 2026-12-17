package extension

import (
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/model/input/sysin"
	"hotgo/internal/model/input/form"
)

type ListReq struct {
	g.Meta `path:"/extension/list" method:"get" tags:"扩展管理" summary:"获取搜索扩展列表"`
	sysin.ExtensionListInp
}
type ListRes struct {
	form.PageRes
	List []*sysin.ExtensionListModel `json:"list"`
}

type ViewReq struct {
	g.Meta `path:"/extension/view" method:"get" tags:"扩展管理" summary:"获取搜索扩展详情"`
	sysin.ExtensionViewInp
}
type ViewRes struct{ *sysin.ExtensionModel }

type EditReq struct {
	g.Meta `path:"/extension/edit" method:"post" tags:"扩展管理" summary:"新增或修改搜索扩展"`
	sysin.ExtensionEditInp
}
type EditRes struct{}

type DeleteReq struct {
	g.Meta `path:"/extension/delete" method:"post" tags:"扩展管理" summary:"删除搜索扩展"`
	sysin.ExtensionDeleteInp
}
type DeleteRes struct{}

type StatusReq struct {
	g.Meta `path:"/extension/status" method:"post" tags:"扩展管理" summary:"启用或禁用搜索扩展"`
	sysin.ExtensionStatusInp
}
type StatusRes struct{}

type PreviewReq struct {
	g.Meta `path:"/extension/preview" method:"post" tags:"扩展管理" summary:"预览搜索扩展匹配结果"`
	sysin.ExtensionPreviewInp
}
type PreviewRes struct{ *sysin.ExtensionPreviewModel }
