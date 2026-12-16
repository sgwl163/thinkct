package site

import (
	"context"

	apiSite "hotgo/addons/webSearch/api/admin/site"
	"hotgo/addons/webSearch/model/input/sysin"
	"hotgo/addons/webSearch/service"
)

var Site = cSite{}

type cSite struct{}

func (c *cSite) Preview(ctx context.Context, req *apiSite.PreviewReq) (*apiSite.PreviewRes, error) {
	result, err := service.SysSearch().Search(ctx, &req.SearchInp)
	if err != nil {
		return nil, err
	}
	return &apiSite.PreviewRes{SearchModel: result}, nil
}

func (c *cSite) List(ctx context.Context, req *apiSite.ListReq) (*apiSite.ListRes, error) {
	list, total, err := service.SysSite().List(ctx, &req.SiteListInp)
	if err != nil {
		return nil, err
	}
	if list == nil {
		list = []*sysin.SiteModel{}
	}
	res := &apiSite.ListRes{List: list}
	res.PageRes.Pack(&req.PageReq, total)
	return res, nil
}
func (c *cSite) Edit(ctx context.Context, req *apiSite.EditReq) (*apiSite.EditRes, error) {
	if err := service.SysSite().Edit(ctx, &req.SiteEditInp); err != nil {
		return nil, err
	}
	return &apiSite.EditRes{}, nil
}
func (c *cSite) Delete(ctx context.Context, req *apiSite.DeleteReq) (*apiSite.DeleteRes, error) {
	if err := service.SysSite().Delete(ctx, &req.SiteDeleteInp); err != nil {
		return nil, err
	}
	return &apiSite.DeleteRes{}, nil
}
func (c *cSite) AccessCheck(ctx context.Context, req *apiSite.AccessCheckReq) (*apiSite.AccessCheckRes, error) {
	result, err := service.SysSite().AccessCheck(ctx, &req.SiteAccessCheckInp)
	if err != nil {
		return nil, err
	}
	return &apiSite.AccessCheckRes{SiteAccessCheckModel: result}, nil
}
func (c *cSite) Crawl(ctx context.Context, req *apiSite.CrawlReq) (*apiSite.CrawlRes, error) {
	id, err := service.SysSite().StartCrawl(ctx, &req.SiteCrawlInp)
	if err != nil {
		return nil, err
	}
	return &apiSite.CrawlRes{JobID: id}, nil
}
