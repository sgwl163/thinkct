package sys

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/model/input/sysin"
)

func TestQueryPrivacy(t *testing.T) {
	t.Setenv("WEBSEARCH_ANALYTICS_KEY", "")
	if qualityKey() != nil {
		t.Fatal("should default to disabled")
	}
	key := []byte(strings.Repeat("k", 32))
	text, hash := queryLabel(" ＡＢＣ　 中文 ", key)
	_, same := queryLabel("abc 中文", key)
	_, other := queryLabel("abc 中文", []byte("another"))
	if text != "abc 中文" || len(hash) != 32 || !bytes.Equal(hash, same) || bytes.Equal(hash, other) {
		t.Fatal("normalization or fingerprint mismatch")
	}
	for _, q := range []string{"a＠example.org", "电话 139 0000 0000", "https://example.org/", "127.0.0.1", "token=abc", "密码 abc"} {
		if text, hash := queryLabel(q, key); text != "" || hash != nil {
			t.Fatal("sensitive term retained")
		}
	}
}

func TestRecordAndAttribution(t *testing.T) {
	in := &sysin.SearchInp{Query: "教程", Page: 1, PageSize: 10}
	result := &sysin.SearchModel{}
	var event g.Map
	save := func(ctx context.Context, row g.Map) error { event = row; return nil }
	recordSearch(t.Context(), in, result, []byte("test"), save)
	if len(result.SearchID) != 32 || event["search_id"] != result.SearchID || event["total"] != int64(0) || event["result_count"] != 0 {
		t.Fatal("empty first page not recorded")
	}
	in.Page = 2
	result = &sysin.SearchModel{Results: []sysin.SearchResult{{ID: "35"}, {ID: "42"}}, Recommendations: []sysin.SearchResult{{ID: "14"}}, Total: 12}
	recordSearch(t.Context(), in, result, []byte("test"), func(context.Context, g.Map) error { return errors.New("offline") })
	if result.SearchID != "" || len(result.Results) != 2 {
		t.Fatal("analytics failure changed response")
	}
	recordSearch(t.Context(), in, result, []byte("test"), save)
	if event["page"] != 2 || event["result_count"] != 2 {
		t.Fatal("pagination")
	}
	encoded := event["result_ids"].(string)
	for _, tc := range []struct {
		source, id string
		position   int
		ok         bool
	}{
		{"organic", "42", 2, true}, {"organic", "42", 1, false}, {"recommendation", "14", 1, true}, {"organic", "14", 1, false}, {"recommendation", "35", 1, false}, {"organic", "0", 0, false}, {"other", "35", 1, false}, {"organic", "42", 21, false},
	} {
		click := &sysin.ClickInp{SearchID: result.SearchID, DocumentID: tc.id, Source: tc.source, Position: tc.position}
		if attributed(click, encoded) != tc.ok {
			t.Errorf("wrong attribution: %+v", tc)
		}
	}
}

func TestRetentionAndWindow(t *testing.T) {
	var calls []string
	err := expireEvents(time.Date(2026, 2, 1, 9, 0, 0, 0, time.FixedZone("+8", 8*3600)), func(table, cutoff string) error {
		if cutoff != "2026-01-02 01:00:00.000" {
			t.Fatal(cutoff)
		}
		calls = append(calls, table)
		if table == clickEvents {
			return errors.New("partial failure")
		}
		return nil
	})
	if err == nil || len(calls) != 2 || calls[1] != searchEvents {
		t.Fatal(calls)
	}
	if _, err := (&sSysSearch{}).Quality(t.Context(), 31); err == nil {
		t.Fatal("unbounded window")
	}
}
