package addonsettings

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestSettingsRoundTrip(t *testing.T) {
	var fs Fields
	if err := json.Unmarshal([]byte(`[
 {"key":"title","label":"标题","type":"text","required":true,"default":"初始标题"},
 {"key":"intro","label":"简介","type":"textarea","default":""},
 {"key":"enabled","label":"启用","type":"switch","default":true},
 {"key":"limit","label":"数量","type":"number","default":10},
 {"key":"mode","label":"模式","type":"select","default":"a","options":[{"label":"甲","value":"a"},{"label":"乙","value":"b"}]}
 ]`), &fs); err != nil {
		t.Fatal(err)
	}
	if err := fs.Validate(); err != nil {
		t.Fatal(err)
	}
	defaults := fs.Values(nil)
	if got := fs.Values(map[string]string{"legacy": "ignored", "enabled": "wrong", "mode": "removed", "limit": "2.3"}); !reflect.DeepEqual(got, defaults) {
		t.Fatal(got)
	}
	input := map[string]any{"title": "新标题", "intro": "a\nb", "enabled": false, "limit": json.Number("0"), "mode": "b"}
	if err := fs.Filter(input); err != nil {
		t.Fatal(err)
	}
	saved := map[string]string{}
	for k, v := range input {
		saved[k] = Encode(v)
	}
	input["limit"] = float64(0)
	if got := fs.Values(saved); !reflect.DeepEqual(got, input) {
		t.Fatal(got)
	}
	for key, bad := range map[string]any{"title": "  ", "intro": strings.Repeat("字", 501), "enabled": "true", "limit": 2.5, "mode": "c", "unknown": true} {
		values := fs.Values(saved)
		values[key] = bad
		if fs.Filter(values) == nil {
			t.Errorf("accepted invalid %s", key)
		}
	}
	delete(input, "enabled")
	if fs.Filter(input) == nil {
		t.Error("accepted partial input")
	}
	input["arbitrary"] = false
	if fs.Filter(input) == nil {
		t.Error("accepted undeclared field")
	}
}

func TestSettingsRejectInvalidManifest(t *testing.T) {
	for _, raw := range []string{
		`null`,
		`[{"key":"value","label":"值","type":"text","default":"","secret":true}]`,
		`[{"key":"apiKey","label":"值","type":"text","default":""}]`,
		`[{"key":"field","label":"密码","type":"text","default":""}]`,
		`[{"key":"value","label":"值","type":"password","default":""}]`,
		`[{"key":"value","label":"值","type":"switch","default":"false"}]`,
		`[{"key":"value","label":"值","type":"text"}]`,
		`[{"key":"a.b","label":"值","type":"text","default":""}]`,
		`[{"key":"a","label":"值","type":"text","default":""},{"key":"A","label":"值","type":"text","default":""}]`,
		`[{"key":"value","label":"值","type":"select","default":"a","options":[{"label":"甲","value":"b"}]}]`,
	} {
		var fields Fields
		if json.Unmarshal([]byte(raw), &fields) == nil && fields.Validate() == nil {
			t.Errorf("accepted invalid manifest: %s", raw)
		}
	}
}
