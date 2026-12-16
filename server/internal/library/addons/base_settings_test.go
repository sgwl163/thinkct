package addons

import (
	"encoding/json"
	"testing"
)

func TestManifestSettings(t *testing.T) {
	const base = `{"format":1,"name":"demo","version":"v1","namespace":"demo_"`
	legacy := NewBase("demo", []byte(base+`}`), Routes{})
	if len(legacy.Manifest().Settings) != 0 {
		t.Fatal("unexpected settings for old manifest")
	}
	plugin := NewBase("demo", []byte(base+`,"settings":[{"key":"general","name":"通用","fields":[{"key":"mode","name":"模式","type":"select","value":"a","options":[{"label":"甲","value":"a"}]}]}]}`), Routes{})
	m := plugin.Manifest()
	m.Settings[0].Name = "changed"
	m.Settings[0].Fields[0].Label = "changed"
	m.Settings[0].Fields[0].Options[0].Value = "changed"
	fresh := plugin.Manifest()
	if fresh.Settings[0].Name != "通用" || fresh.Settings[0].Fields[0].Label != "模式" || fresh.Validate("demo") != nil {
		t.Fatal("caller changed registered settings")
	}
	var bad Manifest
	if err := json.Unmarshal([]byte(base+`,"settings":[{"key":"x","type":"number","label":"数量","default":false}]}`), &bad); err != nil {
		t.Fatal(err)
	}
	if bad.Validate("demo") == nil {
		t.Fatal("manifest ignored invalid setting")
	}
}
