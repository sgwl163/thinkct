package site

import (
	"context"
	"hotgo/internal/consts"
	"hotgo/internal/model"
	"hotgo/internal/model/input/sitein"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// notifyFeedback 留言保存后尽力通知管理员，通知异常不影响提交结果。
func notifyFeedback(ctx context.Context, in sitein.FeedbackInp, submittedAt int64) {
	notifyFeedbackWith(ctx, in, submittedAt, service.SysConfig().GetSmtp, service.SysEmsLog().Send)
}

func notifyFeedbackWith(ctx context.Context, in sitein.FeedbackInp, submittedAt int64,
	getConfig func(context.Context) (*model.EmailConfig, error),
	send func(context.Context, *sysin.SendEmsInp) error,
) {
	config, err := getConfig(ctx)
	if err != nil {
		g.Log().Warningf(ctx, "留言已保存，读取管理员邮件配置失败: %+v", err)
		return
	}
	if config == nil || strings.TrimSpace(config.AdminMailbox) == "" {
		return
	}
	err = send(ctx, &sysin.SendEmsInp{
		Event: consts.EmsTemplateFeedback,
		Email: strings.TrimSpace(config.AdminMailbox),
		TplData: g.Map{
			"name":                 in.Name,
			"email":                in.Email,
			"phone":                in.Phone,
			"company":              in.Company,
			"topic":                in.MessageTopic,
			"expectedResponseTime": in.ExpectedResponseTime,
			"content":              in.Content,
			"submittedAt":          gtime.NewFromTimeStamp(submittedAt).Format("Y-m-d H:i:s"),
		},
	})
	if err != nil {
		g.Log().Warningf(ctx, "留言已保存，管理员邮件通知失败: %+v", err)
	}
}
