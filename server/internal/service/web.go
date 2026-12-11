// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/model/input/webin"
	"hotgo/utility/tree"

	"github.com/gogf/gf/v2/database/gdb"
)

type (
	IWebArticle interface {
		// Model 文章管理ORM模型
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// List 获取文章管理列表
		List(ctx context.Context, in *webin.ArticleListInp) (list []*webin.ArticleListModel, totalCount int, err error)
		// Export 导出文章管理
		Export(ctx context.Context, in *webin.ArticleListInp) (err error)
		// Edit 修改/新增文章管理
		Edit(ctx context.Context, in *webin.ArticleEditInp) (err error)
		// Delete 删除文章管理
		Delete(ctx context.Context, in *webin.ArticleDeleteInp) (err error)
		// View 获取文章管理指定信息
		View(ctx context.Context, in *webin.ArticleViewInp) (res *webin.ArticleViewModel, err error)
		// Status 更新文章管理状态
		Status(ctx context.Context, in *webin.ArticleStatusInp) (err error)
	}
	IWebChannel interface {
		// Model 栏目管理ORM模型
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// List 获取栏目管理列表
		List(ctx context.Context, in *webin.ChannelListInp) (list []*webin.ChannelListModel, totalCount int, err error)
		// Export 导出栏目管理
		Export(ctx context.Context, in *webin.ChannelListInp) (err error)
		// Edit 修改/新增栏目管理
		Edit(ctx context.Context, in *webin.ChannelEditInp) (err error)
		// Delete 删除栏目管理
		Delete(ctx context.Context, in *webin.ChannelDeleteInp) (err error)
		// View 获取栏目管理指定信息
		View(ctx context.Context, in *webin.ChannelViewInp) (res *webin.ChannelViewModel, err error)
		// Status 更新栏目管理状态
		Status(ctx context.Context, in *webin.ChannelStatusInp) (err error)
		// TreeOption 获取栏目管理关系树选项
		TreeOption(ctx context.Context, modelName string) (nodes []tree.Node, err error)
		PageView(ctx context.Context, in *webin.ChannelPageViewInp) (*webin.ChannelPageViewModel, error)
		PageEdit(ctx context.Context, in *webin.ChannelPageEditInp) error
	}
	IWebFeedback interface {
		// Model 留言管理ORM模型
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// List 获取留言管理列表
		List(ctx context.Context, in *webin.FeedbackListInp) (list []*webin.FeedbackListModel, totalCount int, err error)
		// Export 导出留言管理
		Export(ctx context.Context, in *webin.FeedbackListInp) (err error)
		// Edit 修改/新增留言管理
		Edit(ctx context.Context, in *webin.FeedbackEditInp) (err error)
		// Delete 删除留言管理
		Delete(ctx context.Context, in *webin.FeedbackDeleteInp) (err error)
		// View 获取留言管理指定信息
		View(ctx context.Context, in *webin.FeedbackViewInp) (res *webin.FeedbackViewModel, err error)
		// Status 更新留言管理状态
		Status(ctx context.Context, in *webin.FeedbackStatusInp) (err error)
	}
	IWebLinks interface {
		// Model 友情链接ORM模型
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// List 获取友情链接列表
		List(ctx context.Context, in *webin.LinksListInp) (list []*webin.LinksListModel, totalCount int, err error)
		// Export 导出友情链接
		Export(ctx context.Context, in *webin.LinksListInp) (err error)
		// Edit 修改/新增友情链接
		Edit(ctx context.Context, in *webin.LinksEditInp) (err error)
		// Delete 删除友情链接
		Delete(ctx context.Context, in *webin.LinksDeleteInp) (err error)
		// View 获取友情链接指定信息
		View(ctx context.Context, in *webin.LinksViewInp) (res *webin.LinksViewModel, err error)
		// Status 更新友情链接状态
		Status(ctx context.Context, in *webin.LinksStatusInp) (err error)
	}
	IWebNavMenu interface {
		// Model 导航菜单ORM模型
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// List 获取导航菜单列表
		List(ctx context.Context, in *webin.NavMenuListInp) (list []*webin.NavMenuListModel, totalCount int, err error)
		// Export 导出导航菜单
		Export(ctx context.Context, in *webin.NavMenuListInp) (err error)
		// Edit 修改/新增导航菜单
		Edit(ctx context.Context, in *webin.NavMenuEditInp) (err error)
		// Delete 删除导航菜单
		Delete(ctx context.Context, in *webin.NavMenuDeleteInp) (err error)
		// MaxSort 获取导航菜单最大排序
		MaxSort(ctx context.Context, in *webin.NavMenuMaxSortInp) (res *webin.NavMenuMaxSortModel, err error)
		// View 获取导航菜单指定信息
		View(ctx context.Context, in *webin.NavMenuViewInp) (res *webin.NavMenuViewModel, err error)
		// Status 更新导航菜单状态
		Status(ctx context.Context, in *webin.NavMenuStatusInp) (err error)
		// TreeOption 获取导航菜单关系树选项
		TreeOption(ctx context.Context) (nodes []tree.Node, err error)
	}
	IWebProducts interface {
		// Model 产品管理ORM模型
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// List 获取产品管理列表
		List(ctx context.Context, in *webin.ProductsListInp) (list []*webin.ProductsListModel, totalCount int, err error)
		// Export 导出产品管理
		Export(ctx context.Context, in *webin.ProductsListInp) (err error)
		// Edit 修改/新增产品管理
		Edit(ctx context.Context, in *webin.ProductsEditInp) (err error)
		// Delete 删除产品管理
		Delete(ctx context.Context, in *webin.ProductsDeleteInp) (err error)
		// View 获取产品管理指定信息
		View(ctx context.Context, in *webin.ProductsViewInp) (res *webin.ProductsViewModel, err error)
		// Status 更新产品管理状态
		Status(ctx context.Context, in *webin.ProductsStatusInp) (err error)
	}
	IWebTags interface {
		// Model 标签管理ORM模型
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// List 获取标签管理列表
		List(ctx context.Context, in *webin.TagsListInp) (list []*webin.TagsListModel, totalCount int, err error)
		// Export 导出标签管理
		Export(ctx context.Context, in *webin.TagsListInp) (err error)
		// Edit 修改/新增标签管理
		Edit(ctx context.Context, in *webin.TagsEditInp) (err error)
		// Delete 删除标签管理
		Delete(ctx context.Context, in *webin.TagsDeleteInp) (err error)
		// View 获取标签管理指定信息
		View(ctx context.Context, in *webin.TagsViewInp) (res *webin.TagsViewModel, err error)
		// Status 更新标签管理状态
		Status(ctx context.Context, in *webin.TagsStatusInp) (err error)
	}
	IWebTestCategorytt interface {
		// Model 测试分类ORM模型
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// List 获取测试分类列表
		List(ctx context.Context, in *webin.TestCategoryttListInp) (list []*webin.TestCategoryttListModel, totalCount int, err error)
		// Export 导出测试分类
		Export(ctx context.Context, in *webin.TestCategoryttListInp) (err error)
		// Edit 修改/新增测试分类
		Edit(ctx context.Context, in *webin.TestCategoryttEditInp) (err error)
		// Delete 删除测试分类
		Delete(ctx context.Context, in *webin.TestCategoryttDeleteInp) (err error)
		// MaxSort 获取测试分类最大排序
		MaxSort(ctx context.Context, in *webin.TestCategoryttMaxSortInp) (res *webin.TestCategoryttMaxSortModel, err error)
		// View 获取测试分类指定信息
		View(ctx context.Context, in *webin.TestCategoryttViewInp) (res *webin.TestCategoryttViewModel, err error)
		// Status 更新测试分类状态
		Status(ctx context.Context, in *webin.TestCategoryttStatusInp) (err error)
		// TreeOption 获取测试分类关系树选项
		TreeOption(ctx context.Context) (nodes []tree.Node, err error)
	}
	IWebWebCarousel interface {
		// Model 站点轮播ORM模型
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// List 获取站点轮播列表
		List(ctx context.Context, in *webin.WebCarouselListInp) (list []*webin.WebCarouselListModel, totalCount int, err error)
		// Export 导出站点轮播
		Export(ctx context.Context, in *webin.WebCarouselListInp) (err error)
		// Edit 修改/新增站点轮播
		Edit(ctx context.Context, in *webin.WebCarouselEditInp) (err error)
		// Delete 删除站点轮播
		Delete(ctx context.Context, in *webin.WebCarouselDeleteInp) (err error)
		// MaxSort 获取站点轮播最大排序
		MaxSort(ctx context.Context, in *webin.WebCarouselMaxSortInp) (res *webin.WebCarouselMaxSortModel, err error)
		// View 获取站点轮播指定信息
		View(ctx context.Context, in *webin.WebCarouselViewInp) (res *webin.WebCarouselViewModel, err error)
		// Status 更新站点轮播状态
		Status(ctx context.Context, in *webin.WebCarouselStatusInp) (err error)
	}
)

