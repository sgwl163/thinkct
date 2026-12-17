package document

import (
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/model/input/sysin"
	"hotgo/internal/model/input/form"
)

type ListReq struct {
	g.Meta `path:"/document/list" method:"get" tags:"已收录内容" summary:"已收录内容列表"`
	sysin.DocumentListInp
}

type ListRes struct {
	form.PageRes
	List []*sysin.DocumentListModel `json:"list"`
}

type ViewReq struct {
	g.Meta `path:"/document/view" method:"get" tags:"已收录内容" summary:"查看已收录内容详情"`
	sysin.DocumentIDInp
}
type ViewRes struct{ *sysin.DocumentDetailModel }

type EditReq struct {
	g.Meta `path:"/document/edit" method:"post" tags:"已收录内容" summary:"新增或编辑已收录内容"`
	sysin.DocumentEditInp
}
type EditRes struct{}

type DeleteReq struct {
	g.Meta `path:"/document/delete" method:"post" tags:"已收录内容" summary:"删除已收录内容"`
	sysin.DocumentIDInp
}
type DeleteRes struct{}

type StatusReq struct {
	g.Meta `path:"/document/status" method:"post" tags:"已收录内容" summary:"恢复或停用已收录内容"`
	sysin.DocumentStatusInp
}
type StatusRes struct{}
