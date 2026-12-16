package ads

import (
	"encoding/json"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/model/input/sysin"
)

type Response struct{ Map g.Map }

func (r Response) MarshalJSON() ([]byte, error) { return json.Marshal(r.Map) }

type AdOverviewListReq struct {
	g.Meta `path:"/ads/overview/list" method:"get" tags:"广告推广" summary:"overview/list"`
	sysin.AdInput
}
type AdApplicationsListReq struct {
	g.Meta `path:"/ads/applications/list" method:"get" tags:"广告推广" summary:"applications/list"`
	sysin.AdInput
}
type AdApplicationsViewReq struct {
	g.Meta `path:"/ads/applications/view" method:"get" tags:"广告推广" summary:"applications/view"`
	sysin.AdInput
}
type AdApplicationsContactReq struct {
	g.Meta `path:"/ads/applications/contact" method:"get" tags:"广告推广" summary:"applications/contact"`
	sysin.AdInput
}
type AdAdvertisersListReq struct {
	g.Meta `path:"/ads/advertisers/list" method:"get" tags:"广告推广" summary:"advertisers/list"`
	sysin.AdInput
}
type AdAdvertisersViewReq struct {
	g.Meta `path:"/ads/advertisers/view" method:"get" tags:"广告推广" summary:"advertisers/view"`
	sysin.AdInput
}
type AdAdvertisersEditReq struct {
	g.Meta `path:"/ads/advertisers/edit" method:"post" tags:"广告推广" summary:"advertisers/edit"`
	sysin.AdInput
}
type AdAdvertisersStatusReq struct {
	g.Meta `path:"/ads/advertisers/status" method:"post" tags:"广告推广" summary:"advertisers/status"`
	sysin.AdInput
}
type AdCampaignsListReq struct {
	g.Meta `path:"/ads/campaigns/list" method:"get" tags:"广告推广" summary:"campaigns/list"`
	sysin.AdInput
}
type AdCampaignsViewReq struct {
	g.Meta `path:"/ads/campaigns/view" method:"get" tags:"广告推广" summary:"campaigns/view"`
	sysin.AdInput
}
type AdCampaignsEditReq struct {
	g.Meta `path:"/ads/campaigns/edit" method:"post" tags:"广告推广" summary:"campaigns/edit"`
	sysin.AdInput
}
type AdCampaignsPreviewReq struct {
	g.Meta `path:"/ads/campaigns/preview" method:"get" tags:"广告推广" summary:"campaigns/preview"`
	sysin.AdInput
}
type AdCampaignsExplainReq struct {
	g.Meta `path:"/ads/campaigns/explain" method:"get" tags:"广告推广" summary:"campaigns/explain"`
	sysin.AdInput
}
type AdKeywordsListReq struct {
	g.Meta `path:"/ads/keywords/list" method:"get" tags:"广告推广" summary:"keywords/list"`
	sysin.AdInput
}
type AdKeywordsEditReq struct {
	g.Meta `path:"/ads/keywords/edit" method:"post" tags:"广告推广" summary:"keywords/edit"`
	sysin.AdInput
}
type AdKeywordsDeleteReq struct {
	g.Meta `path:"/ads/keywords/delete" method:"post" tags:"广告推广" summary:"keywords/delete"`
	sysin.AdInput
}
type AdReportsListReq struct {
	g.Meta `path:"/ads/reports/list" method:"get" tags:"广告推广" summary:"reports/list"`
	sysin.AdInput
}
type AdSettingsListReq struct {
	g.Meta `path:"/ads/settings/list" method:"get" tags:"广告推广" summary:"settings/list"`
	sysin.AdInput
}
type AdSettingsUpdateReq struct {
	g.Meta `path:"/ads/settings/update" method:"post" tags:"广告推广" summary:"settings/update"`
	sysin.AdInput
}
type AdApplicationsClaimReq struct {
	g.Meta `path:"/ads/applications/claim" method:"post" tags:"广告推广" summary:"applications/claim"`
	sysin.AdInput
}
type AdApplicationsFollowReq struct {
	g.Meta `path:"/ads/applications/follow" method:"post" tags:"广告推广" summary:"applications/follow"`
	sysin.AdInput
}
type AdApplicationsCloseReq struct {
	g.Meta `path:"/ads/applications/close" method:"post" tags:"广告推广" summary:"applications/close"`
	sysin.AdInput
}
type AdApplicationsClearReq struct {
	g.Meta `path:"/ads/applications/clear" method:"post" tags:"广告推广" summary:"applications/clear"`
	sysin.AdInput
}
type AdApplicationsConvertReq struct {
	g.Meta `path:"/ads/applications/convert" method:"post" tags:"广告推广" summary:"applications/convert"`
	sysin.AdInput
}
type AdCampaignsCopyReq struct {
	g.Meta `path:"/ads/campaigns/copy" method:"post" tags:"广告推广" summary:"campaigns/copy"`
	sysin.AdInput
}
type AdCampaignsSubmitReq struct {
	g.Meta `path:"/ads/campaigns/submit" method:"post" tags:"广告推广" summary:"campaigns/submit"`
	sysin.AdInput
}
type AdCampaignsApproveReq struct {
	g.Meta `path:"/ads/campaigns/approve" method:"post" tags:"广告推广" summary:"campaigns/approve"`
	sysin.AdInput
}
type AdCampaignsRejectReq struct {
	g.Meta `path:"/ads/campaigns/reject" method:"post" tags:"广告推广" summary:"campaigns/reject"`
	sysin.AdInput
}
type AdCampaignsPauseReq struct {
	g.Meta `path:"/ads/campaigns/pause" method:"post" tags:"广告推广" summary:"campaigns/pause"`
	sysin.AdInput
}
type AdCampaignsResumeReq struct {
	g.Meta `path:"/ads/campaigns/resume" method:"post" tags:"广告推广" summary:"campaigns/resume"`
	sysin.AdInput
}
type AdCampaignsArchiveReq struct {
	g.Meta `path:"/ads/campaigns/archive" method:"post" tags:"广告推广" summary:"campaigns/archive"`
	sysin.AdInput
}
