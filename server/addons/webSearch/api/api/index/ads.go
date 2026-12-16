package index

import (
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/model/input/sysin"
)

type AdInfoReq struct {
	g.Meta `path:"/ads/info" method:"get" tags:"广告推广" summary:"info"`
}
type AdInfoRes struct{ *sysin.AdInfo }

type AdApplyReq struct {
	g.Meta `path:"/ads/apply" method:"post" tags:"广告推广" summary:"apply"`
	sysin.AdApplication
}
type AdApplyRes struct{ *sysin.AdReceipt }

type AdEventReq struct {
	g.Meta `path:"/ads/event" method:"post" tags:"广告推广" summary:"event"`
	sysin.AdEvent
}
type AdEventRes struct{}
