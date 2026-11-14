package sys

import (
	"encoding/json"
	"hotgo/internal/consts"
	"hotgo/internal/model"
)

// feedbackTemplateDefaults 兼容旧配置，只在缺少留言模板时追加默认项。
func feedbackTemplateDefaults(value string) (string, error) {
	var templates []*model.EmailTemplate
	if value != "" {
		if err := json.Unmarshal([]byte(value), &templates); err != nil {
			return "", err
		}
	}
	for _, item := range templates {
		if item != nil && item.Key == consts.EmsTemplateFeedback {
			return value, nil
		}
	}
	templates = append(templates, &model.EmailTemplate{Key: consts.EmsTemplateFeedback, Value: "email/feedback.html"})
	data, err := json.Marshal(templates)
	return string(data), err
}
