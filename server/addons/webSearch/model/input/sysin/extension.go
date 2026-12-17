package sysin

import (
	"context"
	"math"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"hotgo/addons/webSearch/consts"
	"hotgo/addons/webSearch/extensionhtml"
	sysconsts "hotgo/internal/consts"
	"hotgo/internal/library/dict"
	"hotgo/internal/model/input/form"
)

type ExtensionListInp struct {
	form.PageReq
	Keyword   string `json:"keyword"`
	Status    int    `json:"status"`
	Audience  string `json:"audience"`
	MatchMode string `json:"matchMode"`
}

type ExtensionViewInp struct {
	ID int64 `json:"id" v:"required|min:1#扩展ID不能为空|扩展ID无效"`
}

type ExtensionEditInp struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	Audience       string `json:"audience"`
	MatchMode      string `json:"matchMode"`
	Keywords       string `json:"keywords"`
	Position       int    `json:"position"`
	Content        string `json:"content"`
	SidebarContent string `json:"sidebarContent"`
	Sort           int    `json:"sort"`
	Status         int    `json:"status"`
}

type ExtensionDeleteInp struct {
	IDs []int64 `json:"ids"`
}

type ExtensionStatusInp struct {
	ID     int64 `json:"id"`
	Status int   `json:"status"`
}

type ExtensionPreviewInp struct {
	Query    string            `json:"query"`
	Page     int               `json:"page"`
	PageSize int               `json:"pageSize"`
	Device   string            `json:"device"`
	Rule     *ExtensionEditInp `json:"rule,omitempty"`
}

type ExtensionModel struct {
	ID             int64       `json:"id"`
	Name           string      `json:"name"`
	Audience       string      `json:"audience"`
	MatchMode      string      `json:"matchMode"`
	Keywords       string      `json:"keywords"`
	Position       int         `json:"position"`
	Content        string      `json:"content"`
	SidebarContent string      `json:"sidebarContent"`
	Sort           int         `json:"sort"`
	Status         int         `json:"status"`
	CreatedAt      *gtime.Time `json:"createdAt,omitempty"`
	UpdatedAt      *gtime.Time `json:"updatedAt,omitempty"`
}

type ExtensionListModel struct {
	ID                int64       `json:"id"`
	Name              string      `json:"name"`
	Audience          string      `json:"audience"`
	MatchMode         string      `json:"matchMode"`
	Keywords          string      `json:"keywords"`
	Position          int         `json:"position"`
	HasContent        bool        `json:"hasContent"`
	HasSidebarContent bool        `json:"hasSidebarContent"`
	Sort              int         `json:"sort"`
	Status            int         `json:"status"`
	CreatedAt         *gtime.Time `json:"createdAt,omitempty"`
	UpdatedAt         *gtime.Time `json:"updatedAt,omitempty"`
}

type SearchExtension struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Audience       string `json:"audience"`
	Position       int    `json:"position"`
	Content        string `json:"content"`
	SidebarContent string `json:"sidebarContent"`
}

type ExtensionPreviewModel struct {
	Extensions   []SearchExtension `json:"extensions"`
	MatchedCount int               `json:"matchedCount"`
}

