package sys

import (
	"context"
	"crypto/sha256"
	"fmt"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/model/input/sysin"
	"hotgo/internal/library/contexts"
	"slices"
	"strings"
	"time"
)

func planKeys(ctx context.Context, id, v int64) ([]sysin.AdKey, error) {
	list := []sysin.AdKey{}
	e := g.DB().Model(adWords).Ctx(ctx).Fields("id,text,mode,negative,priority").Where("campaign_id=? AND version=?", id, v).OrderAsc("id").Scan(&list)
	if isNoRows(e) {
		e = nil
	}
	return list, e
}
func cleanKeys(keys []sysin.AdKey) bool {
	if len(keys) > 100 {
		return false
	}
	seen := map[string]bool{}
	for i := range keys {
		k := &keys[i]
		k.Text = strings.ToLower(normalizeSearchText(k.Text))
		code := fmt.Sprintf("%t:%s:%s", k.Negative, k.Mode, k.Text)
		if k.Text == "" || !adText(k.Text, 100) || seen[code] || (k.Mode != "exact" && k.Mode != "phrase") {
			return false
		}
		seen[code] = true
	}
	return true
}
func editKeys(route string, keys []sysin.AdKey, in *adInput) ([]sysin.AdKey, error) {
	if route == "keywords/delete" {
		if len(in.Ids) == 0 {
			return nil, invalidAd
		}
		before := len(keys)
		keys = slices.DeleteFunc(keys, func(k sysin.AdKey) bool { return slices.Contains(in.Ids, k.Id) })
		if before-len(keys) != len(in.Ids) {
			return nil, invalidAd
		}
		return keys, nil
	}
	if len(in.Keywords) > 0 {
		if route != "keywords/edit" || in.Id != 0 || in.Text != "" || len(keys)+len(in.Keywords) > 100 {
			return nil, invalidAd
		}
		for _, key := range in.Keywords {
			if key.Id != 0 {
				return nil, invalidAd
			}
		}
		return append(keys, in.Keywords...), nil
	}
	k := sysin.AdKey{Text: in.Text, Mode: in.Mode, Negative: in.Negative, Priority: in.Priority}
	if in.Id == 0 {
		return append(keys, k), nil
	}
	for i, item := range keys {
		if item.Id == in.Id {
			keys[i] = k
			return keys, nil
		}
	}
	return nil, invalidAd
}
func changePlan(ctx context.Context, route string, in *adInput, o sysin.AdSettings) (g.Map, error) {
	id := in.Id
	keywordChange := strings.HasPrefix(route, "keywords/")
	if keywordChange {
		id = in.CampaignId
	}
	var r gdb.Record
	var e error
	var keys []sysin.AdKey
	if id != 0 {
		r, e = g.DB().GetOne(ctx, `SELECT c.*,a.brand,a.host,`+officialFlag+` AS official,a.icon_path owner_icon,a.version owner_version,a.status owner_status FROM `+adJoin+` WHERE c.id=? FOR UPDATE`, id)
		if e != nil || len(r) == 0 || r["version"].Int64() != in.Version || r["status"].String() == "archived" {
			return nil, invalidAd
		}
		keys, e = planKeys(ctx, id, in.Version)
		if e != nil {
			return nil, e
		}
	} else if route != "campaigns/edit" {
		return nil, invalidAd
	}
	data := g.Map{}
	v := in.Version
	if route == "campaigns/edit" || route == "campaigns/copy" || keywordChange {
		switch {
		case keywordChange:
			keys, e = editKeys(route, keys, in)
			if e != nil {
				return nil, e
			}
		case route == "campaigns/copy":
			id = 0
			for _, f := range []string{"advertiser_id", "slot", "title", "description", "url", "icon_path", "image_path", "priority", "start_at", "end_at"} {
				data[f] = r[f]
			}
		default:
			owner, e := g.DB().GetOne(ctx, "SELECT host FROM "+adOwners+" WHERE id=? FOR UPDATE", in.AdvertiserId)
			if e != nil || len(owner) == 0 {
				return nil, invalidAd
			}
			start, es := time.Parse(time.RFC3339, in.StartAt)
			end, ee := time.Parse(time.RFC3339, in.EndAt)
			if es != nil || ee != nil || !end.After(start) || !adURL(in.Url, owner["host"].String()) || !adText(in.Title, 120) || strings.TrimSpace(in.Title) == "" || !adText(in.Description, 300) || (in.Slot != "top" && in.Slot != "side") || !allowedAsset(ctx, in.ImagePath, r["image_path"].String()) || !allowedAsset(ctx, in.IconPath, r["icon_path"].String()) {
				return nil, invalidAd
			}
			data = g.Map{"advertiser_id": in.AdvertiserId, "slot": in.Slot, "title": in.Title, "description": in.Description, "url": in.Url, "priority": in.Priority, "start_at": utcTimestamp(start), "end_at": utcTimestamp(end), "image_path": in.ImagePath, "icon_path": in.IconPath}
			keys = in.Keywords
		}
		if !cleanKeys(keys) {
			return nil, invalidAd
		}
		v++
		if id == 0 {
			v = 1
		}
		data["version"] = v
		data["status"] = "draft"
		data["enabled"] = 0
		data["approved_version"] = 0
		data["reviewer_id"] = 0
		data["reviewed_at"] = nil
		data["reason"] = ""
		data["asset_hash"] = ""
		if id == 0 {
			id, e = g.DB().Model(adPlans).Ctx(ctx).Data(data).InsertAndGetId()
		} else {
			_, e = g.DB().Model(adPlans).Ctx(ctx).Where("id", id).Data(data).Update()
		}
		if e != nil {
			return nil, e
		}
		for _, k := range keys {
			_, e = g.DB().Model(adWords).Ctx(ctx).Data(g.Map{"campaign_id": id, "version": v, "text": k.Text, "negative": k.Negative, "mode": k.Mode, "priority": k.Priority}).Insert()
			if e != nil {
				return nil, e
			}
		}
	} else {
		data, e = planTransition(route, in, r, keys, o, contexts.GetUserId(ctx), time.Now())
		if e != nil {
			return nil, e
		}
		_, e = g.DB().Model(adPlans).Ctx(ctx).Where("id", id).Data(data).Update()
	}
	return g.Map{"id": id, "version": v}, e
}
func adPreview(ctx context.Context, in *adInput, o sysin.AdSettings) (g.Map, error) {
	r, e := g.DB().GetOne(ctx, `SELECT c.*,a.brand,a.host,`+officialFlag+` AS official,a.icon_path owner_icon,a.version owner_version,a.status owner_status FROM `+adJoin+` WHERE c.id=?`, in.Id)
	if e != nil || len(r) == 0 {
		return nil, invalidAd
	}
	ad := adFromRow(r, o)
	publicAssets(ctx, &ad)
	out := g.Map{"ad": ad, "matched": false, "rank": 0}
	q, _ := queryLabel(in.Query, nil)
	if q == "" {
		out["reason"] = "输入测试词可检查匹配情况和候选排名，请勿填写敏感信息"
		return out, nil
	}
	keys, e := planKeys(ctx, in.Id, r["version"].Int64())
	if e != nil {
		return nil, e
	}
	key, reason := matchWord(q, keys)
	if reason != "" {
		out["keywordReason"] = reason
	} else {
		out["keyword"] = key.Text
		out["mode"] = key.Mode
		out["keywordPriority"] = key.Priority
		out["campaignPriority"] = r["priority"].Int()
	}
	now := utcTimestamp(time.Now())[:19]
	switch {
	case in.Viewport == "mobile" && ad.Slot == "side":
		out["reason"] = "手机端不展示右栏广告"
	case !o.DeliveryOpen:
		out["reason"] = "投放总开关已关闭"
	case !slotOpen(o, ad.Slot):
		out["reason"] = "该广告位已关闭"
	case r["owner_status"].Int() != 1:
		out["reason"] = "广告主已停用"
	case r["status"].String() != "approved" || r["approved_version"].Int64() != r["version"].Int64() || r["owner_version"].Int64() != r["advertiser_version"].Int64():
		out["reason"] = "当前版本尚未审核通过"
	case !r["enabled"].Bool():
		out["reason"] = "计划未启用"
	case r["start_at"].String() > now:
		out["reason"] = "投放档期尚未开始"
	case r["end_at"].String() <= now:
		out["reason"] = "投放档期已结束"
	case reason != "":
		out["reason"] = reason
	default:
		pool, e := adCandidates(ctx, q, o)
		if e != nil {
			return nil, e
		}
		explainCandidate(out, in.Id, pool)
	}
	return out, nil
}