var (
	localWebArticle        IWebArticle
	localWebChannel        IWebChannel
	localWebFeedback       IWebFeedback
	localWebLinks          IWebLinks
	localWebNavMenu        IWebNavMenu
	localWebProducts       IWebProducts
	localWebTags           IWebTags
	localWebTestCategorytt IWebTestCategorytt
	localWebWebCarousel    IWebWebCarousel
)

func WebArticle() IWebArticle {
	if localWebArticle == nil {
		panic("implement not found for interface IWebArticle, forgot register?")
	}
	return localWebArticle
}

func RegisterWebArticle(i IWebArticle) {
	localWebArticle = i
}

func WebChannel() IWebChannel {
	if localWebChannel == nil {
		panic("implement not found for interface IWebChannel, forgot register?")
	}
	return localWebChannel
}

func RegisterWebChannel(i IWebChannel) {
	localWebChannel = i
}

func WebFeedback() IWebFeedback {
	if localWebFeedback == nil {
		panic("implement not found for interface IWebFeedback, forgot register?")
	}
	return localWebFeedback
}

func RegisterWebFeedback(i IWebFeedback) {
	localWebFeedback = i
}

func WebLinks() IWebLinks {
	if localWebLinks == nil {
		panic("implement not found for interface IWebLinks, forgot register?")
	}
	return localWebLinks
}

