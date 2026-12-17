package sys

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/model/input/sysin"
	"hotgo/internal/library/dict"
	"hotgo/internal/model"
)

func init() {
	dict.RegisterEnums("WebSearchFrontierStatus", "网页搜索抓取记录状态", []*model.Option{
		dict.GenDefaultOption(frontierPending, "待处理"),
		dict.GenInfoOption(frontierLeased, "抓取中"),
		dict.GenSuccessOption(frontierDone, "抓取完成"),
		dict.GenWarningOption(frontierExcluded, "已排除或终止"),
		dict.GenWarningOption(frontierRetry, "等待重试"),
	})
	dict.RegisterEnums("WebSearchJobStatus", "网页搜索抓取任务状态", []*model.Option{
		dict.GenDefaultOption("queued", "排队中"),
		dict.GenInfoOption("running", "执行中"),
		dict.GenSuccessOption("completed", "已完成"),
		dict.GenWarningOption("completed_with_errors", "已完成（有失败）"),
		dict.GenErrorOption("failed", "失败"),
		dict.GenDefaultOption("cancelled", "已取消"),
	})
}

func (s *sSysJob) URLDetail(ctx context.Context, in *sysin.URLDetailInp) (*sysin.URLDetailModel, error) {
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}
	var result sysin.URLDetailModel
	const recordFields = "f.id,f.site_id,f.job_id,f.url,f.depth,f.status,f.attempts,f.last_error,f.created_at,f.updated_at,j.status AS job_status,s.name AS site_name,s.status AS site_status"
	records := g.DB().Model(frontierTable).As("f").Ctx(ctx).
		LeftJoin(jobTable+" j", "j.id=f.job_id AND j.site_id=f.site_id").
		LeftJoin(siteTable+" s", "s.id=f.site_id AND s.deleted_at IS NULL")
	if err := records.Clone().Fields(recordFields).Where("f.id", in.ID).Scan(&result.Record); err != nil {
		return nil, gerror.Wrap(err, "读取 URL 抓取记录失败")
	}
	if result.Record == nil {
		return nil, gerror.New("URL 抓取记录不存在")
	}

	// 只按请求地址的二进制哈希匹配。重定向或 canonical 目标没有保存在队列中。
	if result.Record.SiteStatus == 1 {
		err := g.DB().Model(frontierTable).As("f").Ctx(ctx).
			InnerJoin(documentTable+" d", "d.site_id=f.site_id AND d.url_hash=f.url_hash").
			LeftJoin(documentContentTable+" c", "c.document_id=d.id").
			LeftJoin(documentImageTable+" i", "i.document_id=d.id AND i.sort=0").
			Where("f.id", in.ID).Where("d.status", 1).
			Fields("d.id,d.url,d.title,d.snippet,d.language,d.published_at,d.fetched_at,c.content,i.image_url").
			Scan(&result.Document)
		if err != nil {
			return nil, gerror.Wrap(err, "读取 URL 当前索引失败")
		}
	}

	history := records.InnerJoin(frontierTable+" src", "src.site_id=f.site_id AND src.url_hash=f.url_hash AND src.job_id<>f.job_id").
		Where("src.id", in.ID)
	total, err := history.Clone().Count()
	if err != nil {
		return nil, gerror.Wrap(err, "统计 URL 跨任务记录失败")
	}
	result.History.Pack(&in.PageReq, total)
	result.History.List = []sysin.URLCrawlRecord{}
	if in.Page <= result.History.PageCount {
		if err = history.Fields(recordFields).OrderDesc("f.id").Page(in.Page, in.PerPage).Scan(&result.History.List); err != nil {
			return nil, gerror.Wrap(err, "读取 URL 跨任务记录失败")
		}
	}
	return &result, nil
}