func (in *ExtensionEditInp) Filter(_ context.Context) error {
	in.Name = strings.TrimSpace(in.Name)
	in.Keywords = strings.TrimSpace(in.Keywords)
	if in.ID < 0 {
		return gerror.New("扩展ID无效")
	}
	if in.Name == "" || utf8.RuneCountInString(in.Name) > 100 {
		return gerror.New("扩展名称不能为空且不能超过100个字符")
	}
	if !dict.HasOptionKey(consts.ExtensionAudienceOptions, in.Audience) {
		return gerror.New("扩展受众不正确")
	}
	if !dict.HasOptionKey(consts.ExtensionMatchModeOptions, in.MatchMode) {
		return gerror.New("扩展匹配模式不正确")
	}
	if in.Keywords == "" || utf8.RuneCountInString(in.Keywords) > 1000 {
		return gerror.New("关键词不能为空且不能超过1000个字符")
	}
	if in.Position < 1 || in.Position > 10 {
		return gerror.New("扩展展示位置必须在1到10之间")
	}
	if in.Sort < 0 || in.Sort > math.MaxInt32 {
		return gerror.New("扩展排序必须在0到2147483647之间")
	}
	if !validExtensionStatus(in.Status) {
		return gerror.New("扩展状态不正确")
	}
	if in.MatchMode == consts.ExtensionRegex {
		if _, err := regexp.Compile(in.Keywords); err != nil {
			return gerror.New("正则表达式语法不正确")
		}
	} else {
		for _, keyword := range strings.Split(in.Keywords, "|") {
			if strings.TrimSpace(keyword) == "" {
				return gerror.New("关键词列表不能包含空项")
			}
		}
	}
	// 保存和草稿预览校验同一份清洗后的模板，避免保存无内容或膨胀超限的规则。
	content, sidebar, err := extensionhtml.RenderPair(in.Content, in.SidebarContent, "")
	if err != nil {
		return err
	}
	if content == "" && sidebar == "" {
		return gerror.New("扩展正文和侧栏过滤后均为空，请填写普通文本、基础 HTML、HTTP/HTTPS iframe 或旧版 object/embed 模板")
	}
	in.Content, in.SidebarContent = content, sidebar
	return nil
}

func (in *ExtensionDeleteInp) Filter(_ context.Context) error {
	if len(in.IDs) == 0 || len(in.IDs) > 100 {
		return gerror.New("请选择1到100个搜索扩展")
	}
	for _, id := range in.IDs {
		if id <= 0 {
			return gerror.New("扩展ID无效")
		}
	}
	return nil
}

func (in *ExtensionPreviewInp) Filter(ctx context.Context) error {
	search := SearchInp{Query: in.Query, Page: in.Page, PageSize: in.PageSize, Device: in.Device}
	if err := search.Filter(ctx); err != nil {
		return err
	}
	in.Query, in.Page, in.PageSize, in.Device = search.Query, search.Page, search.PageSize, search.Device
	if in.Rule != nil {
		in.Rule.ID = 0
		in.Rule.Status = sysconsts.StatusEnabled
		if err := in.Rule.Filter(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (in *ExtensionStatusInp) Filter(_ context.Context) error {
	if in.ID <= 0 || !validExtensionStatus(in.Status) {
		return gerror.New("扩展ID或状态不正确")
	}
	return nil
}

func (in *ExtensionListInp) Filter(_ context.Context) error {
	if in.Page == 0 {
		in.Page = 1
	}
	if in.PerPage == 0 {
		in.PerPage = 10
	}
	if in.Page < 1 || in.PerPage < 1 || in.PerPage > 200 {
		return gerror.New("页码或每页数量不正确")
	}
	in.Keyword = strings.TrimSpace(in.Keyword)
	if utf8.RuneCountInString(in.Keyword) > 1000 {
		return gerror.New("筛选词不能超过1000个字符")
	}
	if in.Status != 0 && !validExtensionStatus(in.Status) {
		return gerror.New("扩展状态不正确")
	}
	if in.Audience != "" && !dict.HasOptionKey(consts.ExtensionAudienceOptions, in.Audience) {
		return gerror.New("扩展受众不正确")
	}
	if in.MatchMode != "" && !dict.HasOptionKey(consts.ExtensionMatchModeOptions, in.MatchMode) {
		return gerror.New("扩展匹配模式不正确")
	}
	return nil
}

func (in *ExtensionViewInp) Filter(_ context.Context) error {
	if in.ID <= 0 {
		return gerror.New("扩展ID无效")
	}
	return nil
}

func validExtensionStatus(status int) bool {
	return status == sysconsts.StatusEnabled || status == sysconsts.StatusDisable
}
