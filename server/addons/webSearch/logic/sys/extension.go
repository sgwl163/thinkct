package sys

import (
	"context"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/consts"
	"hotgo/addons/webSearch/extensionhtml"
	"hotgo/addons/webSearch/global"
	"hotgo/addons/webSearch/model/input/sysin"
	"hotgo/addons/webSearch/service"
	sysconsts "hotgo/internal/consts"
	"hotgo/internal/dao"
)

const (
	extensionTable    = "hg_websearch_extension"
	extensionID       = "id"
	extensionName     = "name"
	extensionAudience = "audience"
	extensionMode     = "match_mode"
	extensionKeywords = "keywords"
	extensionPosition = "position"
	extensionContent  = "content"
	extensionSidebar  = "sidebar_content"
	extensionSort     = "sort"
	extensionStatus   = "status"
	extensionCreated  = "created_at"
	extensionUpdated  = "updated_at"

	extensionMeta = extensionID + "," + extensionName + "," + extensionAudience + "," + extensionMode + "," +
		extensionKeywords + "," + extensionPosition + "," + extensionSort + "," + extensionStatus
	extensionFields           = extensionMeta + "," + extensionContent + "," + extensionSidebar
	extensionTimes            = extensionCreated + "," + extensionUpdated
	extensionTimeout          = 300 * time.Millisecond
	maxExtensionResponseBytes = 1 << 20
)

type sSysExtension struct{}

func init() { service.RegisterSysExtension(&sSysExtension{}) }

func (s *sSysExtension) List(ctx context.Context, in *sysin.ExtensionListInp) ([]*sysin.ExtensionListModel, int, error) {
	if in == nil {
		return nil, 0, gerror.New("扩展列表参数不能为空")
	}
	if err := in.Filter(ctx); err != nil {
		return nil, 0, err
	}
	mod := g.DB().Model(extensionTable).Ctx(ctx)
	if in.Keyword != "" {
		like := "%" + in.Keyword + "%"
		mod = mod.Where("("+extensionName+" LIKE ? OR "+extensionKeywords+" LIKE ?)", like, like)
	}
	if in.Status != 0 {
		mod = mod.Where(extensionStatus, in.Status)
	}
	if in.Audience != "" {
		mod = mod.Where(extensionAudience, in.Audience)
	}
	if in.MatchMode != "" {
		mod = mod.Where(extensionMode, in.MatchMode)
	}
	// 列表只查询模板是否有内容，避免分页时加载全部 HTML。
	const fields = extensionMeta + "," + extensionTimes +
		",TRIM(" + extensionContent + ") <> '' AS has_content,TRIM(" + extensionSidebar + ") <> '' AS has_sidebar_content"
	var total int
	var rows []*sysin.ExtensionListModel
	err := mod.Fields(gdb.Raw(fields)).OrderAsc(extensionSort).OrderAsc(extensionID).
		Page(in.Page, in.PerPage).ScanAndCount(&rows, &total, false)
	if err != nil {
		return nil, 0, gerror.Wrap(err, "读取搜索扩展列表失败")
	}
	return rows, total, nil
}

func (s *sSysExtension) View(ctx context.Context, in *sysin.ExtensionViewInp) (*sysin.ExtensionModel, error) {
	if in == nil {
		return nil, gerror.New("扩展详情参数不能为空")
	}
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}
	var row *sysin.ExtensionModel
	err := g.DB().Model(extensionTable).Ctx(ctx).Where(extensionID, in.ID).
		Fields(extensionFields + "," + extensionTimes).Scan(&row)
	if err != nil {
		return nil, gerror.Wrap(err, "读取搜索扩展失败")
	}
	if row == nil {
		return nil, gerror.New("搜索扩展不存在")
	}
	row.Content, row.SidebarContent, err = extensionhtml.RenderPair(row.Content, row.SidebarContent, "")
	if err != nil {
		return nil, err
	}
	return row, nil
}

