package sys

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/model/input/sysin"
	"strings"
	"time"
)

const expiringPlans = `c.status='approved' AND c.end_at>UTC_TIMESTAMP() AND c.end_at<=UTC_TIMESTAMP()+INTERVAL 7 DAY`

func adOverview(ctx context.Context, o sysin.AdSettings) (g.Map, error) {
	r, e := g.DB().GetOne(ctx, `SELECT (SELECT COUNT(*) FROM `+adPlans+` c WHERE `+expiringPlans+`) expiring,(SELECT COUNT(*) FROM `+adLeads+` WHERE status='new') pending,(SELECT COUNT(*) FROM `+adPlans+` WHERE status='pending') reviewing,(SELECT COUNT(*) FROM `+adJoin+` WHERE `+activeAd+` AND ((c.slot='top' AND ?) OR (c.slot='side' AND ?))) active,COUNT(*) impressions,COUNT(click_at) clicks FROM `+adEvents+` WHERE impression_at>=UTC_DATE()`, slotOpen(o, "top"), slotOpen(o, "side"))
	if e != nil {
		return nil, e
	}
	out := g.Map{"collecting": collecting(o)}
	for _, k := range []string{"expiring", "pending", "reviewing", "active", "impressions", "clicks"} {
		out[k] = r[k].Int64()
	}
	return out, nil
}

// Hits and visibility can occur on different UTC dates. Aggregate before joining current keyword metadata.
const adDaily = `(SELECT DATE(created_at) day_key,keyword_id,advertiser_id,campaign_id,version,slot,brand,title,candidate_rank,NULLIF(organic_rank,0) organic_rank,0 impressions,0 clicks FROM ` + adEvents + ` WHERE created_at>=? AND created_at<? UNION ALL SELECT DATE(impression_at),keyword_id,advertiser_id,campaign_id,version,slot,brand,title,NULL,NULL,1,click_at IS NOT NULL FROM ` + adEvents + ` WHERE impression_at>=? AND impression_at<?) ev`
const adMetrics = `COUNT(ev.candidate_rank) hits,COALESCE(SUM(ev.impressions),0) impressions,COALESCE(SUM(ev.clicks),0) clicks,COALESCE(AVG(ev.candidate_rank),0) avgRank,COALESCE(SUM(ev.candidate_rank=1),0) firstCount,COALESCE(AVG(ev.organic_rank),0) organicRank`

