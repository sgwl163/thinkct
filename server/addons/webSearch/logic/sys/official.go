package sys

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/model/input/sysin"
	"hotgo/addons/webSearch/service"
	"hotgo/internal/library/contexts"
)

type officialInput = sysin.OfficialInput
type officialService struct{}

func init() { service.RegisterSysOfficial(officialService{}) }

var invalidOfficial = errors.New("请核对认证资料、有效期和当前状态，刷新后重试")
var referencePattern = regexp.MustCompile(`^[\p{Han}a-zA-Z0-9._/-]{1,80}$`)

var referenceURL = regexp.MustCompile(`(?i)^(www\.|([\p{Han}\w-]+\.)+([a-z]{2,}|[\p{Han}]{2,}|xn--[\w-]+)(/|$)|\d+(\.\d+){3}(/|$))`)

func (officialService) Admin(ctx context.Context, action string, in *officialInput) (out g.Map, err error) {
	actor := contexts.GetUserId(ctx)
	if actor <= 0 || in == nil {
		return nil, invalidOfficial
	}
	defer func() {
		if err != nil && !errors.Is(err, invalidOfficial) {
			out = nil
			err = errors.New("官网认证服务暂不可用")
		}
	}()
	switch action {
	case "list":
		return officialList(ctx, in)
	case "view":
		row, e := g.DB().GetOne(ctx, "SELECT "+officialFields+",o.method,o.evidence_ref AS `reference`,o.reason FROM "+officialTable+" o WHERE o.id=?", in.Id)
		if e != nil || len(row) == 0 {
			return nil, invalidOfficial
		}
		return officialRow(row), nil
	}
	if in.AdvertiserId <= 0 {
		return nil, invalidOfficial
	}
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// All writes acquire the advertiser lock first, including renewals and profile edits.
		owner, e := tx.GetOne("SELECT id,version,brand,host FROM "+adOwners+" WHERE id=? FOR UPDATE", in.AdvertiserId)
		if e != nil || len(owner) == 0 {
			return invalidOfficial
		}
		if action == "submit" || action == "renew" {
			// Issue and activate the new record atomically, without a second admin request.
			id, e := submitOfficial(tx, action, in, owner, actor)
			if e != nil {
				return e
			}
			target := *in
			target.Id, target.Version = id, 1
			in, action = &target, "approve"
		}
		row, e := tx.GetOne("SELECT *,UTC_TIMESTAMP() AS current_utc FROM "+officialTable+" WHERE id=? AND advertiser_id=? FOR UPDATE", in.Id, in.AdvertiserId)
		if e != nil || len(row) == 0 {
			return invalidOfficial
		}
		now, e := time.Parse(time.DateTime, row["current_utc"].String())
		if e != nil {
			return e
		}
		data, e := officialTransition(action, in, owner, row, actor, now)
		if e != nil {
			return e
		}
		if action == "approve" {
			// Replacing an active certificate cannot shorten its validity.
			active, e := tx.GetOne("SELECT id,expires_at FROM "+officialTable+" WHERE advertiser_id=? AND status='approved' AND expires_at>UTC_TIMESTAMP() FOR UPDATE", in.AdvertiserId)
			if e != nil && !isNoRows(e) {
				return e
			}
			if len(active) > 0 {
				if !extendsOfficial(active, row["parent_id"].Int64(), data["expires_at"].(string)) {
					return invalidOfficial
				}
				res, e := tx.Exec("UPDATE "+officialTable+" SET status='revoked',version=version+1,revoked_at=UTC_TIMESTAMP(),revoker_id=?,reason='续期后由新认证替代' WHERE id=? AND status='approved'", actor, active["id"].Int64())
				if e != nil {
					return e
				}
				if n, e := res.RowsAffected(); e != nil || n != 1 {
					return invalidOfficial
				}
			}
		}
		if action == "revoke" {
			if _, e = tx.Exec("UPDATE "+officialTable+" SET status='revoked',version=version+1,revoked_at=UTC_TIMESTAMP(),revoker_id=?,reason='原认证已撤销' WHERE parent_id=? AND status='pending'", actor, in.Id); e != nil {
				return e
			}
		}
		res, e := tx.Model(officialTable).Where("id=? AND version=?", in.Id, in.Version).Data(data).Update()
		if e != nil {
			return e
		}
		if n, e := res.RowsAffected(); e != nil || n != 1 {
			return invalidOfficial
		}
		if action != "reject" {
			if _, e = tx.Exec("UPDATE "+adOwners+" SET official=? WHERE id=?", action == "approve", in.AdvertiserId); e != nil {
				return e
			}
		}
		out = g.Map{"id": in.Id, "version": in.Version + 1, "status": data["status"]}
		return nil
	})
	return
}

// Both expiry values are UTC timestamps at MySQL DATETIME precision.
func extendsOfficial(active gdb.Record, parentID int64, expiry string) bool {
	return active["id"].Int64() == parentID && expiry > active["expires_at"].String()
}