func (s *sSysExtension) Edit(ctx context.Context, in *sysin.ExtensionEditInp) error {
	if in == nil {
		return gerror.New("扩展参数不能为空")
	}
	if err := in.Filter(ctx); err != nil {
		return err
	}
	data := g.Map{
		extensionName: in.Name, extensionAudience: in.Audience, extensionMode: in.MatchMode,
		extensionKeywords: in.Keywords, extensionPosition: in.Position, extensionSort: in.Sort,
		extensionContent: in.Content, extensionSidebar: in.SidebarContent, extensionStatus: in.Status,
	}
	if in.ID > 0 {
		return updateExtension(ctx, in.ID, data)
	}
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 与插件配置保存共用安装行锁，在同一事务内串行统计和新增，禁用规则也占用名额。
		cols := dao.SysAddonsInstall.Columns()
		install, err := tx.Model(dao.SysAddonsInstall.Table()).Where(cols.Name, global.GetSkeleton().Name).
			Fields(cols.Id).LockUpdate().One()
		if err != nil {
			return gerror.Wrap(err, "锁定搜索插件配置失败")
		}
		if len(install) == 0 {
			return gerror.New("请先安装搜索插件")
		}
		count, err := tx.Model(extensionTable).Count()
		if err != nil {
			return gerror.Wrap(err, "统计搜索扩展失败")
		}
		if count >= consts.ExtensionLimit {
			return gerror.Newf("搜索扩展最多允许%d条，请先删除不需要的规则", consts.ExtensionLimit)
		}
		if _, err := tx.Model(extensionTable).Data(data).Insert(); err != nil {
			return gerror.Wrap(err, "新增搜索扩展失败")
		}
		return nil
	})
}

func updateExtension(ctx context.Context, id int64, data g.Map) error {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 未修改任何字段时 MySQL 也会返回 0 行，先锁定记录再判断是否存在。
		row, err := tx.Model(extensionTable).Where(extensionID, id).Fields(extensionID).LockUpdate().One()
		if err != nil {
			return gerror.Wrap(err, "读取搜索扩展失败")
		}
		if len(row) == 0 {
			return gerror.New("搜索扩展不存在")
		}
		if _, err := tx.Model(extensionTable).Where(extensionID, id).Data(data).Update(); err != nil {
			return gerror.Wrap(err, "更新搜索扩展失败")
		}
		return nil
	})
}

func (s *sSysExtension) Delete(ctx context.Context, in *sysin.ExtensionDeleteInp) error {
	if in == nil {
		return gerror.New("删除扩展参数不能为空")
	}
	if err := in.Filter(ctx); err != nil {
		return err
	}
	if _, err := g.DB().Model(extensionTable).Ctx(ctx).WhereIn(extensionID, in.IDs).Delete(); err != nil {
		return gerror.Wrap(err, "删除搜索扩展失败")
	}
	return nil
}

func (s *sSysExtension) Status(ctx context.Context, in *sysin.ExtensionStatusInp) error {
	if in == nil {
		return gerror.New("扩展状态参数不能为空")
	}
	if err := in.Filter(ctx); err != nil {
		return err
	}
	return updateExtension(ctx, in.ID, g.Map{extensionStatus: in.Status})
}

func (s *sSysExtension) Match(ctx context.Context, in *sysin.SearchInp) ([]sysin.SearchExtension, error) {
	if in == nil {
		return nil, gerror.New("扩展匹配参数不能为空")
	}
	search := *in
	if err := search.Filter(ctx); err != nil {
		return nil, err
	}
	if search.Page != 1 {
		return []sysin.SearchExtension{}, nil
	}
	ctx, cancel := context.WithTimeout(ctx, extensionTimeout)
	defer cancel()
	var rows []sysin.ExtensionModel
	// 多读一条检测手工导入的超限数据，避免静默截断。
	err := g.DB().Model(extensionTable).Ctx(ctx).Fields(extensionFields).
		Where(extensionStatus, sysconsts.StatusEnabled).Limit(consts.ExtensionLimit + 1).Scan(&rows)
	if err != nil {
		return nil, gerror.Wrap(err, "读取搜索扩展规则失败")
	}
	return matchExtensions(ctx, rows, &search)
}

