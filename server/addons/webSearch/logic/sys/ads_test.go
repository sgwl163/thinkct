package sys

import (
	"context"
	"encoding/json"
	"github.com/gogf/gf/v2/util/gconv"
	"hotgo/addons/webSearch/model/input/sysin"
	"strings"
	"testing"
)

func TestAdMatchAndRank(t *testing.T) {
	keys := []sysin.AdKey{{Id: 1, Text: "ＡＢＣ", Mode: "phrase", Priority: 10}, {Id: 2, Text: "ABC  设计", Mode: "exact"}, {Id: 3, Text: "免费", Mode: "phrase", Negative: true}}
	if !cleanKeys(keys) {
		t.Fatal(keys)
	}
	if k, _ := matchWord("abc 设计", keys); k.Id != 2 {
		t.Fatal(k)
	}
	if k, _ := matchWord("免费 abc", keys); k.Id != 0 {
		t.Fatal(k)
	}
	makeAd := func(id, owner int64, slot string, k int) *candidate {
		return &candidate{id: id, owner: owner, ad: sysin.Sponsored{Slot: slot}, key: keys[k]}
	}
	a, b, c, d := makeAd(1, 4, "top", 0), makeAd(2, 3, "top", 1), makeAd(3, 3, "side", 1), makeAd(4, 4, "side", 1)
	rankAds([]*candidate{d, c, b, a})
	if !b.selected || a.selected || c.selected || !d.selected || a.rank != 2 || d.rank != 2 || c.rank != 1 {
		t.Fatal(a, b, c, d)
	}
	results := []sysin.SearchResult{{URL: "https://other.example"}, {URL: "https://EXAMPLE.com/a"}}
	if organicPosition("example.com", results) != 2 || organicPosition("test.example", results) != 0 {
		t.Fatal("organic position")
	}
}
func TestAdPrivacyAndValidation(t *testing.T) {
	a := &sysin.AdApplication{RequestId: "01234567-1234-4567-8123-123456789abc", Brand: "示例", Contact: "demo@example.com", Website: "https://example.com/", Consent: true, Slot: "both"}
	if !validApplication(a) {
		t.Fatal("valid application")
	}
	a.Consent = false
	if validApplication(a) {
		t.Fatal("consent")
	}
	for _, s := range []string{"http://example.com", "https://user@example.com", "https://other.example/", "https://127.0.0.1"} {
		if adURL(s, "example.com") {
			t.Fatal(s)
		}
	}
	if !adURL("https://example.com/", "example.com") {
		t.Fatal("host")
	}
	ad := sysin.Sponsored{Icon: "before"}
	before := assetHash(ad)
	ad.Icon = "after"
	if assetHash(ad) == before {
		t.Fatal("review hash")
	}
	o := sysin.AdSettings{}
	if slotOpen(o, "top") || o.ApplyOpen || collecting(o) {
		t.Fatal("unsafe defaults")
	}
	o.EventOpen = true
	t.Setenv("WEBSEARCH_ANALYTICS_KEY", "")
	if collecting(o) {
		t.Fatal("missing key")
	}
	t.Setenv("WEBSEARCH_ANALYTICS_KEY", strings.Repeat("x", 32))
	if !collecting(o) {
		t.Fatal("missing collection")
	}
	b, _ := json.Marshal(gconv.Map(o))
	if !strings.Contains(string(b), `"eventOpen":true`) {
		t.Fatal(string(b))
	}
	for _, q := range []string{"demo@example.com", "密码 123", "https://example.com/"} {
		if label, _ := queryLabel(q, nil); label != "" {
			t.Fatal(label)
		}
	}
}
func TestAdSearchBoundaries(t *testing.T) {
	for _, in := range []*sysin.SearchInp{{Page: 2}, {Page: 1, Site: "example.com"}, {Page: 1, Period: "day"}} {
		result := &sysin.SearchModel{Results: []sysin.SearchResult{{ID: "3"}}, Total: 2}
		before, _ := json.Marshal(result)
		if sponsored(context.Background(), in, result) != nil {
			t.Fatal(in)
		}
		after, _ := json.Marshal(result)
		if string(before) != string(after) {
			t.Fatal("organic changed")
		}
	}
}

func TestLeadContactAndWebsite(t *testing.T) {
	for _, s := range []string{"(010) 1234-5678", "+1.123.456", "123456"} {
		if !validContact(s) {
			t.Errorf("phone rejected: %q", s)
		}
	}
	for _, s := range []string{"------", "(123) 45", "test@bad", "123456\n"} {
		if validContact(s) {
			t.Errorf("invalid contact accepted: %q", s)
		}
	}
	a := &sysin.AdApplication{RequestId: "01234567-1234-4567-8123-123456789abc", Brand: "demo", Contact: "123456", Consent: true, Slot: "side"}
	for _, s := range []string{"http://example.com", "https://example.com/a b", "https://example.local", "https://example.com:8080", "%"} {
		a.Website = s
		if validApplication(a) {
			t.Errorf("invalid website accepted: %q", s)
		}
	}
}
