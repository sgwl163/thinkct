package official

import (
	"encoding/json"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/model/input/sysin"
)

type Response struct{ Data g.Map }

func (r Response) MarshalJSON() ([]byte, error) { return json.Marshal(r.Data) }

type ListReq struct {
	g.Meta `path:"/official/list" method:"get" tags:"官网认证" summary:"官网认证列表"`
	sysin.OfficialInput
}
type ViewReq struct {
	g.Meta `path:"/official/view" method:"get" tags:"官网认证" summary:"官网认证详情"`
	sysin.OfficialInput
}
type SubmitReq struct {
	g.Meta `path:"/official/submit" method:"post" tags:"官网认证" summary:"直接认证官网"`
	sysin.OfficialInput
}
type ApproveReq struct {
	g.Meta `path:"/official/approve" method:"post" tags:"官网认证" summary:"官网认证通过"`
	sysin.OfficialInput
}
type RejectReq struct {
	g.Meta `path:"/official/reject" method:"post" tags:"官网认证" summary:"官网认证驳回"`
	sysin.OfficialInput
}
type RevokeReq struct {
	g.Meta `path:"/official/revoke" method:"post" tags:"官网认证" summary:"官网认证撤销"`
	sysin.OfficialInput
}
type RenewReq struct {
	g.Meta `path:"/official/renew" method:"post" tags:"官网认证" summary:"官网认证续期"`
	sysin.OfficialInput
}