func (s *sSysExtension) Preview(ctx context.Context, in *sysin.ExtensionPreviewInp) (*sysin.ExtensionPreviewModel, error) {
	if in == nil {
		return nil, gerror.New("扩展预览参数不能为空")
	}
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}
	_, blocked, err := searchTermSettings(ctx)
	if err != nil {
		return nil, err
	}
	if err := checkSearchQuery(in.Query, blocked); err != nil {
		return nil, err
	}
	search := &sysin.SearchInp{Query: in.Query, Page: in.Page, PageSize: in.PageSize, Device: in.Device}
	var extensions []sysin.SearchExtension
	if rule := in.Rule; rule != nil {
		rows := []sysin.ExtensionModel{{
			Name: rule.Name, Audience: rule.Audience, MatchMode: rule.MatchMode, Keywords: rule.Keywords,
			Position: rule.Position, Content: rule.Content, SidebarContent: rule.SidebarContent, Status: rule.Status,
		}}
		extensions, err = matchExtensions(ctx, rows, search)
	} else {
		extensions, err = s.Match(ctx, search)
	}
	if err != nil {
		return nil, err
	}
	return &sysin.ExtensionPreviewModel{Extensions: extensions, MatchedCount: len(extensions)}, nil
}

// 精确与包含模式不区分大小写，正则模式遵循 Go RE2 及其内联标记。
func extensionMatches(rule sysin.ExtensionModel, query, device string) bool {
	if rule.Status != sysconsts.StatusEnabled || rule.Position < 1 || rule.Position > 10 ||
		(rule.Audience != consts.ExtensionAll && rule.Audience != device) ||
		strings.TrimSpace(rule.Keywords) == "" || utf8.RuneCountInString(rule.Keywords) > 1000 {
		return false
	}
	query = strings.TrimSpace(query)
	switch rule.MatchMode {
	case consts.ExtensionExact, consts.ExtensionContains:
		query = strings.ToLower(query)
		for word := range strings.SplitSeq(rule.Keywords, "|") {
			word = strings.ToLower(strings.TrimSpace(word))
			if word == "" {
				continue
			}
			if query == word || (rule.MatchMode == consts.ExtensionContains && strings.Contains(query, word)) {
				return true
			}
		}
	case consts.ExtensionRegex:
		re, err := regexp.Compile(rule.Keywords)
		return err == nil && re.MatchString(query)
	}
	return false
}

func matchExtensions(ctx context.Context, rows []sysin.ExtensionModel, in *sysin.SearchInp) ([]sysin.SearchExtension, error) {
	out := []sysin.SearchExtension{}
	if in.Page != 1 {
		return out, nil
	}
	if len(rows) > consts.ExtensionLimit {
		return nil, gerror.New("搜索扩展超出规则上限，请清理后重试")
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Sort == rows[j].Sort {
			return rows[i].ID < rows[j].ID
		}
		return rows[i].Sort < rows[j].Sort
	})
	renderedBytes := 0
	for _, rule := range rows {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if !extensionMatches(rule, in.Query, in.Device) {
			continue
		}
		content, sidebar, err := extensionhtml.RenderPair(rule.Content, rule.SidebarContent, in.Query)
		if err != nil {
			g.Log().Warningf(ctx, "webSearch 跳过无效扩展 id=%d err=%v", rule.ID, err)
			continue
		}
		if content == "" && sidebar == "" {
			continue
		}
		renderedBytes += len(content) + len(sidebar)
		if renderedBytes > maxExtensionResponseBytes {
			return nil, gerror.New("搜索扩展渲染总量超过1 MiB，请精简模板")
		}
		out = append(out, sysin.SearchExtension{
			ID: strconv.FormatInt(rule.ID, 10), Name: rule.Name, Audience: rule.Audience,
			Position: rule.Position, Content: content, SidebarContent: sidebar,
		})
	}
	return out, ctx.Err()
}
