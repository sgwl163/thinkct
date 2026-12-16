package ads

import (
	"context"
	"hotgo/addons/webSearch/api/admin/ads"
	"hotgo/addons/webSearch/service"
)

type controller struct{}

var Ads = new(controller)

func (*controller) AdOverviewList(ctx context.Context, req *ads.AdOverviewListReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "overview/list", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdApplicationsList(ctx context.Context, req *ads.AdApplicationsListReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "applications/list", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdApplicationsView(ctx context.Context, req *ads.AdApplicationsViewReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "applications/view", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdApplicationsContact(ctx context.Context, req *ads.AdApplicationsContactReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "applications/contact", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdAdvertisersList(ctx context.Context, req *ads.AdAdvertisersListReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "advertisers/list", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdAdvertisersView(ctx context.Context, req *ads.AdAdvertisersViewReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "advertisers/view", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdAdvertisersEdit(ctx context.Context, req *ads.AdAdvertisersEditReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "advertisers/edit", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdAdvertisersStatus(ctx context.Context, req *ads.AdAdvertisersStatusReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "advertisers/status", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdCampaignsList(ctx context.Context, req *ads.AdCampaignsListReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "campaigns/list", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdCampaignsView(ctx context.Context, req *ads.AdCampaignsViewReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "campaigns/view", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdCampaignsEdit(ctx context.Context, req *ads.AdCampaignsEditReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "campaigns/edit", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdCampaignsPreview(ctx context.Context, req *ads.AdCampaignsPreviewReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "campaigns/preview", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdCampaignsExplain(ctx context.Context, req *ads.AdCampaignsExplainReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "campaigns/explain", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdKeywordsList(ctx context.Context, req *ads.AdKeywordsListReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "keywords/list", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdKeywordsEdit(ctx context.Context, req *ads.AdKeywordsEditReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "keywords/edit", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdKeywordsDelete(ctx context.Context, req *ads.AdKeywordsDeleteReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "keywords/delete", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdReportsList(ctx context.Context, req *ads.AdReportsListReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "reports/list", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdSettingsList(ctx context.Context, req *ads.AdSettingsListReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "settings/list", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdSettingsUpdate(ctx context.Context, req *ads.AdSettingsUpdateReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "settings/update", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdApplicationsClaim(ctx context.Context, req *ads.AdApplicationsClaimReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "applications/claim", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdApplicationsFollow(ctx context.Context, req *ads.AdApplicationsFollowReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "applications/follow", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdApplicationsClose(ctx context.Context, req *ads.AdApplicationsCloseReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "applications/close", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdApplicationsClear(ctx context.Context, req *ads.AdApplicationsClearReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "applications/clear", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdApplicationsConvert(ctx context.Context, req *ads.AdApplicationsConvertReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "applications/convert", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdCampaignsCopy(ctx context.Context, req *ads.AdCampaignsCopyReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "campaigns/copy", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdCampaignsSubmit(ctx context.Context, req *ads.AdCampaignsSubmitReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "campaigns/submit", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdCampaignsApprove(ctx context.Context, req *ads.AdCampaignsApproveReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "campaigns/approve", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdCampaignsReject(ctx context.Context, req *ads.AdCampaignsRejectReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "campaigns/reject", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdCampaignsPause(ctx context.Context, req *ads.AdCampaignsPauseReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "campaigns/pause", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdCampaignsResume(ctx context.Context, req *ads.AdCampaignsResumeReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "campaigns/resume", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
func (*controller) AdCampaignsArchive(ctx context.Context, req *ads.AdCampaignsArchiveReq) (*ads.Response, error) {
	data, err := service.SysAds().Admin(ctx, "campaigns/archive", &req.AdInput)
	res := ads.Response{Map: data}
	return &res, err
}
