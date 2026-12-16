package sys

import (
	"testing"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/model/input/sysin"
)

func TestCampaignReviewLifecycle(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	row := gdb.Record{}
	apply := func(fields g.Map) {
		for key, value := range fields {
			row[key] = g.NewVar(value)
		}
	}
	apply(g.Map{"status": "draft", "version": 1, "owner_version": 2, "owner_status": 1, "host": "example.com", "url": "https://example.com/", "description": "demo", "start_at": "2026-01-01 00:00:00", "end_at": "2026-01-02 00:00:00"})
	in := &adInput{Version: 1}
	o := sysin.AdSettings{}
	keys := []sysin.AdKey{{Text: "demo", Mode: "exact"}}
	step := func(action string, ok bool) {
		t.Helper()
		fields, err := planTransition("campaigns/"+action, in, row, keys, o, 42, now)
		if (err == nil) != ok {
			t.Fatalf("state=%s action=%s expected success=%v, got %v", row["status"], action, ok, err)
		}
		if ok {
			apply(fields)
		}
	}
	step("approve", false)
	step("submit", true)
	step("reject", false)
	in.Reason = "需复核"
	step("reject", true)
	step("submit", true)
	o.DefaultIconPath = "attachment/new.png"
	step("approve", false)
	o.DefaultIconPath = ""
	apply(g.Map{"owner_version": 3})
	step("approve", false)
	apply(g.Map{"owner_version": 2})
	step("approve", true)
	if row["enabled"].Bool() || row["reviewer_id"].Int() != 42 {
		t.Fatal("approval must record reviewer and await activation")
	}
	step("resume", true)
	step("pause", true)
	in.Version = 2
	step("resume", false)
	in.Version = 1
	now = now.Add(24 * time.Hour)
	step("resume", false)
	step("archive", true)
	step("submit", false)
}
