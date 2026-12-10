package site

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/library/contexts"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/sitein"
	"hotgo/internal/model/input/webin"
	"hotgo/internal/service"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
)

type sApiSite struct{}

func NewApiSite() *sApiSite {
	return &sApiSite{}
}

func init() {
	service.RegisterApiSite(NewApiSite())
}

// normalizeImages converts legacy comma-separated values and JSON arrays into image URLs.
func normalizeImages(images string) []string {
	images = strings.TrimSpace(images)
	if images == "" {
		return []string{}
	}

	var imageList []string
	if strings.HasPrefix(images, "[") && json.Unmarshal([]byte(images), &imageList) == nil {
		result := make([]string, 0, len(imageList))
		for _, image := range imageList {
			if image = strings.TrimSpace(image); image != "" {
				result = append(result, image)
			}
		}
		return result
	}

	imageList = strings.Split(images, ",")
	result := make([]string, 0, len(imageList))
	for _, image := range imageList {
		if image = strings.TrimSpace(image); image != "" {
			result = append(result, image)
		}
	}
	return result
}

// optimizeImage returns the configured cover image or the first image in the gallery.
func optimizeImage(image, images string) string {
	if imageList := normalizeImages(image); len(imageList) > 0 {
		return imageList[0]
	}
	if imageList := normalizeImages(images); len(imageList) > 0 {
		return imageList[0]
	}
	return ""
}

// normalizeImageFields standardizes image fields for the site API response.
func normalizeImageFields(image *string, images *string) {
	imageList := normalizeImages(*images)
	*images = strings.Join(imageList, ",")
	*image = optimizeImage(*image, *images)
}

// formatChannelUrl 格式化栏目URL
func formatChannelUrl(ch *webin.ChannelMetadata) {
	if ch != nil && ch.Url == "" && ch.Diyname != "" {
		ch.Url = "/" + ch.Diyname
	}
}

// formatArticleUrl 格式化文章URL
func formatArticleUrl(article *entity.WebArticle, ch *webin.ChannelMetadata) {
	if article != nil && article.Url == "" && ch != nil && ch.Diyname != "" {
		article.Url = "/" + ch.Diyname + "/" + gconv.String(article.Id)
	}
}

// formatProductUrl 格式化产品URL
func formatProductUrl(product *entity.ShopProduct, ch *webin.ChannelMetadata) {
	if product != nil && product.Url == "" && ch != nil && ch.Diyname != "" {
		product.Url = "/" + ch.Diyname + "/" + gconv.String(product.Id)
	}
}

// getChannelIds returns the root and its enabled descendants, stopping at disabled branches.
func getChannelIds(ctx context.Context, root uint) ([]uint, error) {
	cols := dao.WebChannel.Columns()
	ids := []uint{root}
	seen := map[uint]bool{root: true}
	for frontier := ids; len(frontier) > 0; {
		children, err := dao.WebChannel.Ctx(ctx).WhereIn(cols.Pid, frontier).Where(cols.Status, consts.StatusEnabled).Array(cols.Id)
		if err != nil {
			return nil, err
		}
		frontier = nil
		for _, child := range children {
			id := child.Uint()
			if !seen[id] {
				seen[id] = true
				frontier = append(frontier, id)
			}
		}
		ids = append(ids, frontier...)
	}
	return ids, nil
}

// resolveChannelIds resolves channel IDs or diyname values, falling back to defaults.
func resolveChannelIds(ctx context.Context, value string, defaults []int) []int {
	if value == "" {
		return defaults
	}

	idStrings := gstr.SplitAndTrim(value, ",")
	if len(idStrings) == 0 {
		return defaults
	}

	ids := make([]int, 0, len(idStrings))
	for _, idStr := range idStrings {
		if gstr.IsNumeric(idStr) {
			ids = append(ids, gconv.Int(idStr))
			continue
		}

		var channelId int
		_ = dao.WebChannel.Ctx(ctx).FieldsEx(dao.WebChannel.Columns().Content).Where("diyname", idStr).Where("status", 1).Fields("id").Scan(&channelId)
		if channelId > 0 {
			ids = append(ids, channelId)
		}
	}
	return ids
}

// filterContentByChannelIds matches content assigned to a primary or secondary channel.
func filterContentByChannelIds(m *gdb.Model, channelIdColumn, channelIdsColumn string, channelIds []uint) *gdb.Model {
	if len(channelIds) == 0 {
		return m.Where("1 = 0")
	}

	conditions := make([]string, 0, len(channelIds)*2)
	args := make([]interface{}, 0, len(channelIds)*2)
	for _, channelId := range channelIds {
		conditions = append(conditions,
			fmt.Sprintf("%s = ?", channelIdColumn),
			fmt.Sprintf("FIND_IN_SET(?, %s) > 0", channelIdsColumn),
		)
		args = append(args, channelId, channelId)
	}
	return m.Where("("+strings.Join(conditions, " OR ")+")", args...)
}

