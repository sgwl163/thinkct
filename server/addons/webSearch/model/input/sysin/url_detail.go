package sysin

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"hotgo/internal/model/input/form"
)

type URLDetailInp struct {
	form.PageReq
	ID int64 `json:"id" v:"required|min:1#抓取记录ID不能为空|抓取记录ID无效" dc:"抓取队列记录ID"`
}

func (in *URLDetailInp) Filter(_ context.Context) error {
	if in == nil || in.ID <= 0 {
		return gerror.New("抓取记录ID无效")
	}
	if in.Page < 1 {
		in.Page = 1
	}
	if in.PerPage < 1 {
		in.PerPage = 10
	}
	if in.PerPage > 100 {
		in.PerPage = 100
	}
	return nil
}

type URLDetailModel struct {
	Record   *URLCrawlRecord   `json:"record" dc:"选中的抓取记录"`
	Document *URLIndexDocument `json:"document" dc:"同站点和请求地址的当前索引，可能来自其他任务或不存在"`
	History  URLHistoryModel   `json:"history" dc:"同站点同请求地址在其他任务中的队列记录"`
}

type URLHistoryModel struct {
	form.PageRes
	List []URLCrawlRecord `json:"list"`
}

type URLCrawlRecord struct {
	ID         int64       `json:"id"`
	SiteID     int64       `json:"siteId" orm:"site_id"`
	SiteName   string      `json:"siteName" orm:"site_name"`
	SiteStatus int         `json:"siteStatus" orm:"site_status"`
	JobID      int64       `json:"jobId" orm:"job_id"`
	JobStatus  string      `json:"jobStatus" orm:"job_status"`
	URL        string      `json:"url"`
	Depth      int         `json:"depth"`
	Status     int         `json:"status"`
	Attempts   int         `json:"attempts"`
	LastError  string      `json:"lastError" orm:"last_error"`
	CreatedAt  *gtime.Time `json:"createdAt" orm:"created_at"`
	UpdatedAt  *gtime.Time `json:"updatedAt" orm:"updated_at"`
}

type URLIndexDocument struct {
	ID          int64       `json:"id"`
	URL         string      `json:"url"`
	Title       string      `json:"title"`
	Snippet     string      `json:"snippet"`
	Language    string      `json:"language"`
	PublishedAt *gtime.Time `json:"publishedAt" orm:"published_at"`
	FetchedAt   *gtime.Time `json:"fetchedAt" orm:"fetched_at"`
	Content     string      `json:"content" dc:"提取的纯文本"`
	ImageURL    string      `json:"imageUrl" orm:"image_url"`
}
