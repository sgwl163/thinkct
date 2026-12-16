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
 {"key":"mode","label":"模式","group":"高级设置","type":"select","default":"a","options":[{"label":"甲","value":"a"},{"label":"乙","value":"b"}]}
 ]`), &fs); err != nil {
		t.Fatal(err)
	}
	if err := fs.Validate(); err != nil {
		t.Fatal(err)
	}
	if fs[0].Group != "" || fs[4].Group != "高级设置" {
		t.Fatalf("unexpected setting groups: %+v", fs)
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

func TestGroupedSettingsAndLegacyCompatibility(t *testing.T) {
	var grouped Settings
	raw := `[{"key":"general","name":"通用","tip":"说明","fields":[{"key":"title","name":"标题","type":"text","value":"默认","tip":"提示"}]}]`
	if err := json.Unmarshal([]byte(raw), &grouped); err != nil {
		t.Fatal(err)
	}
	if err := grouped.Validate(); err != nil {
		t.Fatal(err)
	}
	if grouped[0].Key != "general" || grouped[0].Fields[0].Label != "标题" || grouped[0].Fields[0].Default != "默认" {
		t.Fatalf("unexpected normalized settings: %+v", grouped)
	}
	values := grouped.Values(nil)
	if values["title"] != "默认" || grouped.Filter(values) != nil {
		t.Fatalf("grouped settings lost flat values: %#v", values)
	}
	encoded, err := json.Marshal(grouped)
	if err != nil || !strings.Contains(string(encoded), `"name":"标题"`) || strings.Contains(string(encoded), `"label":"标题"`) {
		t.Fatalf("unexpected grouped JSON %s (%v)", encoded, err)
	}

	var legacy Settings
	legacyRaw := `[{"key":"a","label":"A","group":"旧组","type":"text","default":"x"},{"key":"b","label":"B","group":"旧组","type":"text","default":"y"},{"key":"c","label":"C","type":"text","default":"z"}]`
	if err := json.Unmarshal([]byte(legacyRaw), &legacy); err != nil {
		t.Fatal(err)
	}
	if err := legacy.Validate(); err != nil {
		t.Fatal(err)
	}
	if len(legacy) != 2 || legacy[0].Name != "旧组" || legacy[1].Name != "基本设置" || legacy[0].Key == "" {
		t.Fatalf("legacy groups not normalized: %+v", legacy)
	}
	if !reflect.DeepEqual(legacy.Values(nil), map[string]any{"a": "x", "b": "y", "c": "z"}) {
		t.Fatal(legacy.Values(nil))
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
		`[{"key":"value","label":"值","group":"  ","type":"text","default":""}]`,
		`[{"key":"value","label":"值","group":"` + strings.Repeat("分", 51) + `","type":"text","default":""}]`,
	} {
		var fields Fields
		if json.Unmarshal([]byte(raw), &fields) == nil && fields.Validate() == nil {
			t.Errorf("accepted invalid manifest: %s", raw)
		}
	}
}
