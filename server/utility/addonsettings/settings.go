// Package addonsettings 定义插件清单中的公开配置。敏感配置必须走插件专用页面。
package addonsettings

import (
	"bytes"
	"encoding/json"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gogf/gf/v2/errors/gerror"
)

type Fields []Field

type Field struct {
	Key      string   `json:"key"`
	Label    string   `json:"label"`
	Group    string   `json:"group,omitempty"`
	Type     string   `json:"type"`
	Default  any      `json:"default"`
	Required bool     `json:"required,omitempty"`
	Help     string   `json:"help,omitempty"`
	Options  []Option `json:"options,omitempty"`
}

type Option struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// 拒绝未知声明，避免忽略 secret 等不支持的属性后公开默认值。
func (fs *Fields) UnmarshalJSON(raw []byte) error {
	var fields []Field
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&fields) != nil || fields == nil {
		return gerror.New("插件配置声明格式无效")
	}
	*fs = fields
	return nil
}

var keyPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,63}$`)
var sensitive = regexp.MustCompile(`(?i)password|passwd|passphrase|pwd|secret|token|credential|api[_ -]?key|private[_ -]?key|access[_ -]?key|auth[_ -]?key|sign[_ -]?key|密钥|秘钥|密码|口令|令牌|凭据`)

func validText(s string, max int) bool {
	return strings.TrimSpace(s) != "" && utf8.RuneCountInString(s) <= max
}

func (fs Fields) Validate() error {
	if len(fs) > 64 {
		return gerror.New("插件配置最多支持64项")
	}
	seen := map[string]bool{"constructor": true, "prototype": true}
	for _, f := range fs {
		key := strings.ToLower(f.Key)
		if !keyPattern.MatchString(f.Key) || seen[key] || !validText(f.Label, 100) || (f.Group != "" && !validText(f.Group, 50)) || utf8.RuneCountInString(f.Help) > 500 || sensitive.MatchString(f.Key+" "+f.Label) {
			return gerror.New("插件配置标识或说明无效、重复或涉及敏感信息")
		}
		seen[key] = true
		if (f.Type == "select") != (len(f.Options) > 0) || len(f.Options) > 64 {
			return gerror.New("插件配置选项数量无效")
		}
		options := map[string]bool{}
		for _, o := range f.Options {
			if !validText(o.Label, 100) || !validText(o.Value, 500) || options[o.Value] {
				return gerror.New("插件配置选项无效或重复")
			}
			options[o.Value] = true
		}
		if !f.valid(f.Default) {
			return gerror.Newf("插件配置 %s 的类型或默认值无效", f.Key)
		}
	}
	return nil
}

func (f Field) valid(v any) bool {
	switch f.Type {
	case "text", "textarea":
		s, ok := v.(string)
		return ok && utf8.RuneCountInString(s) <= 500 && (!f.Required || strings.TrimSpace(s) != "")
	case "switch":
		_, ok := v.(bool)
		return ok
	case "number":
		if j, ok := v.(json.Number); ok {
			n, err := j.Int64()
			return err == nil && n > -(1<<53) && n < 1<<53
		}
		n, ok := v.(float64)
		return ok && math.Abs(n) < 1<<53 && math.Trunc(n) == n
	case "select":
		for _, o := range f.Options {
			if v == o.Value {
				return true
			}
		}
	}
	return false
}

// Filter 仅接受完整表单，不能通过缺失键、额外字段或隐式类型转换写入配置。
func (fs Fields) Filter(values map[string]any) error {
	if len(fs) == 0 || len(values) != len(fs) {
		return gerror.New("插件配置字段与清单不一致")
	}
	for _, f := range fs {
		if !f.valid(values[f.Key]) {
			return gerror.Newf("插件配置 %s 的值无效", f.Key)
		}
	}
	return nil
}

func (f Field) StorageType() string {
	switch f.Type {
	case "number":
		return "int"
	case "switch":
		return "bool"
	}
	return "string"
}

// Encode 仅用于已经通过校验的 JSON 标量。
func Encode(v any) string {
	switch x := v.(type) {
	case json.Number:
		return x.String()
	case bool:
		return strconv.FormatBool(x)
	case float64:
		return strconv.FormatFloat(x, 'f', 0, 64)
	default:
		return v.(string)
	}
}

// Values 清单升级后，忽略已删除字段，新增或失效字段使用新默认值。
func (fs Fields) Values(stored map[string]string) map[string]any {
	values := make(map[string]any, len(fs))
	for _, f := range fs {
		values[f.Key] = f.Default
		raw, ok := stored[f.Key]
		if !ok {
			continue
		}
		var value any = raw
		if f.Type == "number" || f.Type == "switch" {
			if json.Unmarshal([]byte(raw), &value) != nil {
				continue
			}
		}
		if f.valid(value) {
			values[f.Key] = value
		}
	}
	return values
}