func adRange(in *adInput) (string, string, error) {
	days := in.Days
	if days == 0 {
		days = 7
	}
	if days != 1 && days != 7 && days != 30 {
		return "", "", invalidAd
	}
	today := time.Now().UTC().Truncate(24 * time.Hour)
	end := today
	var e error
	if in.To != "" {
		end, e = time.Parse(time.DateOnly, in.To)
		if e != nil {
			return "", "", invalidAd
		}
	}
	start := end.AddDate(0, 0, 1-days)
	if in.From != "" {
		start, e = time.Parse(time.DateOnly, in.From)
	}
	if e != nil || end.Before(start) || end.Sub(start) >= 30*24*time.Hour {
		return "", "", invalidAd
	}
	return start.Format(time.DateOnly), end.AddDate(0, 0, 1).Format(time.DateOnly), nil
}
func adList(ctx context.Context, page string, in *adInput, view bool, o sysin.AdSettings) (g.Map, error) {
	if view && in.Id <= 0 {
		return nil, invalidAd
	}
	if in.Page < 1 {
		in.Page = 1
	}
	if in.PageSize < 1 {
		in.PageSize = 20
	}
	if in.PageSize > 100 || in.Page > 100000 {
		return nil, invalidAd
	}
	var args []any
	where := " WHERE 1=1"
	filter := func(col string, val any) { where += " AND " + col + " ?"; args = append(args, val) }
	var fields, source, keyword, group string
	order := "id DESC"
	alias := "c"
	status := "c.status"
	switch page {
	case "applications":
		source = adLeads + " c"
		fields = `c.id,c.brand,c.website,c.slot,IF(c.contact='','','***') contact,c.status,c.owner_id ownerId,c.created_at createdAt,c.updated_at updatedAt,c.campaign_id campaignId,c.receipt`
		keyword = "c.brand"
		if in.OwnerId > 0 {
			filter("c.owner_id=", in.OwnerId)
		}
		if in.From != "" {
			filter("c.created_at>=", in.From)
		}
		if in.To != "" {
			d, e := time.Parse(time.DateOnly, in.To)
			if e != nil {
				return nil, invalidAd
			}
			filter("c.created_at<", d.AddDate(0, 0, 1).Format(time.DateOnly))
		}
	case "advertisers":
		source = adOwners + " c"
		fields = `c.id,c.brand,c.host,` + officialColumns + `,c.icon_path iconPath,c.contact_owner contactOwner,c.status,c.version`
		keyword = "c.brand"
	case "campaigns":
		source = adJoin
		fields = `c.id,c.advertiser_id advertiserId,a.brand,c.title,c.description,c.slot,c.url,c.icon_path iconPath,c.image_path imagePath,c.priority,c.version,c.status,c.enabled,c.reason,c.reviewer_id reviewerId,c.start_at startAt,c.end_at endAt,c.reviewed_at reviewedAt`
		keyword = "c.title"
		if !view && in.Expiring {
			where += " AND " + expiringPlans
			order = "c.end_at ASC,c.id ASC"
		}
	case "keywords", "reports":
		from, to, e := adRange(in)
		if e != nil {
			return nil, e
		}
		args = []any{from, to, from, to}
		keyword = "k.text"
		if in.KeywordId > 0 {
			filter("k.id=", in.KeywordId)
		}
		if page == "reports" {
			alias = "ev"
			status = ""
			fields = `ev.day_key date,ev.campaign_id campaignId,ev.advertiser_id advertiserId,ev.version,ev.brand,ev.title,ev.slot,k.id keywordId,k.text,k.negative,k.mode,` + adMetrics
			source = adDaily + ` JOIN ` + adWords + ` k ON k.id=ev.keyword_id`
			group = ` GROUP BY ev.day_key,ev.campaign_id,ev.advertiser_id,ev.version,ev.brand,ev.title,ev.slot,k.id,k.text,k.negative,k.mode`
			order = "date DESC,keywordId DESC"
			if in.Daily {
				fields = "ev.day_key AS date," + adMetrics
				group = " GROUP BY ev.day_key"
				order = "ev.day_key DESC"
			}
		} else {
			source = adJoin + ` JOIN ` + adWords + ` k ON k.campaign_id=c.id AND k.version=c.version LEFT JOIN ` + adDaily + ` ON ev.keyword_id=k.id`
			fields = `k.id,c.id campaignId,c.advertiser_id advertiserId,a.brand,c.title,c.slot,c.version,c.status,k.text,k.negative,k.mode,k.priority,` + adMetrics
			group = ` GROUP BY k.id,c.id,a.id`
		}
	default:
		return nil, invalidAd
	}
	if view {
		filter("c.id=", in.Id)
	} else {
		if in.Keyword != "" {
			filter(keyword+" LIKE", "%"+in.Keyword+"%")
		}
		if in.Status != "" && status != "" {
			filter(status+"=", in.Status)
		}
		if in.Slot != "" && page != "advertisers" {
			filter(alias+".slot=", in.Slot)
		}
		if in.AdvertiserId > 0 && page != "advertisers" {
			filter(alias+".advertiser_id=", in.AdvertiserId)
		}
		if in.CampaignId > 0 && page != "advertisers" {
			col := "c.id"
			if page == "reports" || page == "applications" {
				col = alias + ".campaign_id"
			}
			filter(col+"=", in.CampaignId)
		}
		if in.Version > 0 && page != "applications" {
			filter(alias+".version=", in.Version)
		}
	}
	sql := "SELECT " + fields + " FROM " + source + where + group
	total, e := g.DB().GetValue(ctx, "SELECT COUNT(*) FROM ("+sql+") counted", args...)
	if e != nil {
		return nil, e
	}
	rows, e := g.DB().GetAll(ctx, sql+" ORDER BY "+order+" LIMIT ? OFFSET ?", append(args, in.PageSize, (in.Page-1)*in.PageSize)...)
	if e != nil {
		return nil, e
	}
	list := make([]g.Map, 0, len(rows))
	for _, r := range rows {
		m := adRow(r)
		if page == "campaigns" {
			m["keywords"], e = planKeys(ctx, r["id"].Int64(), r["version"].Int64())
			if e != nil {
				return nil, e
			}
		}
		list = append(list, m)
	}
	if view {
		if len(list) == 0 {
			return nil, invalidAd
		}
		return list[0], nil
	}
	n := total.Int()
	return g.Map{"list": list, "page": in.Page, "pageSize": in.PageSize, "totalCount": n, "pageCount": (n + in.PageSize - 1) / in.PageSize, "collecting": collecting(o)}, nil
}
func adRow(r gdb.Record) g.Map {
	m := g.Map{}
	for k, v := range r {
		switch k {
		case "id", "campaignId", "ownerId", "advertiserId", "keywordId", "version", "priority", "reviewerId", "hits", "clicks", "impressions", "firstCount":
			m[k] = v.Int64()
		case "official", "enabled", "negative":
			m[k] = v.Bool()
		case "avgRank", "organicRank":
			m[k] = v.Float64()
		case "status":
			if v.String() == "1" || v.String() == "2" {
				m[k] = v.Int()
			} else {
				m[k] = v.String()
			}
		case "date":
			m[k] = strings.Split(v.String(), " ")[0]
		case "officialExpiresAt", "startAt", "endAt", "reviewedAt", "createdAt", "updatedAt":
			s := v.String()
			if len(s) >= 19 {
				s = strings.Replace(s[:19], " ", "T", 1) + "Z"
			}
			m[k] = s
		default:
			m[k] = v.String()
		}
	}
	return m
}
