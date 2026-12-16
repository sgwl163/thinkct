package model

// BasicConfig 展示如何将插件配置映射为业务结构。
type BasicConfig struct {
	DisplayTitle   string `json:"displayTitle"`
	WelcomeMessage string `json:"welcomeMessage"`
	ShowWelcome    bool   `json:"showWelcome"`
}
