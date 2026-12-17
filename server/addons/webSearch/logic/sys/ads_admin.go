package sys

import (
	"context"
	"encoding/json"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"hotgo/addons/webSearch/model/input/sysin"
	"hotgo/internal/library/contexts"
	"strings"
	"time"
)

type adInput = sysin.AdInput

func (adService) Admin(ctx context.Context, route string, in *adInput) (out g.Map, err error) {
	if contexts.GetUserId(ctx) <= 0 {
		return nil, invalidAd
	}
	defer func() {
		if err != nil && err != invalidAd {
			out = nil
			err = adUnavailable
		}
	}()
	page, action, _ := strings.Cut(route, "/")
	o, e := readOptions(ctx)
	if e != nil {
		return nil, e
	}
	switch route {
	case "settings/list":
		return gconv.Map(o), nil
	case "settings/update":
		if !adText(in.Contact, 150) || !allowedAsset(ctx, in.DefaultIconPath, o.DefaultIconPath) {
			return nil, invalidAd
		}
		b, _ := json.Marshal(in.AdSettings)
		e = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
			_, saveErr := g.DB().Exec(ctx, `INSERT INTO `+adOptions+` (id,options_json) VALUES (1,?) ON DUPLICATE KEY UPDATE options_json=?`, string(b), string(b))
			if saveErr == nil && in.DefaultIconPath != o.DefaultIconPath {
				_, saveErr = g.DB().Exec(ctx, `UPDATE `+adJoin+` SET c.status='draft',c.enabled=0,c.approved_version=0,c.reviewer_id=0,c.reviewed_at=NULL WHERE c.icon_path='' AND a.icon_path='' AND c.status IN ('pending','approved')`)
			}
			return saveErr
		})
		return g.Map{}, e
	case "overview/list":
		return adOverview(ctx, o)
	case "applications/contact":
		r, e := g.DB().GetOne(ctx, "SELECT contact,keywords,notes,note AS followUp FROM "+adLeads+" WHERE id=?", in.Id)
		if e != nil || len(r) == 0 {
			return nil, invalidAd
		}
		return r.Map(), nil
	case "campaigns/preview", "campaigns/explain":
		return adPreview(ctx, in, o)
	}
	if action == "list" || action == "view" {
		return adList(ctx, page, in, action == "view", o)
	}
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var e error
		switch page {
		case "applications":
			out, e = processLead(ctx, action, in)
		case "advertisers":
			out, e = saveOwner(ctx, action, in)
		case "campaigns", "keywords":
			out, e = changePlan(ctx, route, in, o)
		default:
			return invalidAd
		}
		return e
	})
	return
}
func allowedAsset(ctx context.Context, p, old string) bool {
	if p == "" || adImageURL(p) {
		return true
	}
	if assetID(ctx, p, p != old) == 0 {
		return false
	}
	_, _, err := readAdImage(ctx, p)
	return err == nil
}
func processLead(ctx context.Context, action string, in *adInput) (g.Map, error) {
	r, e := g.DB().GetOne(ctx, "SELECT id,slot,status,campaign_id,cleared_at FROM "+adLeads+" WHERE id=? FOR UPDATE", in.Id)
	if e != nil || len(r) == 0 {
		return nil, invalidAd
	}
	id := r["campaign_id"].Int64()
	if action == "convert" && id > 0 {
		return g.Map{"campaignId": id}, nil
	}
	if action == "clear" {
		_, e = g.DB().Exec(ctx, "UPDATE "+adLeads+" SET "+eraseLead+" WHERE id=?", in.Id)
		return g.Map{}, e
	}
	if !r["cleared_at"].IsEmpty() || r["status"].String() == "closed" || id > 0 || !adText(in.Note, 1000) {
		return nil, invalidAd
	}
	data := g.Map{"status": "following"}
	switch action {
	case "claim":
		if in.OwnerId <= 0 {
			in.OwnerId = contexts.GetUserId(ctx)
		}
		data["owner_id"] = in.OwnerId
	case "follow", "close":
		if in.Note != "" {
			data["note"] = in.Note
		}
		if action == "close" {
			data["status"] = "closed"
			data["closed_at"] = utcTimestamp(time.Now())
		}
	case "convert":
		owner, e := g.DB().GetOne(ctx, "SELECT brand,host,version FROM "+adOwners+" WHERE id=? FOR UPDATE", in.AdvertiserId)
		if e != nil || len(owner) == 0 {
			return nil, invalidAd
		}
		slot := r["slot"].String()
		if slot == "both" {
			slot = "top"
		}
		id, e = g.DB().Model(adPlans).Ctx(ctx).Data(g.Map{"advertiser_id": in.AdvertiserId, "advertiser_version": owner["version"], "slot": slot, "title": owner["brand"], "url": "https://" + owner["host"].String() + "/"}).InsertAndGetId()
		if e != nil {
			return nil, e
		}
		data = g.Map{"status": "converted", "campaign_id": id, "advertiser_id": in.AdvertiserId, "closed_at": utcTimestamp(time.Now())}
	default:
		return nil, invalidAd
	}
	_, e = g.DB().Model(adLeads).Ctx(ctx).Where("id", in.Id).Data(data).Update()
	return g.Map{"campaignId": id}, e
}
func saveOwner(ctx context.Context, action string, in *adInput) (g.Map, error) {
	var r gdb.Record
	var e error
	if in.Id != 0 {
		r, e = g.DB().GetOne(ctx, "SELECT * FROM "+adOwners+" WHERE id=? FOR UPDATE", in.Id)
		if e != nil || len(r) == 0 || in.Version != r["version"].Int64() {
			return nil, invalidAd
		}
	}
	if action == "status" {
		if in.Id <= 0 || (in.Status != "1" && in.Status != "2") {
			return nil, invalidAd
		}
		_, e = g.DB().Exec(ctx, "UPDATE "+adOwners+" SET status=? WHERE id=?", in.Status, in.Id)
		return g.Map{}, e
	}
	in.Host = strings.ToLower(strings.TrimSpace(in.Host))
	if !adHost(in.Host) || !adText(in.Brand, 100) || strings.TrimSpace(in.Brand) == "" || !adText(in.ContactOwner, 100) || !allowedAsset(ctx, in.IconPath, r["icon_path"].String()) {
		return nil, invalidAd
	}
	data := g.Map{"brand": in.Brand, "host": in.Host, "icon_path": in.IconPath, "contact_owner": in.ContactOwner}
	id := in.Id
	if id == 0 {
		id, e = g.DB().Model(adOwners).Ctx(ctx).Data(data).InsertAndGetId()
	} else {
		changed := r["host"].String() != in.Host || r["brand"].String() != in.Brand
		if changed {
			data["official"] = 0
		}
		if err := rebindOfficial(ctx, id, in.Version, changed); err != nil {
			return nil, err
		}
		data["version"] = in.Version + 1
		_, e = g.DB().Model(adOwners).Ctx(ctx).Where("id", id).Data(data).Update()
		if e == nil {
			_, e = g.DB().Exec(ctx, `UPDATE `+adPlans+` SET status='draft',enabled=0,approved_version=0,reviewer_id=0,reviewed_at=NULL WHERE advertiser_id=? AND status IN ('approved','pending')`, id)
		}
	}
	return g.Map{"id": id}, e
}