func getContentChannelMap(ctx context.Context, contentChannelIds []uint) map[uint]*webin.ChannelMetadata {
	channelMap := make(map[uint]*webin.ChannelMetadata, len(contentChannelIds))
	if len(contentChannelIds) == 0 {
		return channelMap
	}

	cols := dao.WebChannel.Columns()
	var channels []*webin.ChannelMetadata
	_ = dao.WebChannel.Ctx(ctx).Fields(cols.Id, cols.Diyname).WhereIn(cols.Id, contentChannelIds).Where(cols.Status, consts.StatusEnabled).Scan(&channels)
	for _, channel := range channels {
		channelMap[channel.Id] = channel
	}
	return channelMap
}

func getBreadcrumb(ctx context.Context, channel *webin.ChannelMetadata) []*webin.ChannelMetadata {
	breadcrumb := make([]*webin.ChannelMetadata, 0)
	for current := channel; current != nil; {
		breadcrumb = append([]*webin.ChannelMetadata{current}, breadcrumb...)
		if current.Pid == 0 {
			break
		}

		var parent *webin.ChannelMetadata
		_ = dao.WebChannel.Ctx(ctx).FieldsEx(dao.WebChannel.Columns().Content).Where("id", current.Pid).Where("status", 1).Scan(&parent)
		if parent != nil {
			formatChannelUrl(parent)
		}
		current = parent
	}
	return breadcrumb
}

func getRelatedChannels(ctx context.Context, pid uint) []*webin.ChannelMetadata {
	var relatedList []*webin.ChannelMetadata
	_ = dao.WebChannel.Ctx(ctx).FieldsEx(dao.WebChannel.Columns().Content).Where("pid", pid).Where("status", 1).Order("weigh desc, id asc").Scan(&relatedList)
	if relatedList == nil {
		return make([]*webin.ChannelMetadata, 0)
	}
	for _, channel := range relatedList {
		formatChannelUrl(channel)
	}
	return relatedList
}

func formatArticle(article *entity.WebArticle, channelMap map[uint]*webin.ChannelMetadata, fallbackChannel *webin.ChannelMetadata) {
	if article == nil {
		return
	}
	normalizeImageFields(&article.Image, &article.Images)
	channel := channelMap[article.ChannelId]
	if channel == nil || channel.Diyname == "" {
		channel = fallbackChannel
	}
	formatArticleUrl(article, channel)
}

func formatArticles(articles []*entity.WebArticle, channelMap map[uint]*webin.ChannelMetadata, fallbackChannel *webin.ChannelMetadata) {
	for _, article := range articles {
		formatArticle(article, channelMap, fallbackChannel)
	}
}

type articleAuthorStats struct {
	ArticleCount int `json:"articleCount"`
	ViewCount    int `json:"viewCount"`
}

func (s *sApiSite) loadArticleAuthor(ctx context.Context, article *entity.WebArticle) (*sitein.ContentAuthor, error) {
	if article == nil {
		return nil, nil
	}

	if article.UserId > 0 {
		var user *entity.User
		cols := dao.User.Columns()
		if err := dao.User.Ctx(ctx).Fields(cols.Id, cols.Username, cols.Nickname, cols.Avatar, cols.Motto).WherePri(article.UserId).Scan(&user); err != nil {
			return nil, gerror.Wrap(err, "获取文章作者信息失败，请稍后重试")
		}
		if user != nil {
			stats, err := s.loadArticleAuthorStats(ctx, dao.WebArticle.Columns().UserId, article.UserId)
			if err != nil {
				return nil, err
			}
			return &sitein.ContentAuthor{
				Id:           user.Id,
				Username:     user.Username,
				Nickname:     user.Nickname,
				Avatar:       user.Avatar,
				Motto:        user.Motto,
				ArticleCount: stats.ArticleCount,
				ViewCount:    stats.ViewCount,
			}, nil
		}
	}

	if article.AdminId == 0 {
		return nil, nil
	}
	var admin *entity.AdminMember
	cols := dao.AdminMember.Columns()
	if err := dao.AdminMember.Ctx(ctx).Fields(cols.Id, cols.Username, cols.RealName, cols.Avatar).WherePri(article.AdminId).Scan(&admin); err != nil {
		return nil, gerror.Wrap(err, "获取文章作者信息失败，请稍后重试")
	}
	if admin == nil {
		return nil, nil
	}
	stats, err := s.loadArticleAuthorStats(ctx, dao.WebArticle.Columns().AdminId, article.AdminId)
	if err != nil {
		return nil, err
	}
	return &sitein.ContentAuthor{
		Id:           uint(admin.Id),
		Username:     admin.Username,
		Nickname:     admin.RealName,
		Avatar:       admin.Avatar,
		IsAdmin:      true,
		ArticleCount: stats.ArticleCount,
		ViewCount:    stats.ViewCount,
	}, nil
}

func (s *sApiSite) loadArticleAuthorStats(ctx context.Context, authorColumn string, authorID interface{}) (stats articleAuthorStats, err error) {
	cols := dao.WebArticle.Columns()
	err = dao.WebArticle.Ctx(ctx).
		Fields(fmt.Sprintf("COUNT(*) AS article_count, COALESCE(SUM(%s), 0) AS view_count", cols.Views)).
		Where(authorColumn, authorID).
		Where(cols.Status, 1).
		Scan(&stats)
	if err != nil {
		return stats, gerror.Wrap(err, "获取作者文章统计失败，请稍后重试")
	}
	return stats, nil
}

