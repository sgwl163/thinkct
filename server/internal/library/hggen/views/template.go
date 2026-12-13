package views

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
)

// TemplateIdentity 存入生成配置 options，不依赖 YAML 中模板的排列顺序。
type TemplateIdentity struct {
	Key     string `json:"key"`
	Version int    `json:"version"`
	Addon   string `json:"addon,omitempty"`
}

var addonIdentifier = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]{1,23}$`)

// 旧环境的数字下标不能因隐藏插件专用选项而重新编号。
var legacyGroups = [...]struct {
	group string
	addon bool
}{
	{"default", false}, {"user", false}, {"im", true}, {"appAuth", true}, {"openai", true},
	{"web", false}, {"search", false}, {"forum", true}, {"addon", true},
}

func CrudTemplates(configured []*model.GenerateAppCrudTemplate) []*model.GenerateAppCrudTemplate {
	for _, t := range configured {
		if t != nil && t.IsAddon && t.Group == "addon" {
			return configured
		}
	}
	// 缺省脚手架保留原有槽位，避免将旧插件记录误认成新模板。
	out := make([]*model.GenerateAppCrudTemplate, max(len(configured), len(legacyGroups)-1)+1)
	copy(out, configured)
	out[len(out)-1] = &model.GenerateAppCrudTemplate{Group: "addon", IsAddon: true}
	return out
}

func FlatLogic(name string) bool { return name == "im" || name == "openai" }

func addonTemplate(base *model.GenerateAppCrudTemplate, name string) *model.GenerateAppCrudTemplate {
	root := "./addons/" + name
	pkg, group, api, logic := "sys", "sys", root+"/api/admin", root+"/logic/sys"
	if FlatLogic(name) || name == "forum" {
		group, api = name, api+"/"+name
		if FlatLogic(name) {
			pkg, logic = name, root+"/logic"
		}
	}
	tpl := base.TemplatePath
	if tpl == "" {
		tpl = "./resource/generate/default/curd"
	}
	sql := strings.TrimSuffix(strings.TrimRight(base.SqlPath, "/"), "/{$name}")
	if sql == "" {
		sql = "./storage/data/generate/addons"
	}
	return &model.GenerateAppCrudTemplate{Group: "addon", IsAddon: true, MasterPackage: group,
		TemplatePath: strings.ReplaceAll(tpl, "{$name}", name), ApiPath: api, ControllerPath: root + "/controller/admin/" + pkg,
		LogicPath: logic, InputPath: root + "/model/input/" + group + "in", RouterPath: root + "/router/genrouter",
		WebApiPath: "../web/src/api/addons/" + name, WebViewsPath: "../web/src/views/addons/" + name, SqlPath: sql + "/" + name}
}

// ResolveCrudTemplate 返回请求独享的模板。无稳定键时只接受原始索引与插件名一致的记录。
func ResolveCrudTemplate(config *model.GenerateConfig, record *entity.SysGenCodes) (*model.GenerateAppCrudTemplate, TemplateIdentity, error) {
	var id TemplateIdentity
	if config == nil {
		return nil, id, gerror.New("缺少生成配置")
	}
	templates := CrudTemplates(config.Application.Crud.Templates)
	if record.Options != nil && record.Options.Contains("generationTemplate") {
		if err := record.Options.Get("generationTemplate").Scan(&id); err != nil || id.Key == "" || id.Version != 1 || id.Addon != record.AddonName {
			return nil, id, gerror.New("生成模板标识、版本或插件名不匹配")
		}
	}
	key := id.Key
	if key == "" {
		i := record.GenTemplate
		if i < 0 || i >= len(templates) || templates[i] == nil {
			return nil, id, gerror.New("历史生成模板索引不存在，请核对原配置")
		}
		t := templates[i]
		if record.Id > 0 && i < len(legacyGroups) && (legacyGroups[i].group != t.Group || t.IsAddon != legacyGroups[i].addon) {
			return nil, id, gerror.New("历史模板顺序已变化，请核对原配置")
		}
		key = t.Group
		if t.IsAddon {
			if key != "addon" && key != record.AddonName {
				return nil, id, gerror.New("历史插件模板与插件名称不一致")
			}
			key = "addon"
		}
	}
	var selected *model.GenerateAppCrudTemplate
	for _, t := range templates {
		if t == nil || t.Group != key {
			continue
		}
		if selected != nil {
			return nil, id, gerror.New("生成模板标识重复，无法确定生成目录")
		}
		selected = t
	}
	if selected == nil || key == "" || selected.IsAddon != (key == "addon") {
		return nil, id, gerror.New("无法确定生成模板")
	}
	id = TemplateIdentity{Key: key, Version: 1, Addon: record.AddonName}
	if !selected.IsAddon {
		if record.AddonName != "" {
			return nil, id, gerror.New("主模块模板不能指定插件")
		}
		copy := *selected
		return &copy, id, nil
	}
	if !addonIdentifier.MatchString(id.Addon) || !filepath.IsLocal(id.Addon) {
		return nil, id, gerror.New("插件模板必须选择一个有效的插件")
	}
	return addonTemplate(selected, id.Addon), id, nil
}