func sameOfficialOwner(owner, row gdb.Record) bool {
	return owner["id"].Int64() == row["advertiser_id"].Int64() && owner["version"].Int64() == row["owner_version"].Int64() && owner["host"].String() == row["host"].String() && owner["brand"].String() == row["brand"].String()
}
func validEvidence(method, ref string) bool {
	return (method == "registry" || method == "authorization" || method == "other") && referencePattern.MatchString(ref) && !referenceURL.MatchString(ref) && !strings.Contains(ref, "//") && !strings.Contains(ref, "..")
}
func submitOfficial(tx gdb.TX, action string, in *officialInput, owner gdb.Record, actor int64) (int64, error) {
	if !validEvidence(in.Method, in.Reference) || !adHost(owner["host"].String()) || in.OwnerVersion != owner["version"].Int64() {
		return 0, invalidOfficial
	}
	// An expired approval may be renewed before or after the maintenance pass.
	rows, e := tx.GetAll("SELECT o.*,"+recordState+" AS effective FROM "+officialTable+" o WHERE o.advertiser_id=? AND (o.status='pending' OR ("+validOfficial+") OR o.id=?) FOR UPDATE", in.AdvertiserId, in.Id)
	if e != nil {
		return 0, e
	}
	parent, e := officialParent(action, in, owner, rows)
	if e != nil {
		return 0, e
	}
	return tx.Model(officialTable).Data(g.Map{
		"advertiser_id": in.AdvertiserId, "owner_version": in.OwnerVersion, "submitted_version": in.OwnerVersion,
		"brand": owner["brand"].String(), "host": owner["host"].String(), "parent_id": parent,
		"method": in.Method, "evidence_ref": in.Reference, "applicant_id": actor, "created_at": gdb.Raw("UTC_TIMESTAMP()"),
	}).InsertAndGetId()
}

func officialParent(action string, in *officialInput, owner gdb.Record, rows gdb.Result) (int64, error) {
	parent := int64(0)
	for _, r := range rows {
		state := r["effective"].String()
		if state == "pending" || (state == "approved" && (action != "renew" || r["id"].Int64() != in.Id)) {
			return 0, invalidOfficial
		}
		if action == "renew" && r["id"].Int64() == in.Id && (state == "approved" || state == "expired") && r["version"].Int64() == in.Version && sameOfficialOwner(owner, r) {
			parent = in.Id
		}
	}
	if action == "renew" && parent == 0 || action == "submit" && in.Id != 0 {
		return 0, invalidOfficial
	}
	return parent, nil
}

func officialTransition(action string, in *officialInput, owner, row gdb.Record, actor int64, now time.Time) (g.Map, error) {
	if actor <= 0 || in.Version < 1 || in.Version != row["version"].Int64() || !sameOfficialOwner(owner, row) {
		return nil, invalidOfficial
	}
	state := row["status"].String()
	data := g.Map{"version": in.Version + 1}
	stamp := now.UTC().Format(time.DateTime)
	switch action {
	case "approve", "reject":
		if state != "pending" {
			return nil, invalidOfficial
		}
		data["reviewed_at"], data["reviewer_id"] = stamp, actor
		if action == "approve" {
			end, e := time.Parse(time.RFC3339, in.ExpiresAt)
			if e != nil || !end.Truncate(time.Second).After(now) || end.UTC().Year() > 9999 {
				return nil, invalidOfficial
			}
			data["status"], data["expires_at"] = "approved", end.UTC().Format(time.DateTime)
			return data, nil
		}
		data["status"] = "rejected"
	case "revoke":
		if state != "approved" || row["expires_at"].String() <= stamp {
			return nil, invalidOfficial
		}
		data["status"], data["revoker_id"], data["revoked_at"] = "revoked", actor, stamp
	default:
		return nil, invalidOfficial
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" || !adText(reason, 300) {
		return nil, invalidOfficial
	}
	data["reason"] = reason
	return data, nil
}

func rebindOfficial(ctx context.Context, id, version int64, changed bool) error {
	query := "UPDATE " + officialTable + " SET owner_version=owner_version+1,version=version+1 WHERE advertiser_id=? AND owner_version=? AND status IN ('pending','approved','expired')"
	if changed {
		query = "UPDATE " + officialTable + " SET status='revoked',revoked_at=UTC_TIMESTAMP(),revoker_id=?,reason='品牌或官网主机变更',version=version+1 WHERE advertiser_id=? AND owner_version=? AND status IN ('pending','approved')"
		_, err := g.DB().Exec(ctx, query, contexts.GetUserId(ctx), id, version)
		return err
	}
	_, err := g.DB().Exec(ctx, query, id, version)
	return err
}
func expireOfficial(ctx context.Context) error {
	// Keep the compatibility bit in sync without masking legacy rows that have never been reviewed.
	rows, err := g.DB().GetAll(ctx, "SELECT id,advertiser_id FROM "+officialTable+" WHERE status='approved' AND expires_at<=UTC_TIMESTAMP() ORDER BY expires_at LIMIT 100")
	if err != nil && !isNoRows(err) {
		return err
	}
	for _, r := range rows {
		err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
			id := r["advertiser_id"].Int64()
			if _, err := tx.GetOne("SELECT id FROM "+adOwners+" WHERE id=? FOR UPDATE", id); err != nil && !isNoRows(err) {
				return err
			}
			if _, err := tx.Exec("UPDATE "+officialTable+" SET status='expired',version=version+1 WHERE id=? AND status='approved' AND expires_at<=UTC_TIMESTAMP()", r["id"].Int64()); err != nil {
				return err
			}
			_, err := tx.Exec("UPDATE "+adOwners+" a SET official="+officialFlag+" WHERE a.id=?", id)
			return err
		})
		if err != nil {
			return err
		}
	}
	_, err = g.DB().Exec(ctx, `UPDATE `+officialTable+` SET evidence_ref='',reason='' WHERE status IN ('revoked','expired','rejected') AND COALESCE(revoked_at,expires_at,reviewed_at)<UTC_TIMESTAMP()-INTERVAL 90 DAY AND (evidence_ref<>'' OR reason<>'') LIMIT 500`)
	return err
}
