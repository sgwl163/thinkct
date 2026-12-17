package api

import (
	"context"
	"regexp"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/api/api/index"
	"hotgo/addons/webSearch/consts"
	"hotgo/addons/webSearch/service"
)

var mobileUserAgent = regexp.MustCompile(`(?i)(android|iphone|ipod|windows phone|iemobile|mobile|tablet|ipad|kindle|silk|playbook)`)

func deviceFromUserAgent(userAgent string) string {
	userAgent = strings.TrimSpace(userAgent)
	if userAgent != "" && mobileUserAgent.MatchString(userAgent) {
		return consts.ExtensionMobile
	}
	return consts.ExtensionDesktop
}

func (c *cIndex) Search(ctx context.Context, req *index.SearchReq) (*index.SearchRes, error) {
	if req == nil {
		return nil, gerror.New("搜索参数不能为空")
	}
	// 请求体的 device 可伪造；公开接口始终依据请求头覆盖。
	userAgent := ""
	if request := g.RequestFromCtx(ctx); request != nil {
		userAgent = request.GetHeader("User-Agent")
	}
	req.Device = deviceFromUserAgent(userAgent)
	data, err := service.SysSearch().PublicSearch(ctx, &req.SearchInp)
	if err != nil {
		return nil, err
	}
	return &index.SearchRes{SearchModel: data}, nil
}

func (c *cIndex) Images(ctx context.Context, req *index.ImagesReq) (*index.ImagesRes, error) {
	if req == nil {
		return nil, gerror.New("搜索参数不能为空")
	}
	data, err := service.SysSearch().Images(ctx, &req.SearchInp)
	if err != nil {
		return nil, err
	}
	return &index.ImagesRes{ImageSearchModel: data}, nil
}

func (c *cIndex) GetHotTerms(ctx context.Context, _ *index.GetHotTermsReq) (*index.GetHotTermsRes, error) {
	terms, err := service.SysSearch().HotTerms(ctx)
	if err != nil {
		return nil, err
	}
	if terms == nil {
		terms = []string{}
	}
	return &index.GetHotTermsRes{HotTerms: terms}, nil
}

func (c *cIndex) Click(ctx context.Context, req *index.ClickReq) (*index.ClickRes, error) {
	if err := service.SysSearch().Click(ctx, &req.ClickInp); err != nil {
		return nil, err
	}
	return &index.ClickRes{}, nil
}
