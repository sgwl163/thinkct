package sysin

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"hotgo/addons/webSearch/consts"
	"hotgo/internal/model/input/form"
)

type DocumentListInp struct {
	form.PageReq
	SiteID  int64  `json:"siteId"`
	Keyword string `json:"keyword"`
	Status  int    `json:"status"`
}

func (in *DocumentListInp) Filter(_ context.Context) error {
	if in.Page < 1 {
		in.Page = 1
	}
	if in.PerPage < 1 {
		in.PerPage = 10
	}
	if in.PerPage > 100 || in.Page > 100000 {
		return gerror.New("页码或每页数量不正确")
	}
	if in.SiteID < 0 {
		return gerror.New("站点 ID 无效")
	}
	in.Keyword = strings.TrimSpace(in.Keyword)
	if utf8.RuneCountInString(in.Keyword) > 200 {
		return gerror.New("搜索内容不能超过200个字符")
	}
	if in.Status != 0 && !isEditableDocumentStatus(in.Status) && in.Status != consts.DocumentPendingDeletion {
		return gerror.New("收录状态不正确")
	}
	return nil
}

type DocumentListModel struct {
	ID          int64       `json:"id"`
	SiteID      int64       `json:"siteId" orm:"site_id"`
	URL         string      `json:"url"`
	Title       string      `json:"title"`
	Snippet     string      `json:"snippet"`
	Language    string      `json:"language"`
	PublishedAt *gtime.Time `json:"publishedAt" orm:"published_at"`
	FetchedAt   *gtime.Time `json:"fetchedAt" orm:"fetched_at"`
	Status      int         `json:"status"`
}

type DocumentIDInp struct {
	ID int64 `json:"id"`
}

func (in *DocumentIDInp) Filter(_ context.Context) error {
	if in.ID <= 0 {
		return gerror.New("文档 ID 无效")
	}
	return nil
}

type DocumentEditInp struct {
	ID          int64       `json:"id"`
	SiteID      int64       `json:"siteId"`
	URL         string      `json:"url"`
	Title       string      `json:"title"`
	Snippet     string      `json:"snippet"`
	Language    string      `json:"language"`
	PublishedAt *gtime.Time `json:"publishedAt"`
	Content     string      `json:"content"`
	Status      int         `json:"status,omitempty" dc:"新增时设置初始状态；已有文档通过状态接口停用或恢复"`
}

func (in *DocumentEditInp) Filter(_ context.Context) error {
	in.URL = strings.TrimSpace(in.URL)
	in.Title = strings.TrimSpace(in.Title)
	in.Snippet = strings.TrimSpace(in.Snippet)
	in.Language = strings.TrimSpace(in.Language)
	if in.ID < 0 || in.SiteID <= 0 {
		return gerror.New("文档或站点 ID 无效")
	}
	if in.URL == "" || len(in.URL) > 2048 {
		return gerror.New("文档 URL 不能为空且不能超过2048字节")
	}
	if in.Title == "" || utf8.RuneCountInString(in.Title) > 500 {
		return gerror.New("文档标题不能为空且不能超过500个字符")
	}
	if utf8.RuneCountInString(in.Snippet) > 1000 || utf8.RuneCountInString(in.Language) > 20 {
		return gerror.New("文档摘要或语言长度超出限制")
	}
	if strings.TrimSpace(in.Content) == "" || utf8.RuneCountInString(in.Content) > 100000 {
		return gerror.New("文档正文不能为空且不能超过100000个字符")
	}
	if in.ID == 0 && !isEditableDocumentStatus(in.Status) {
		return gerror.New("文档状态不正确")
	}
	if in.ID > 0 && in.Status != 0 {
		return gerror.New("请通过状态操作停用或恢复已有文档")
	}
	return nil
}

type DocumentStatusInp struct {
	ID     int64 `json:"id"`
	Status int   `json:"status"`
}

func (in *DocumentStatusInp) Filter(ctx context.Context) error {
	if err := (&DocumentIDInp{ID: in.ID}).Filter(ctx); err != nil {
		return err
	}
	if !isEditableDocumentStatus(in.Status) {
		return gerror.New("文档状态不正确")
	}
	return nil
}

func isEditableDocumentStatus(status int) bool {
	return status == consts.DocumentIndexed || status == consts.DocumentDisabled
}

type DocumentDetailModel struct {
	DocumentListModel
	Content string `json:"content"`
}