func formatProduct(product *entity.ShopProduct, channelMap map[uint]*webin.ChannelMetadata, fallbackChannel *webin.ChannelMetadata) {
	if product == nil {
		return
	}
	normalizeImageFields(&product.Image, &product.Images)
	channel := channelMap[product.ChannelId]
	if channel == nil || channel.Diyname == "" {
		channel = fallbackChannel
	}
	formatProductUrl(product, channel)
}

func formatProducts(products []*entity.ShopProduct, channelMap map[uint]*webin.ChannelMetadata, fallbackChannel *webin.ChannelMetadata) {
	for _, product := range products {
		formatProduct(product, channelMap, fallbackChannel)
	}
}

func getProductChannelIds(products []*entity.ShopProduct) []uint {
	channelIds := make([]uint, 0)
	channelIdSet := make(map[uint]struct{})
	for _, product := range products {
		if _, exists := channelIdSet[product.ChannelId]; !exists {
			channelIds = append(channelIds, product.ChannelId)
			channelIdSet[product.ChannelId] = struct{}{}
		}
	}
	return channelIds
}

func getArticleChannelIds(articles []*entity.WebArticle) []uint {
	channelIds := make([]uint, 0)
	channelIdSet := make(map[uint]struct{})
	for _, article := range articles {
		if _, exists := channelIdSet[article.ChannelId]; !exists {
			channelIds = append(channelIds, article.ChannelId)
			channelIdSet[article.ChannelId] = struct{}{}
		}
	}
	return channelIds
}

// Index 获取首页数据
func (s *sApiSite) Index(ctx context.Context, in sitein.IndexInp) (res *sitein.IndexModel, err error) {
	res = new(sitein.IndexModel)

	// 1. 获取网站基础配置与站点设置
	basicConfig, _ := service.SysConfig().GetBasic(ctx)
	siteConfig, _ := service.SysConfig().GetSite(ctx)

	siteMap := make(map[string]interface{})

	if basicConfig != nil {
		siteMap["sitelogo"] = basicConfig.Logo
		siteMap["siteFavicon"] = basicConfig.Favicon
		siteMap["siteDomain"] = basicConfig.Domain
		siteMap["siteSystemOpen"] = basicConfig.SystemOpen
		siteMap["siteCloseText"] = basicConfig.CloseText
	}

	if siteConfig != nil {
		siteMap["siteName"] = siteConfig.SiteName
		siteMap["siteTitle"] = siteConfig.SiteTitle
		siteMap["siteKeywords"] = siteConfig.SiteKeywords
		siteMap["siteDescription"] = siteConfig.SiteDescription
		siteMap["siteCopyRight"] = siteConfig.SiteCopyRight
		siteMap["siteIcp"] = siteConfig.SiteIcp
		siteMap["sitePoliceRecord"] = siteConfig.PoliceRecord
		siteMap["siteemail"] = siteConfig.Email
		siteMap["sitephone"] = siteConfig.Phone
		siteMap["sitewechatQrCode"] = siteConfig.WechatQrCode
		siteMap["sitempQrCode"] = siteConfig.MpQrCode
	}

	res.SiteConfig = siteMap
	columns := dao.WebNavMenu.Columns()
	var menus []*entity.WebNavMenu
	if err = dao.WebNavMenu.Ctx(ctx).Where(columns.Status, consts.StatusEnabled).
		OrderAsc(columns.Sort).OrderAsc(columns.Id).Scan(&menus); err != nil {
		return nil, gerror.Wrap(err, "获取网站导航失败")
	}
	res.NavMenu = buildNavMenuTree(menus)

	return res, nil
}

// buildNavMenuTree 只遍历从根可达的启用节点，避免禁用父节点的子项被提升为顶级导航。
func buildNavMenuTree(menus []*entity.WebNavMenu) []*sitein.NavMenuItem {
	children := make(map[int64][]*entity.WebNavMenu)
	for _, menu := range menus {
		children[menu.Pid] = append(children[menu.Pid], menu)
	}
	visited := make(map[int64]bool)
	var build func(int64) []*sitein.NavMenuItem
	build = func(pid int64) []*sitein.NavMenuItem {
		items := make([]*sitein.NavMenuItem, 0, len(children[pid]))
		for _, menu := range children[pid] {
			if visited[menu.Id] {
				continue
			}
			visited[menu.Id] = true
			items = append(items, &sitein.NavMenuItem{
				Id: menu.Id, Name: menu.Name, Url: menu.Url,
				Image: menu.Image, ImageAlt: menu.ImageAlt, Children: build(menu.Id),
			})
		}
		return items
	}
	return build(0)
}