func RegisterWebLinks(i IWebLinks) {
	localWebLinks = i
}

func WebNavMenu() IWebNavMenu {
	if localWebNavMenu == nil {
		panic("implement not found for interface IWebNavMenu, forgot register?")
	}
	return localWebNavMenu
}

func RegisterWebNavMenu(i IWebNavMenu) {
	localWebNavMenu = i
}

func WebProducts() IWebProducts {
	if localWebProducts == nil {
		panic("implement not found for interface IWebProducts, forgot register?")
	}
	return localWebProducts
}

func RegisterWebProducts(i IWebProducts) {
	localWebProducts = i
}

func WebTags() IWebTags {
	if localWebTags == nil {
		panic("implement not found for interface IWebTags, forgot register?")
	}
	return localWebTags
}

func RegisterWebTags(i IWebTags) {
	localWebTags = i
}

func WebTestCategorytt() IWebTestCategorytt {
	if localWebTestCategorytt == nil {
		panic("implement not found for interface IWebTestCategorytt, forgot register?")
	}
	return localWebTestCategorytt
}

func RegisterWebTestCategorytt(i IWebTestCategorytt) {
	localWebTestCategorytt = i
}

func WebWebCarousel() IWebWebCarousel {
	if localWebWebCarousel == nil {
		panic("implement not found for interface IWebWebCarousel, forgot register?")
	}
	return localWebWebCarousel
}

func RegisterWebWebCarousel(i IWebWebCarousel) {
	localWebWebCarousel = i
}
