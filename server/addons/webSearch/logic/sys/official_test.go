package sys

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

func TestOfficialState(t *testing.T) {
	now := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	owner := gdb.Record{"id": g.NewVar(7), "host": g.NewVar("example.com"), "brand": g.NewVar("Demo"), "version": g.NewVar(3)}
	row := gdb.Record{"advertiser_id": owner["id"], "host": owner["host"], "brand": owner["brand"], "owner_version": owner["version"], "version": g.NewVar(1), "status": g.NewVar("pending"), "applicant_id": g.NewVar(8)}
	in := &officialInput{Version: 1, ExpiresAt: "2026-12-16T08:00:00+08:00"}
	step := func(action string, actor int64, ok bool) g.Map {
		t.Helper()
		data, err := officialTransition(action, in, owner, row, actor, now)
		if (err == nil) != ok {
			t.Fatalf("action=%s actor=%d err=%v", action, actor, err)
		}
		return data
	}
	step("approve", 9, false)
	for _, expiry := range []string{"", "invalid", "2026-12-15T23:59:59Z", "2026-12-16T00:00:00.999Z"} {
		in.ExpiresAt = expiry
		step("approve", 8, false)
	}
	in.ExpiresAt = "2026-12-17T08:00:00+08:00"
	if ownApproval := step("approve", 8, true); ownApproval["status"] != "approved" {
		t.Fatalf("admin operation should not require a second administrator: %v", ownApproval)
	}
	step("reject", 8, false)
	in.Reason = "  "
	step("reject", 9, false)
	in.Reason = "核验记录不完整"
	if ownRejection := step("reject", 8, true); ownRejection["status"] != "rejected" {
		t.Fatalf("admin operation should not require a second administrator: %v", ownRejection)
	}
	if rejection := step("reject", 9, true); rejection["status"] != "rejected" {
		t.Fatalf("admin should be able to reject: %v", rejection)
	}
	row["status"] = g.NewVar("pending")
	for _, key := range []string{"brand", "host", "version"} {
		original := owner[key]
		owner[key] = g.NewVar("changed")
		step("approve", 9, false)
		owner[key] = original
	}
	approved := step("approve", 9, true)
	if approved["expires_at"] != "2026-12-17 00:00:00" {
		t.Fatal(approved)
	}
	for k, v := range approved {
		row[k] = g.NewVar(v)
	}
	step("revoke", 9, false)
	in.Version = 2
	step("approve", 9, false)
	in.Reason = " "
	step("revoke", 9, false)
	in.Reason = "授权终止"
	revoked := step("revoke", 9, true)
	if revoked["status"] != "revoked" || revoked["reviewer_id"] != nil {
		t.Fatal(revoked)
	}
	now = now.Add(24 * time.Hour)
	step("revoke", 9, false)
}

func TestOfficialIssuanceAndRenewal(t *testing.T) {
	owner := gdb.Record{"id": g.NewVar(7), "host": g.NewVar("example.com"), "brand": g.NewVar("Demo"), "version": g.NewVar(3)}
	active := gdb.Record{
		"id": g.NewVar(12), "version": g.NewVar(4), "effective": g.NewVar("approved"),
		"advertiser_id": owner["id"], "host": owner["host"], "brand": owner["brand"], "owner_version": owner["version"],
		"expires_at": g.NewVar("2026-12-20 00:00:00"),
	}
	in := &officialInput{AdvertiserId: 7, OwnerVersion: 3, ExpiresAt: "2026-12-21T08:00:00+08:00"}
	if parent, err := officialParent("submit", in, owner, nil); err != nil || parent != 0 {
		t.Fatalf("first certification: parent=%d err=%v", parent, err)
	}
	if _, err := officialParent("submit", in, owner, gdb.Result{active}); err == nil {
		t.Fatal("duplicate certification accepted")
	}
	in.Id, in.Version = 12, 4
	parent, err := officialParent("renew", in, owner, gdb.Result{active})
	if err != nil || parent != 12 {
		t.Fatalf("renewal: parent=%d err=%v", parent, err)
	}
	if extendsOfficial(active, parent, "2026-12-19 00:00:00") || extendsOfficial(active, parent, "2026-12-20 00:00:00") || extendsOfficial(active, 11, "2026-12-21 00:00:00") {
		t.Fatal("renewal must extend the selected active record")
	}
	if !extendsOfficial(active, parent, "2026-12-21 00:00:00") {
		t.Fatal("valid extension rejected")
	}
	active["effective"] = g.NewVar("expired")
	if _, err := officialParent("renew", in, owner, gdb.Result{active}); err != nil {
		t.Fatal("expired certificate should be renewable", err)
	}
	in.Version--
	if _, err := officialParent("renew", in, owner, gdb.Result{active}); err == nil {
		t.Fatal("stale renewal accepted")
	}
	in.Version++
	pending := gdb.Record{"effective": g.NewVar("pending")}
	if _, err := officialParent("renew", in, owner, gdb.Result{active, pending}); err == nil {
		t.Fatal("pending renewal must be resolved first")
	}
}

func TestOfficialPrivacy(t *testing.T) {
	if !validEvidence("registry", "备案/2026-001") {
		t.Fatal("expected internal reference")
	}
	for _, ref := range []string{"", "https://example.com", "../x", "www.example.com", "example.com/proof", "127.0.0.1", strings.Repeat("文", 81)} {
		if validEvidence("other", ref) {
			t.Fatal(ref)
		}
	}
	for _, private := range []string{"evidence_ref", "reason", "method"} {
		if strings.Contains(officialFields, private) {
			t.Fatal(private)
		}
	}
	if strings.Contains(officialFlag, "a.official") || !strings.Contains(officialFlag, "o.expires_at>UTC_TIMESTAMP()") || !strings.Contains(officialFlag, "o.owner_version=a.version") {
		t.Fatal(officialFlag)
	}
	for _, op := range []string{"view", "list", "submit", "approve", "reject", "renew", "revoke"} {
		if _, err := (officialService{}).Admin(context.Background(), op, &officialInput{}); err == nil {
			t.Fatal(op)
		}
	}
}

func TestOfficialOwnerScope(t *testing.T) {
	// Historical, expired records must not block applications for a replacement host.
	for _, part := range []string{"o.advertiser_id=c.id", "o.owner_version=c.version", "BINARY o.brand=BINARY c.brand", "BINARY o.host=BINARY c.host"} {
		if !strings.Contains(ownerState, part) || !strings.Contains(ownerExpiry, part) {
			t.Fatal(part)
		}
	}
	if !strings.Contains(ownerState, legacyOwner) {
		t.Fatal("historical approval treated as unreviewed legacy record")
	}
}