// Home 获取首页各个栏目的聚合数据
func (s *sApiSite) Home(ctx context.Context, in sitein.HomeInp) (res *sitein.HomeModel, err error) {
	res = new(sitein.HomeModel)

	// 处理参数
	productsChannelIdsArr := resolveChannelIds(ctx, in.ProductsChannelIds, []int{7, 8, 9, 10, 11}) // 默认产品分类
	productsLimit := 4                                                                             // 默认显示4条
	if in.ProductsLimit > 0 {
		productsLimit = in.ProductsLimit
	}

	casesChannelIdsArr := resolveChannelIds(ctx, in.CasesChannelIds, []int{16}) // 默认应用案例/经典案例栏目ID为16 (diyname: cases)
	casesLimit := 3
	if in.CasesLimit > 0 {
		casesLimit = in.CasesLimit
	}

	newsChannelIdsArr := resolveChannelIds(ctx, in.NewsChannelIds, []int{2}) // 默认新闻中心根栏目ID为2
	newsLimit := 3
	if in.NewsLimit > 0 {
		newsLimit = in.NewsLimit
	}

	// 1. 获取产品分类 (获取特定ID的栏目作为产品分类显示)
	var productsChannels []*webin.ChannelMetadata
	err = dao.WebChannel.Ctx(ctx).FieldsEx(dao.WebChannel.Columns().Content).Where("status", 1).WhereIn("id", productsChannelIdsArr).Order("weigh desc, id asc").Scan(&productsChannels)
	if err == nil && len(productsChannels) > 0 {
		res.ProductsChannels = make([]*sitein.ProductChannelModel, 0)
		for _, ch := range productsChannels {
			formatChannelUrl(ch)
			model := &sitein.ProductChannelModel{
				ChannelMetadata: ch,
				List:            make([]*entity.ShopProduct, 0),
			}
			channelIds, scopeErr := getChannelIds(ctx, ch.Id)
			if scopeErr != nil {
				return nil, gerror.Wrap(scopeErr, "获取首页子栏目失败")
			}

			// 查询该栏目及子栏目下的产品内容
			var chProducts []*entity.ShopProduct
			cols := dao.ShopProduct.Columns()
			err = dao.ShopProduct.Ctx(ctx).Where(cols.Status, "normal").WhereIn(cols.ChannelId, channelIds).
				OrderDesc(cols.CreateTime).OrderDesc(cols.Id).Limit(productsLimit).Scan(&chProducts)
			if err == nil && chProducts != nil {
				formatProducts(chProducts, getContentChannelMap(ctx, getProductChannelIds(chProducts)), ch)
				model.List = chProducts
			}
			res.ProductsChannels = append(res.ProductsChannels, model)
		}
	} else {
		res.ProductsChannels = make([]*sitein.ProductChannelModel, 0)
	}

	// 2. 获取经典案例 (查询特定栏目的文章)
	var casesChannels []*webin.ChannelMetadata
	err = dao.WebChannel.Ctx(ctx).FieldsEx(dao.WebChannel.Columns().Content).Where("status", 1).WhereIn("id", casesChannelIdsArr).Order("weigh desc, id asc").Scan(&casesChannels)
	if err == nil && len(casesChannels) > 0 {
		res.CasesChannels = make([]*sitein.ArticleChannelModel, 0)
		for _, ch := range casesChannels {
			formatChannelUrl(ch)
			model := &sitein.ArticleChannelModel{
				ChannelMetadata: ch,
				List:            make([]*entity.WebArticle, 0),
			}
			channelIds, scopeErr := getChannelIds(ctx, ch.Id)
			if scopeErr != nil {
				return nil, gerror.Wrap(scopeErr, "获取首页子栏目失败")
			}

			var chCases []*entity.WebArticle
			// 经典案例一般带有图片 (数据库字段为 images)
			cols := dao.WebArticle.Columns()
			err = dao.WebArticle.Ctx(ctx).Where(cols.Status, "normal").WhereIn(cols.ChannelId, channelIds).WhereNot(cols.Images, "").
				OrderDesc(cols.CreateTime).OrderDesc(cols.Id).Limit(casesLimit).Scan(&chCases)
			if err == nil && chCases != nil {
				formatArticles(chCases, getContentChannelMap(ctx, getArticleChannelIds(chCases)), ch)
				model.List = chCases
			}
			res.CasesChannels = append(res.CasesChannels, model)
		}
	} else {
		res.CasesChannels = make([]*sitein.ArticleChannelModel, 0)
	}

	// 3. 获取新闻中心 (查询特定栏目的文章)
	var newsChannels []*webin.ChannelMetadata
	err = dao.WebChannel.Ctx(ctx).FieldsEx(dao.WebChannel.Columns().Content).Where("status", 1).WhereIn("id", newsChannelIdsArr).Order("weigh desc, id asc").Scan(&newsChannels)
	if err == nil && len(newsChannels) > 0 {
		res.NewsChannels = make([]*sitein.ArticleChannelModel, 0)
		for _, ch := range newsChannels {
			formatChannelUrl(ch)
			model := &sitein.ArticleChannelModel{
				ChannelMetadata: ch,
				List:            make([]*entity.WebArticle, 0),
			}
			channelIds, scopeErr := getChannelIds(ctx, ch.Id)
			if scopeErr != nil {
				return nil, gerror.Wrap(scopeErr, "获取首页子栏目失败")
			}

			var chNews []*entity.WebArticle
			cols := dao.WebArticle.Columns()
			err = dao.WebArticle.Ctx(ctx).Where(cols.Status, "normal").WhereIn(cols.ChannelId, channelIds).
				OrderDesc(cols.CreateTime).OrderDesc(cols.Id).Limit(newsLimit).Scan(&chNews)
			if err == nil && chNews != nil {
				formatArticles(chNews, getContentChannelMap(ctx, getArticleChannelIds(chNews)), ch)
				model.List = chNews
			}
			res.NewsChannels = append(res.NewsChannels, model)
		}
	} else {
		res.NewsChannels = make([]*sitein.ArticleChannelModel, 0)
	}

	// 4. 获取友情链接 (hg_web_links，状态为 enable，按 weigh 倒序、id 正序)
	var links []*entity.WebLinks
	err = dao.WebLinks.Ctx(ctx).Where("status", "enable").Order("weigh desc, id asc").Scan(&links)
	if err == nil && links != nil {
		res.Links = links
	} else {
		res.Links = make([]*entity.WebLinks, 0)
	}

	columns := dao.WebCarousel.Columns()
	res.Carousels = make([]*sitein.CarouselItem, 0)
	if err = dao.WebCarousel.Ctx(ctx).Where(columns.Status, consts.StatusEnabled).
		OrderAsc(columns.Sort).OrderAsc(columns.Id).Scan(&res.Carousels); err != nil {
		return nil, gerror.Wrap(err, "获取首页轮播图失败")
	}

	return res, nil
}

