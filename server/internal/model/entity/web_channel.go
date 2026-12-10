// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// WebChannel is the golang structure for table web_channel.
type WebChannel struct {
	Id               uint   `json:"id"               orm:"id"                 description:""` //
	Pid              uint   `json:"pid"              orm:"pid"                description:""` //
	Level            int    `json:"level"            orm:"level"              description:""` //
	Tree             string `json:"tree"             orm:"tree"               description:""` //
	Model            string `json:"model"            orm:"model"              description:""` //
	Type             string `json:"type"             orm:"type"               description:""` //
	Name             string `json:"name"             orm:"name"               description:""` //
	Diyname          string `json:"diyname"          orm:"diyname"            description:""` //
	Template         string `json:"template"         orm:"template"           description:""` //
	Url              string `json:"url"              orm:"url"                description:""` //
	Target           string `json:"target"           orm:"target"             description:""` //
	Seotitle         string `json:"seotitle"         orm:"seotitle"           description:""` //
	Keywords         string `json:"keywords"         orm:"keywords"           description:""` //
	Description      string `json:"description"      orm:"description"        description:""` //
	AllowVisitGroups string `json:"allowVisitGroups" orm:"allow_visit_groups" description:""` //
	Weigh            int    `json:"weigh"            orm:"weigh"              description:""` //
	Status           uint   `json:"status"           orm:"status"             description:""` //
	UpdateTime       uint64 `json:"updateTime"       orm:"update_time"        description:""` //
	CreateTime       uint64 `json:"createTime"       orm:"create_time"        description:""` //
	Content          string `json:"content"          orm:"content"            description:""` //
	ListPageSize     int    `json:"listPageSize"     orm:"list_page_size"     description:""` //
	ListOrder        string `json:"listOrder"        orm:"list_order"         description:""` //
}
