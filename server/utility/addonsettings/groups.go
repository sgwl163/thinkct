package addonsettings

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/gogf/gf/v2/errors/gerror"
)

// Settings is the normalized grouped representation used by manifests.
type Settings []Group

type Group struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	Tip    string `json:"tip,omitempty"`
	Fields Fields `json:"-"`
}

func (g Group) MarshalJSON() ([]byte, error) {
	type fieldJSON struct {
		Key      string   `json:"key"`
		Name     string   `json:"name"`
		Type     string   `json:"type"`
		Value    any      `json:"value"`
		Required bool     `json:"required,omitempty"`
		Tip      string   `json:"tip,omitempty"`
		Options  []Option `json:"options,omitempty"`
	}
	fields := make([]fieldJSON, 0, len(g.Fields))
	for _, f := range g.Fields {
		fields = append(fields, fieldJSON{Key: f.Key, Name: f.Label, Type: f.Type, Value: f.Default, Required: f.Required, Tip: f.Help, Options: f.Options})
	}
	return json.Marshal(struct {
		Key    string      `json:"key"`
		Name   string      `json:"name"`
		Tip    string      `json:"tip,omitempty"`
		Fields []fieldJSON `json:"fields"`
	}{g.Key, g.Name, g.Tip, fields})
}

type groupField struct {
	Key      string   `json:"key"`
	Name     string   `json:"name"`
	Type     string   `json:"type"`
	Value    any      `json:"value"`
	Required bool     `json:"required,omitempty"`
	Tip      string   `json:"tip,omitempty"`
	Options  []Option `json:"options,omitempty"`
}

func (s *Settings) UnmarshalJSON(raw []byte) error {
	var entries []json.RawMessage
	if err := json.Unmarshal(raw, &entries); err != nil || entries == nil {
		return gerror.New("插件配置声明格式无效")
	}
	*s = nil
	if len(entries) == 0 {
		return nil
	}
	if string(bytes.TrimSpace(raw)) == "[]" {
		return nil
	}
	var first map[string]json.RawMessage
	if err := json.Unmarshal(entries[0], &first); err != nil {
		return gerror.New("插件配置声明格式无效")
	}
	if _, nested := first["fields"]; nested {
		var wire []struct {
			Key    string       `json:"key"`
			Name   string       `json:"name"`
			Tip    string       `json:"tip,omitempty"`
			Fields []groupField `json:"fields"`
		}
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&wire); err != nil {
			return gerror.New("插件配置声明格式无效")
		}
		for _, g := range wire {
			group := Group{Key: g.Key, Name: g.Name, Tip: g.Tip}
			for _, f := range g.Fields {
				group.Fields = append(group.Fields, Field{Key: f.Key, Label: f.Name, Type: f.Type, Default: f.Value, Required: f.Required, Help: f.Tip, Options: f.Options, Group: g.Name})
			}
			*s = append(*s, group)
		}
		return nil
	}

	var fields Fields
	if err := json.Unmarshal(raw, &fields); err != nil {
		return err
	}
	byName := map[string]int{}
	for _, field := range fields {
		name := strings.TrimSpace(field.Group)
		if name == "" {
			if field.Group != "" {
				return gerror.New("插件配置声明格式无效")
			}
			name = "基本设置"
		}
		idx, ok := byName[name]
		if !ok {
			digest := sha256.Sum256([]byte(name))
			idx = len(*s)
			byName[name] = idx
			*s = append(*s, Group{Key: fmt.Sprintf("legacy_%x", digest[:6]), Name: name})
		}
		field.Group = name
		(*s)[idx].Fields = append((*s)[idx].Fields, field)
	}
	return nil
}

func (s Settings) MarshalJSON() ([]byte, error) {
	type groupJSON struct {
		Key    string       `json:"key"`
		Name   string       `json:"name"`
		Tip    string       `json:"tip,omitempty"`
		Fields []groupField `json:"fields"`
	}
	out := make([]groupJSON, 0, len(s))
	for _, g := range s {
		item := groupJSON{Key: g.Key, Name: g.Name, Tip: g.Tip, Fields: make([]groupField, 0, len(g.Fields))}
		for _, f := range g.Fields {
			item.Fields = append(item.Fields, groupField{Key: f.Key, Name: f.Label, Type: f.Type, Value: f.Default, Required: f.Required, Tip: f.Help, Options: f.Options})
		}
		out = append(out, item)
	}
	return json.Marshal(out)
}

func (s Settings) Flatten() Fields {
	var fields Fields
	for _, group := range s {
		for _, field := range group.Fields {
			field.Group = group.Name
			fields = append(fields, field)
		}
	}
	return fields
}

func (s Settings) Validate() error {
	if len(s) > 32 {
		return gerror.New("插件配置分组最多支持32组")
	}
	seen := map[string]bool{}
	for _, group := range s {
		key := strings.ToLower(group.Key)
		if !keyPattern.MatchString(group.Key) || seen[key] || !validText(group.Name, 100) || utf8.RuneCountInString(group.Tip) > 500 || len(group.Fields) == 0 {
			return gerror.New("插件配置分组无效或重复")
		}
		seen[key] = true
	}
	return s.Flatten().Validate()
}

func (s Settings) Values(stored map[string]string) map[string]any { return s.Flatten().Values(stored) }
func (s Settings) Filter(values map[string]any) error             { return s.Flatten().Filter(values) }
func (s Settings) CountFields() int {
	n := 0
	for _, g := range s {
		n += len(g.Fields)
	}
	return n
}

func (s Settings) LegacyFields() []LegacyField {
	fields := s.Flatten()
	out := make([]LegacyField, 0, len(fields))
	for _, f := range fields {
		out = append(out, LegacyField{Key: f.Key, Label: f.Label, Group: f.Group, Type: f.Type, Default: f.Default, Required: f.Required, Help: f.Help, Options: f.Options})
	}
	return out
}

type LegacyField struct {
	Key      string   `json:"key"`
	Label    string   `json:"label"`
	Group    string   `json:"group,omitempty"`
	Type     string   `json:"type"`
	Default  any      `json:"default"`
	Required bool     `json:"required,omitempty"`
	Help     string   `json:"help,omitempty"`
	Options  []Option `json:"options,omitempty"`
}

func (s Settings) Clone() Settings {
	out := make(Settings, len(s))
	for i, g := range s {
		out[i] = g
		out[i].Fields = append(Fields(nil), g.Fields...)
		for j := range out[i].Fields {
			out[i].Fields[j].Options = append([]Option(nil), out[i].Fields[j].Options...)
		}
	}
	return out
}