func contentPage(page, limit, defaultLimit, total int) (int, int) {
	if limit <= 0 {
		limit = defaultLimit
	}
	limit = min(limit, consts.WebChannelMaxPageSize)
	lastPage := 1
	if total > 0 {
		lastPage = 1 + (total-1)/limit
	}
	return min(max(page, 1), lastPage), limit
}

// handleList counts first so even an out-of-range request returns the actual page.
func handleList(m *gdb.Model, page, limit, defaultLimit int, orderColumn, idColumn string, list interface{}) (total, actualPage, actualLimit int, err error) {
	total, err = m.Clone().Count()
	if err != nil {
		return
	}
	actualPage, actualLimit = contentPage(page, limit, defaultLimit, total)
	if total > 0 {
		err = m.Clone().Page(actualPage, actualLimit).OrderDesc(orderColumn).OrderDesc(idColumn).Scan(list)
	}
	return
}

// handleHotList 提取热门列表查询逻辑
func handleHotList(m *gdb.Model, viewsColumn, idColumn string, hotList interface{}) error {
	return m.Clone().OrderDesc(viewsColumn).OrderDesc(idColumn).Limit(5).Scan(hotList)
}

// findEnabledChannel resolves a path or navigation scope without reading single-page HTML.
func findEnabledChannel(ctx context.Context, value string) (channel *webin.ChannelMetadata, err error) {
	cols := dao.WebChannel.Columns()
	m := dao.WebChannel.Ctx(ctx).FieldsEx(cols.Content).Where(cols.Status, consts.StatusEnabled)
	if gstr.IsNumeric(value) {
		m = m.Where(cols.Id, value)
	} else {
		m = m.Where(cols.Diyname, value)
	}
	if err = m.Scan(&channel); err != nil {
		return nil, err
	}
	formatChannelUrl(channel)
	return channel, nil
}

// contentNavigation tries the requested list scope first, then the path channel.
// It checks the anchor with the same SQL predicate used for both the list and its neighbors.
func contentNavigation(ctx context.Context, m *gdb.Model, path *webin.ChannelMetadata, listChannel string, channelColumn, secondaryColumn, idColumn string, id uint) (*gdb.Model, *webin.ChannelMetadata, error) {
	var requested *webin.ChannelMetadata
	if value := strings.TrimSpace(listChannel); value != "" && value != path.Diyname && value != gconv.String(path.Id) {
		var err error
		requested, err = findEnabledChannel(ctx, value)
		if err != nil {
			return nil, nil, err
		}
	}
	for _, channel := range []*webin.ChannelMetadata{requested, path} {
		if channel == nil || channel.Model != path.Model || channel.Type == consts.WebChannelTypePage {
			continue
		}
		ids, err := getChannelIds(ctx, channel.Id)
		if err != nil {
			return nil, nil, err
		}
		scope := filterContentByChannelIds(m.Clone(), channelColumn, secondaryColumn, ids)
		matches, err := scope.Clone().Exist(idColumn, id)
		if err != nil {
			return nil, nil, err
		}
		if matches {
			return scope, channel, nil
		}
	}
	return nil, nil, nil
}

// neighborCondition matches rows on either side of the anchor in MySQL's descending order.
func neighborCondition(timeColumn, idColumn string, date *gvar.Var, id uint, previous bool) (string, []interface{}) {
	if date == nil || date.IsNil() {
		if previous {
			return fmt.Sprintf("(%s IS NOT NULL OR (%s IS NULL AND %s > ?))", timeColumn, timeColumn, idColumn), []interface{}{id}
		}
		return fmt.Sprintf("(%s IS NULL AND %s < ?)", timeColumn, idColumn), []interface{}{id}
	}
	if previous {
		return fmt.Sprintf("(%s > ? OR (%s = ? AND %s > ?))", timeColumn, timeColumn, idColumn), []interface{}{date.Uint64(), date.Uint64(), id}
	}
	return fmt.Sprintf("(%s < ? OR (%s = ? AND %s < ?) OR %s IS NULL)", timeColumn, timeColumn, idColumn, timeColumn), []interface{}{date.Uint64(), date.Uint64(), id}
}

