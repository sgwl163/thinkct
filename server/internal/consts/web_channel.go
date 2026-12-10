package consts

import (
	"hotgo/internal/library/dict"
	"hotgo/internal/model"
)

const (
	WebChannelTypeCover = "cover"
	WebChannelTypeList  = "list"
	WebChannelTypePage  = "page"
	WebChannelTypeLink  = "link"
)

var WebChannelTypeOptions = []*model.Option{
	dict.GenSuccessOption(WebChannelTypeCover, "封面频道"),
	dict.GenInfoOption(WebChannelTypeList, "列表频道"),
	dict.GenDefaultOption(WebChannelTypePage, "单页频道"),
	dict.GenWarningOption(WebChannelTypeLink, "跳转链接"),
}

const (
	WebChannelDefaultPageSize = 12
	WebChannelMaxPageSize     = 100
	WebChannelOrderCreate     = "create_time"
)

func init() {
	dict.RegisterEnums("WebChannelTypeOptions", "频道类型选项", WebChannelTypeOptions)
}
