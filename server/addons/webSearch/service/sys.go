// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"hotgo/addons/webSearch/model/input/sysin"
)

type (
	ISysConfig interface {
		Settings(ctx context.Context) (*sysin.AddonsSettingsModel, error)
		SaveSettings(ctx context.Context, in *sysin.AddonsSaveSettingsInp) error
	}
	ISysIndex interface {
		Test(ctx context.Context, in *sysin.IndexTestInp) (*sysin.IndexTestModel, error)
	}
	ISysSearch interface {
		PublicSearch(ctx context.Context, in *sysin.SearchInp) (*sysin.SearchModel, error)
		Images(ctx context.Context, in *sysin.SearchInp) (*sysin.ImageSearchModel, error)
		HotTerms(ctx context.Context) ([]string, error)
		Click(ctx context.Context, in *sysin.ClickInp) error
		Quality(ctx context.Context, days int) (*sysin.QualityModel, error)
		Documents(ctx context.Context, in *sysin.DocumentListInp) ([]*sysin.DocumentListModel, int, error)
		DocumentView(ctx context.Context, in *sysin.DocumentIDInp) (*sysin.DocumentDetailModel, error)
		DocumentEdit(ctx context.Context, in *sysin.DocumentEditInp) error
		DocumentDelete(ctx context.Context, in *sysin.DocumentIDInp) error
		DocumentStatus(ctx context.Context, in *sysin.DocumentStatusInp) error
		Search(ctx context.Context, in *sysin.SearchInp) (*sysin.SearchModel, error)
	}
	ISysExtension interface {
		List(ctx context.Context, in *sysin.ExtensionListInp) ([]*sysin.ExtensionListModel, int, error)
		View(ctx context.Context, in *sysin.ExtensionViewInp) (*sysin.ExtensionModel, error)
		Edit(ctx context.Context, in *sysin.ExtensionEditInp) error
		Delete(ctx context.Context, in *sysin.ExtensionDeleteInp) error
		Status(ctx context.Context, in *sysin.ExtensionStatusInp) error
		Preview(ctx context.Context, in *sysin.ExtensionPreviewInp) (*sysin.ExtensionPreviewModel, error)
		Match(ctx context.Context, in *sysin.SearchInp) ([]sysin.SearchExtension, error)
	}
	ISysSite interface {
		List(ctx context.Context, in *sysin.SiteListInp) ([]*sysin.SiteModel, int, error)
		Edit(ctx context.Context, in *sysin.SiteEditInp) error
		Delete(ctx context.Context, in *sysin.SiteDeleteInp) error
		StartCrawl(ctx context.Context, in *sysin.SiteCrawlInp) (int64, error)
		AccessCheck(ctx context.Context, in *sysin.SiteAccessCheckInp) (*sysin.SiteAccessCheckModel, error)
	}
	ISysJob interface {
		URLDetail(ctx context.Context, in *sysin.URLDetailInp) (*sysin.URLDetailModel, error)
		List(ctx context.Context, in *sysin.JobListInp) ([]*sysin.JobModel, int, error)
		Retry(ctx context.Context, id int64) (int64, error)
		FailedURLs(ctx context.Context, in *sysin.FrontierListInp) ([]*sysin.FrontierModel, int, error)
		URLs(ctx context.Context, in *sysin.FrontierImageListInp) ([]*sysin.FrontierModel, int, error)
		ImageStats(ctx context.Context, in *sysin.JobImageStatsInp) (*sysin.JobImageStatsModel, error)
		RetryURL(ctx context.Context, id int64) (int64, error)
		Stats(ctx context.Context, siteID int64) ([]*sysin.FrontierStatsModel, error)
		PreviewCleanup(ctx context.Context, in *sysin.CleanupInp) (*sysin.CleanupPreviewModel, error)
		ApplyCleanup(ctx context.Context, in *sysin.CleanupInp) (int, bool, error)
	}
)

var (
	localSysExtension ISysExtension
	localSysConfig    ISysConfig
	localSysIndex     ISysIndex
	localSysSearch    ISysSearch
	localSysSite      ISysSite
	localSysJob       ISysJob
)

func SysConfig() ISysConfig {
	if localSysConfig == nil {
		panic("implement not found for interface ISysConfig, forgot register?")
	}
	return localSysConfig
}

func RegisterSysConfig(i ISysConfig) {
	localSysConfig = i
}

func SysIndex() ISysIndex {
	if localSysIndex == nil {
		panic("implement not found for interface ISysIndex, forgot register?")
	}
	return localSysIndex
}

func RegisterSysIndex(i ISysIndex) {
	localSysIndex = i
}

func SysSearch() ISysSearch {
	if localSysSearch == nil {
		panic("implement not found for interface ISysSearch, forgot register?")
	}
	return localSysSearch
}

func RegisterSysSearch(i ISysSearch) {
	localSysSearch = i
}

func SysExtension() ISysExtension {
	if localSysExtension == nil {
		panic("implement not found for interface ISysExtension, forgot register?")
	}
	return localSysExtension
}

func RegisterSysExtension(i ISysExtension) {
	localSysExtension = i
}

func SysSite() ISysSite {
	if localSysSite == nil {
		panic("implement not found for interface ISysSite, forgot register?")
	}
	return localSysSite
}

func RegisterSysSite(i ISysSite) {
	localSysSite = i
}

func SysJob() ISysJob {
	if localSysJob == nil {
		panic("implement not found for interface ISysJob, forgot register?")
	}
	return localSysJob
}

func RegisterSysJob(i ISysJob) {
	localSysJob = i
}