func handlePrevNext(m *gdb.Model, timeColumn, idColumn string, date *gvar.Var, id uint, prev, next interface{}) error {
	condition, args := neighborCondition(timeColumn, idColumn, date, id, true)
	if err := m.Clone().Where(condition, args...).OrderAsc(timeColumn).OrderAsc(idColumn).Limit(1).Scan(prev); err != nil {
		return err
	}
	condition, args = neighborCondition(timeColumn, idColumn, date, id, false)
	return m.Clone().Where(condition, args...).OrderDesc(timeColumn).OrderDesc(idColumn).Limit(1).Scan(next)
}

// Channel 获取前台栏目列表与详情
func (s *sApiSite) Channel(ctx context.Context, in sitein.ChannelInp) (res *sitein.ChannelModel, err error) {
	res = &sitein.ChannelModel{Page: 0}

	// 如果传入了特定栏目ID或自定义名称，则获取该栏目信息及其关联模型的数据列表
	if in.Channel != "" {
		res.Channel, err = findEnabledChannel(ctx, in.Channel)
		if err != nil {
			return nil, err
		}

		// 若该栏目存在，根据它的模型(`model`)查询对应的列表
		if res.Channel != nil {
			res.Breadcrumb = getBreadcrumb(ctx, res.Channel)
			res.RelatedList = getRelatedChannels(ctx, res.Channel.Pid)
			if in.Page <= 0 {
				in.Page = 1
			}
			res.Page = in.Page

			if res.Channel.Type == consts.WebChannelTypePage {
				switch res.Channel.AllowVisitGroups {
				case "", "all":
				case "user":
					if contexts.GetUserId(ctx) <= 0 {
						return nil, gerror.New("请登录后访问该单页")
					}
				default:
					return nil, gerror.New("无权访问该单页")
				}
				page := new(sitein.ChannelPageContent)
				cols := dao.WebChannel.Columns()
				if err = dao.WebChannel.Ctx(ctx).Fields(cols.Content).WherePri(res.Channel.Id).Scan(page); err != nil && !errors.Is(err, sql.ErrNoRows) {
					return nil, gerror.Wrap(err, "读取单页内容失败")
				}
				res.PageContent = page
				return res, nil
			}

			defaultLimit := consts.WebChannelDefaultPageSize
			if res.Channel.Type == consts.WebChannelTypeList && res.Channel.ListPageSize > 0 && res.Channel.ListPageSize <= consts.WebChannelMaxPageSize {
				defaultLimit = res.Channel.ListPageSize
			}
			if res.Channel.Model != "article" && res.Channel.Model != "products" {
				res.Page, res.Limit = contentPage(in.Page, in.Limit, defaultLimit, 0)
				return res, nil
			}
			res.Channel.ListOrder = consts.WebChannelOrderCreate
			channelIds, scopeErr := getChannelIds(ctx, res.Channel.Id)
			if scopeErr != nil {
				return nil, gerror.Wrap(scopeErr, "读取子栏目失败")
			}
			if res.Channel.Model == "article" {
				cols := dao.WebArticle.Columns()
				m := filterContentByChannelIds(dao.WebArticle.Ctx(ctx).Where(cols.Status, consts.StatusEnabled), cols.ChannelId, cols.ChannelIds, channelIds)
				list := make([]*entity.WebArticle, 0)
				if res.Total, res.Page, res.Limit, err = handleList(m, in.Page, in.Limit, defaultLimit, cols.CreateTime, cols.Id, &list); err != nil {
					return nil, gerror.Wrap(err, "读取栏目文章失败")
				}
				hotList := make([]*entity.WebArticle, 0)
				if err = handleHotList(m, cols.Views, cols.Id, &hotList); err != nil {
					return nil, gerror.Wrap(err, "读取热门文章失败")
				}
				channelMap := getContentChannelMap(ctx, append(getArticleChannelIds(list), getArticleChannelIds(hotList)...))
				formatArticles(list, channelMap, res.Channel)
				formatArticles(hotList, channelMap, res.Channel)
				res.List, res.HotList = list, hotList
			} else {
				cols := dao.ShopProduct.Columns()
				m := filterContentByChannelIds(dao.ShopProduct.Ctx(ctx).Where(cols.Status, consts.StatusEnabled), cols.ChannelId, cols.ChannelIds, channelIds)
				list := make([]*entity.ShopProduct, 0)
				if res.Total, res.Page, res.Limit, err = handleList(m, in.Page, in.Limit, defaultLimit, cols.CreateTime, cols.Id, &list); err != nil {
					return nil, gerror.Wrap(err, "读取栏目产品失败")
				}
				hotList := make([]*entity.ShopProduct, 0)
				if err = handleHotList(m, cols.Views, cols.Id, &hotList); err != nil {
					return nil, gerror.Wrap(err, "读取热门产品失败")
				}
				channelMap := getContentChannelMap(ctx, append(getProductChannelIds(list), getProductChannelIds(hotList)...))
				formatProducts(list, channelMap, res.Channel)
				formatProducts(hotList, channelMap, res.Channel)
				res.List, res.HotList = list, hotList
			}
		}
	} else {
		// 没有传入栏目时，默认获取所有栏目列表(存入List以便导航使用)
		var list []*webin.ChannelMetadata
		err = dao.WebChannel.Ctx(ctx).FieldsEx(dao.WebChannel.Columns().Content).Where("status", 1).Order("weigh desc, id asc").Scan(&list)
		if err != nil {
			return nil, err
		}
		if list == nil {
			list = make([]*webin.ChannelMetadata, 0)
		}
		for _, ch := range list {
			formatChannelUrl(ch)
		}
		res.List = list
	}

	return res, nil
}