func explainCandidate(out g.Map, id int64, pool []*candidate) {
	var target *candidate
	for _, v := range pool {
		if v.id == id {
			target = v
			break
		}
	}
	if target == nil {
		out["reason"] = "版本或素材不可投放"
		return
	}
	count := 0
	duplicate := false
	for _, v := range pool {
		if v.ad.Slot == target.ad.Slot {
			count++
		} else if v.selected && v.owner == target.owner && v.ad.Slot == "top" {
			duplicate = true
		}
	}
	out["candidateCount"] = count
	out["rank"] = target.rank
	out["matched"] = target.selected
	switch {
	case target.selected:
		out["reason"] = "本次模拟已入选，实际展示还需搜索第一页有自然结果且未筛选站点或时间"
	case duplicate:
		out["reason"] = "同一广告主已入选顶部，右栏不重复展示"
	default:
		out["reason"] = "该广告位已由排名更高的计划入选"
	}
}

func assetHash(ad sysin.Sponsored) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(ad.Icon+"\n"+ad.Image+"\n"+ad.Url)))
}

func planTransition(route string, in *adInput, r gdb.Record, keys []sysin.AdKey, o sysin.AdSettings, reviewer int64, now time.Time) (g.Map, error) {
	data := g.Map{}
	v := in.Version
	state := r["status"].String()
	enabled := r["enabled"].Bool()
	if state == "archived" || r["version"].Int64() != v {
		return nil, invalidAd
	}
	ad := adFromRow(r, o)
	hash := assetHash(ad)
	ready := strings.TrimSpace(ad.Description) != "" && adURL(ad.Url, ad.Host) && r["owner_status"].Int() == 1 && r["start_at"].String() != "" && r["end_at"].String() > utcTimestamp(now)[:19] && slices.ContainsFunc(keys, func(k sysin.AdKey) bool { return !k.Negative })
	bound := r["advertiser_version"].Int64() == r["owner_version"].Int64() && r["asset_hash"].String() == hash
	switch route {
	case "campaigns/submit":
		if !ready || (state != "draft" && state != "rejected") {
			return nil, invalidAd
		}
		data = g.Map{"status": "pending", "advertiser_version": r["owner_version"], "asset_hash": hash, "reason": "", "reviewer_id": 0, "reviewed_at": nil}
	case "campaigns/approve", "campaigns/reject":
		if state != "pending" {
			return nil, invalidAd
		}
		data = g.Map{"reviewer_id": reviewer, "reviewed_at": utcTimestamp(now), "enabled": 0}
		if route == "campaigns/approve" {
			if !ready || !bound {
				return nil, invalidAd
			}
			data["status"] = "approved"
			data["approved_version"] = v
		} else {
			if strings.TrimSpace(in.Reason) == "" || !adText(in.Reason, 500) {
				return nil, invalidAd
			}
			data["status"] = "rejected"
			data["reason"] = in.Reason
		}
	case "campaigns/pause":
		if !enabled {
			return nil, invalidAd
		}
		data["enabled"] = 0
	case "campaigns/resume":
		if !ready || !bound || state != "approved" || enabled || r["approved_version"].Int64() != v {
			return nil, invalidAd
		}
		data["enabled"] = 1
	case "campaigns/archive":
		data = g.Map{"status": "archived", "enabled": 0}
	default:
		return nil, invalidAd
	}
	return data, nil
}
