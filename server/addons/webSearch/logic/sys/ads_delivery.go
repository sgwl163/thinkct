package sys

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/model/input/sysin"
	"net/url"
	"sort"
	"strings"
	"time"
)

const activeAd = ` c.status='approved' AND c.enabled=1 AND c.approved_version=c.version AND a.status=1 AND c.advertiser_version=a.version AND c.start_at<=UTC_TIMESTAMP() AND c.end_at>UTC_TIMESTAMP() `
const adJoin = adPlans + ` c JOIN ` + adOwners + ` a ON c.advertiser_id=a.id `

type candidate struct {
	id, owner, version int64
	priority, rank     int
	key                sysin.AdKey
	keys               []sysin.AdKey
	ad                 sysin.Sponsored
	selected           bool
}

func betterKey(a, b sysin.AdKey) bool {
	if a.Mode != b.Mode {
		return a.Mode == "exact"
	}
	if a.Priority != b.Priority {
		return a.Priority > b.Priority
	}
	return a.Id < b.Id
}
func matchWord(q string, keys []sysin.AdKey) (sysin.AdKey, string) {
	var best sysin.AdKey
	for _, k := range keys {
		if k.Text == "" || !strings.Contains(q, k.Text) {
			continue
		}
		if k.Negative {
			return sysin.AdKey{}, "命中否定词"
		}
		if k.Mode == "exact" && q != k.Text {
			continue
		}
		if best.Text == "" || betterKey(k, best) {
			best = k
		}
	}
	if best.Text == "" {
		return best, "未命中正向词"
	}
	return best, ""
}
func rankAds(pool []*candidate) {
	sort.Slice(pool, func(i, j int) bool {
		a, b := pool[i], pool[j]
		if a.key.Mode != b.key.Mode {
			return a.key.Mode == "exact"
		}
		if a.key.Priority != b.key.Priority {
			return a.key.Priority > b.key.Priority
		}
		if a.priority != b.priority {
			return a.priority > b.priority
		}
		return a.id < b.id
	})
	used := map[int64]bool{}
	for _, slot := range []string{"top", "side"} {
		rank := 0
		filled := false
		for _, v := range pool {
			if v.ad.Slot != slot {
				continue
			}
			rank++
			v.rank = rank
			v.selected = !filled && !used[v.owner]
			if v.selected {
				used[v.owner] = true
				filled = true
			}
		}
	}
}
func slotOpen(o sysin.AdSettings, slot string) bool {
	return o.DeliveryOpen && (slot == "top" && o.TopOpen || slot == "side" && o.SideOpen)
}
func adFromRow(r gdb.Record, o sysin.AdSettings) sysin.Sponsored {
	icon := r["icon_path"].String()
	if icon == "" {
		icon = r["owner_icon"].String()
	}
	if icon == "" {
		icon = o.DefaultIconPath
	}
	return sysin.Sponsored{Slot: r["slot"].String(), Brand: r["brand"].String(), Host: r["host"].String(), Official: r["official"].Bool(), Title: r["title"].String(), Description: r["description"].String(), Url: r["url"].String(), Icon: icon, Image: r["image_path"].String()}
}
func adCandidates(ctx context.Context, q string, o sysin.AdSettings) ([]*candidate, error) {
	q, _ = queryLabel(q, nil)
	if q == "" || !o.DeliveryOpen {
		return nil, nil
	}
	rows, e := g.DB().GetAll(ctx, `SELECT c.*,a.brand,a.host,`+officialFlag+` AS official,a.icon_path AS owner_icon,k.id kid,k.mode,k.text,k.negative,k.priority kp FROM `+adJoin+` JOIN `+adWords+` k ON k.campaign_id=c.id AND k.version=c.version WHERE `+activeAd+` AND ((c.slot='top' AND ?) OR (c.slot='side' AND ?)) AND (k.negative=1 OR LOCATE(k.text,?)>0)`, o.TopOpen, o.SideOpen, q)
	if e != nil {
		return nil, e
	}
	byPlan := map[int64]*candidate{}
	for _, r := range rows {
		id := r["id"].Int64()
		v := byPlan[id]
		if v == nil {
			v = &candidate{id: id, owner: r["advertiser_id"].Int64(), version: r["version"].Int64(), priority: r["priority"].Int(), ad: adFromRow(r, o)}
			if r["asset_hash"].String() != assetHash(v.ad) {
				continue
			}
			byPlan[id] = v
		}
		v.keys = append(v.keys, sysin.AdKey{Id: r["kid"].Int64(), Mode: r["mode"].String(), Text: r["text"].String(), Negative: r["negative"].Bool(), Priority: r["kp"].Int()})
	}
	var pool []*candidate
	for _, v := range byPlan {
		if !adURL(v.ad.Url, v.ad.Host) {
			continue
		}
		var reason string
		v.key, reason = matchWord(q, v.keys)
		if reason == "" {
			pool = append(pool, v)
		}
	}
	rankAds(pool)
	return pool, nil
}
func organicPosition(host string, results []sysin.SearchResult) int {
	for i, r := range results {
		if u, e := url.Parse(r.URL); e == nil && strings.EqualFold(u.Hostname(), host) {
			return i + 1
		}
	}
	return 0
}
func sponsored(ctx context.Context, in *sysin.SearchInp, result *sysin.SearchModel) (out []sysin.Sponsored) {
	if in.Page != 1 || in.Site != "" || in.Period != "" || len(result.Results) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 250*time.Millisecond)
	defer cancel()
	o, e := readOptions(ctx)
	if e != nil || !o.DeliveryOpen {
		return nil
	}
	pool, e := adCandidates(ctx, in.Query, o)
	if e != nil || len(pool) == 0 {
		return nil
	}
	var events []g.Map
	now := utcTimestamp(time.Now())
	track := collecting(o)
	for _, v := range pool {
		if track {
			t := adRandom()
			if v.selected {
				v.ad.Token = t
			}
			events = append(events, g.Map{"created_at": now, "delivery_hash": tokenHash(t), "campaign_id": v.id, "version": v.version, "advertiser_id": v.owner, "keyword_id": v.key.Id, "slot": v.ad.Slot, "brand": v.ad.Brand, "title": v.ad.Title, "candidate_rank": v.rank, "organic_rank": organicPosition(v.ad.Host, result.Results), "selected": v.selected})
		}
		if v.selected {
			publicAssets(ctx, &v.ad)
			out = append(out, v.ad)
		}
	}
	if len(events) > 0 {
		if _, e = g.DB().Model(adEvents).Ctx(ctx).Data(events).Insert(); e != nil {
			for i := range out {
				out[i].Token = ""
			}
		}
	}
	if ctx.Err() != nil {
		return nil
	}
	return out
}