// Content 获取内容详情
func (s *sApiSite) Content(ctx context.Context, in sitein.ContentInp) (res *sitein.ContentModel, err error) {
	res = new(sitein.ContentModel)

	if in.Channel == "" {
		return nil, gerror.New("所属栏目不能为空")
	}

	res.Channel, err = findEnabledChannel(ctx, in.Channel)
	if err != nil {
		return nil, gerror.Wrap(err, "获取所属栏目失败")
	}
	if res.Channel == nil {
		return nil, gerror.New("所属栏目不存在或已禁用")
	}
	res.Breadcrumb = getBreadcrumb(ctx, res.Channel)

	switch res.Channel.Model {
	case "article":
		cols := dao.WebArticle.Columns()
		m := dao.WebArticle.Ctx(ctx).Where(cols.Status, consts.StatusEnabled)
		row, err := m.Clone().Where(cols.Id, in.Id).One()
		if err != nil {
			return nil, gerror.Wrap(err, "读取文章失败")
		}
		if row.IsEmpty() {
			return nil, gerror.New("内容不存在或已下架")
		}
		var item entity.WebArticle
		if err = row.Struct(&item); err != nil {
			return nil, gerror.Wrap(err, "读取文章失败")
		}
		res.Author, err = s.loadArticleAuthor(ctx, &item)
		if err != nil {
			return nil, err
		}
		formatArticle(&item, getContentChannelMap(ctx, []uint{item.ChannelId}), res.Channel)
		res.Content = &item

		scope, scopeChannel, err := contentNavigation(ctx, m, res.Channel, in.ListChannel, cols.ChannelId, cols.ChannelIds, cols.Id, item.Id)
		if err != nil {
			return nil, gerror.Wrap(err, "校验文章翻篇栏目失败")
		}
		if scopeChannel != nil {
			res.ListChannel = scopeChannel.Diyname
			var prev, next *entity.WebArticle
			if err = handlePrevNext(scope, cols.CreateTime, cols.Id, row[cols.CreateTime], item.Id, &prev, &next); err != nil {
				return nil, gerror.Wrap(err, "读取相邻文章失败")
			}
			neighbors := make([]*entity.WebArticle, 0, 2)
			if prev != nil {
				neighbors = append(neighbors, prev)
				res.Prev = prev
			}
			if next != nil {
				neighbors = append(neighbors, next)
				res.Next = next
			}
			formatArticles(neighbors, getContentChannelMap(ctx, getArticleChannelIds(neighbors)), scopeChannel)
		}
		_, _ = m.Clone().Where(cols.Id, item.Id).Increment(cols.Views, 1)
		hotList := make([]*entity.WebArticle, 0)
		_ = handleHotList(m.Where(cols.ChannelId, res.Channel.Id), cols.Views, cols.Id, &hotList)
		formatArticles(hotList, nil, res.Channel)
		res.HotList = hotList
	case "products":
		cols := dao.ShopProduct.Columns()
		m := dao.ShopProduct.Ctx(ctx).Where(cols.Status, consts.StatusEnabled)
		row, err := m.Clone().Where(cols.Id, in.Id).One()
		if err != nil {
			return nil, gerror.Wrap(err, "读取产品失败")
		}
		if row.IsEmpty() {
			return nil, gerror.New("内容不存在或已下架")
		}
		var item entity.ShopProduct
		if err = row.Struct(&item); err != nil {
			return nil, gerror.Wrap(err, "读取产品失败")
		}
		formatProduct(&item, getContentChannelMap(ctx, []uint{item.ChannelId}), res.Channel)
		res.Content = &item

		scope, scopeChannel, err := contentNavigation(ctx, m, res.Channel, in.ListChannel, cols.ChannelId, cols.ChannelIds, cols.Id, item.Id)
		if err != nil {
			return nil, gerror.Wrap(err, "校验产品翻篇栏目失败")
		}
		if scopeChannel != nil {
			res.ListChannel = scopeChannel.Diyname
			var prev, next *entity.ShopProduct
			if err = handlePrevNext(scope, cols.CreateTime, cols.Id, row[cols.CreateTime], item.Id, &prev, &next); err != nil {
				return nil, gerror.Wrap(err, "读取相邻产品失败")
			}
			neighbors := make([]*entity.ShopProduct, 0, 2)
			if prev != nil {
				neighbors = append(neighbors, prev)
				res.Prev = prev
			}
			if next != nil {
				neighbors = append(neighbors, next)
				res.Next = next
			}
			formatProducts(neighbors, getContentChannelMap(ctx, getProductChannelIds(neighbors)), scopeChannel)
		}
		_, _ = m.Clone().Where(cols.Id, item.Id).Increment(cols.Views, 1)
		hotList := make([]*entity.ShopProduct, 0)
		_ = handleHotList(m.Where(cols.ChannelId, res.Channel.Id), cols.Views, cols.Id, &hotList)
		formatProducts(hotList, nil, res.Channel)
		res.HotList = hotList
	default:
		return nil, gerror.New("当前栏目不支持获取详情")
	}
	res.RelatedList = getRelatedChannels(ctx, res.Channel.Pid)

	return res, nil
}

