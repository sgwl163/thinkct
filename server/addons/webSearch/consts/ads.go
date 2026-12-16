package consts

import (
	"hotgo/internal/library/dict"
	"hotgo/internal/model"
)

func init() {
	dict.RegisterEnums("WebSearchAdApplicationStatus", "申请状态", []*model.Option{dict.GenInfoOption("new", "新申请"), dict.GenInfoOption("following", "跟进中"), dict.GenInfoOption("converted", "已转草稿"), dict.GenInfoOption("closed", "已关闭")})
	dict.RegisterEnums("WebSearchAdCampaignStatus", "计划状态", []*model.Option{dict.GenInfoOption("draft", "草稿"), dict.GenInfoOption("pending", "待审核"), dict.GenInfoOption("approved", "已通过"), dict.GenInfoOption("rejected", "已驳回"), dict.GenInfoOption("archived", "已归档")})
	dict.RegisterEnums("WebSearchAdSlot", "广告位", []*model.Option{dict.GenInfoOption("top", "顶部"), dict.GenInfoOption("side", "右栏"), dict.GenInfoOption("both", "两者")})
	dict.RegisterEnums("WebSearchAdKeywordMode", "匹配模式", []*model.Option{dict.GenInfoOption("exact", "精确"), dict.GenInfoOption("phrase", "短语")})
}