// Search 全站内容搜索
func (s *sApiSite) Search(ctx context.Context, in sitein.SearchInp) (res *sitein.SearchModel, err error) {
	keywords := strings.TrimSpace(in.Keywords)
	if keywords == "" {
		return nil, gerror.New("请输入搜索关键词")
	}

	searchType := strings.TrimSpace(in.Type)
	if searchType == "" {
		searchType = "products"
	}

	if searchType != "products" && searchType != "article" && searchType != "news" && searchType != "cases" {
		return nil, gerror.New("非法的搜索类型")
	}

	if searchType == "news" || searchType == "cases" {
		searchType = "article"
	}

	const defaultSearchLimit = 16
	res = new(sitein.SearchModel)
	likeKeywords := "%" + keywords + "%"

	if searchType == "products" {
		cols := dao.ShopProduct.Columns()
		m := dao.ShopProduct.Ctx(ctx).Where(cols.Status, consts.StatusEnabled).
			Where(fmt.Sprintf("(%s LIKE ? OR %s LIKE ?)", cols.Title, cols.Description), likeKeywords, likeKeywords)
		list := make([]*entity.ShopProduct, 0)
		if res.Total, res.Page, res.Limit, err = handleList(m, in.Page, in.Limit, defaultSearchLimit, cols.CreateTime, cols.Id, &list); err != nil {
			return nil, gerror.Wrap(err, "搜索产品失败")
		}
		formatProducts(list, getContentChannelMap(ctx, getProductChannelIds(list)), nil)
		res.List = list
	} else {
		cols := dao.WebArticle.Columns()
		m := dao.WebArticle.Ctx(ctx).Where(cols.Status, consts.StatusEnabled).
			Where(fmt.Sprintf("(%s LIKE ? OR %s LIKE ?)", cols.Title, cols.Description), likeKeywords, likeKeywords)
		list := make([]*entity.WebArticle, 0)
		if res.Total, res.Page, res.Limit, err = handleList(m, in.Page, in.Limit, defaultSearchLimit, cols.CreateTime, cols.Id, &list); err != nil {
			return nil, gerror.Wrap(err, "搜索文章失败")
		}
		formatArticles(list, getContentChannelMap(ctx, getArticleChannelIds(list)), nil)
		res.List = list
	}

	// 尝试记录搜索词统计 (如果数据库存在 search_log / hg_web_search_log 相关表则自动计数，否则安全忽略)
	go func(kw string) {
		defer func() { _ = recover() }()
		// 容错检查 search_log 表是否存在并记录
		mLog := g.DB().Model("hg_web_search_log")
		record, _ := mLog.Where("search", kw).One()
		if !record.IsEmpty() {
			_, _ = mLog.Where("search", kw).Increment("count", 1)
		} else {
			_, _ = mLog.Insert(g.Map{
				"search":     kw,
				"count":      1,
				"hot":        0,
				"status":     0,
				"created_at": gtime.Now(),
				"updated_at": gtime.Now(),
			})
		}
	}(keywords)

	return res, nil
}

// Feedback 提交在线留言
func (s *sApiSite) Feedback(ctx context.Context, in sitein.FeedbackInp) (res *sitein.FeedbackModel, err error) {
	if in.Name == "" {
		return nil, gerror.New("姓名不能为空")
	}
	if in.Phone == "" {
		return nil, gerror.New("手机号不能为空")
	}
	if in.Content == "" {
		return nil, gerror.New("留言内容不能为空")
	}

	// 整合备注信息（如：留言主题、期望回复时间等扩展信息记录到 answer 备注字段）
	var answerParts []string
	if in.MessageTopic != "" {
		answerParts = append(answerParts, fmt.Sprintf("主题: %s", in.MessageTopic))
	}
	if in.ExpectedResponseTime != "" {
		answerParts = append(answerParts, fmt.Sprintf("期望回复时间: %s", in.ExpectedResponseTime))
	}
	answer := gstr.Join(answerParts, " | ")

	now := gtime.Now().Timestamp()
	data := g.Map{
		dao.WebFeedback.Columns().Name:       in.Name,
		dao.WebFeedback.Columns().Email:      in.Email,
		dao.WebFeedback.Columns().Phone:      in.Phone,
		dao.WebFeedback.Columns().Company:    in.Company,
		dao.WebFeedback.Columns().Content:    in.Content,
		dao.WebFeedback.Columns().Answer:     answer,
		dao.WebFeedback.Columns().Ip:         in.Ip,
		dao.WebFeedback.Columns().Status:     1, // 默认启用/正常
		dao.WebFeedback.Columns().CreateTime: now,
		dao.WebFeedback.Columns().UpdateTime: now,
	}

	if _, err = dao.WebFeedback.Ctx(ctx).Data(data).Insert(); err != nil {
		return nil, gerror.Wrap(err, "提交留言失败，请稍后重试")
	}

	notifyFeedback(ctx, in, now)
	return &sitein.FeedbackModel{}, nil
}
