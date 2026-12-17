package sys

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"strings"
)

const officialTable = "hg_websearch_official"

// The legacy flag is a review hint only. Expiry is evaluated even if the worker is stopped.
const validOfficial = `o.status='approved' AND o.expires_at>UTC_TIMESTAMP()`
const officialBinding = `o.advertiser_id=a.id AND o.owner_version=a.version AND BINARY o.brand=BINARY a.brand AND BINARY o.host=BINARY a.host`
const officialFlag = `EXISTS(SELECT 1 FROM ` + officialTable + ` o WHERE ` + officialBinding + ` AND ` + validOfficial + `)`
const recordState = `IF(o.status='approved' AND o.expires_at<=UTC_TIMESTAMP(),'expired',o.status)`
const legacyOwner = `c.official=1 AND NOT EXISTS(SELECT 1 FROM ` + officialTable + ` h WHERE h.advertiser_id=c.id)`
const currentOwnerBinding = `o.advertiser_id=c.id AND o.owner_version=c.version AND BINARY o.brand=BINARY c.brand AND BINARY o.host=BINARY c.host`
const ownerState = `COALESCE((SELECT ` + recordState + ` FROM ` + officialTable + ` o WHERE ` + currentOwnerBinding + ` ORDER BY (` + validOfficial + `) DESC,o.id DESC LIMIT 1),IF(` + legacyOwner + `,'legacy','none'))`
const ownerExpiry = `(SELECT MAX(o.expires_at) FROM ` + officialTable + ` o WHERE ` + currentOwnerBinding + ` AND ` + validOfficial + `)`
const officialColumns = ownerExpiry + ` IS NOT NULL AS official,` + ownerState + ` AS officialStatus,` + ownerExpiry + ` AS officialExpiresAt`
const officialFields = `o.id,o.version,o.advertiser_id advertiserId,o.owner_version ownerVersion,o.submitted_version submittedVersion,o.brand,o.host,` + recordState + ` AS status,o.parent_id parentId,o.applicant_id applicantId,o.reviewer_id reviewerId,o.revoker_id revokerId,o.created_at createdAt,o.reviewed_at reviewedAt,o.revoked_at revokedAt,o.expires_at expiresAt`

func activeOfficialHosts(ctx context.Context) (map[string]bool, error) {
	rows, err := g.DB().GetAll(ctx, `SELECT DISTINCT a.host FROM `+adOwners+` a JOIN `+officialTable+` o ON `+officialBinding+` WHERE `+validOfficial)
	if err != nil {
		return nil, err
	}
	hosts := make(map[string]bool, len(rows))
	for _, row := range rows {
		hosts[strings.ToLower(strings.TrimSuffix(row["host"].String(), "."))] = true
	}
	return hosts, nil
}

func officialRow(r gdb.Record) g.Map {
	m := adRow(r)
	for _, k := range []string{"parentId", "ownerVersion", "submittedVersion", "applicantId", "revokerId"} {
		if v, ok := r[k]; ok {
			m[k] = v.Int64()
		}
	}
	for _, k := range []string{"expiresAt", "revokedAt"} {
		if v, ok := r[k]; ok {
			s := v.String()
			if len(s) >= 19 {
				s = strings.Replace(s[:19], " ", "T", 1) + "Z"
			}
			m[k] = s
		}
	}
	return m
}
func officialList(ctx context.Context, in *officialInput) (g.Map, error) {
	if in.Page < 1 {
		in.Page = 1
	}
	if in.PageSize < 1 {
		in.PageSize = 20
	}
	if in.PageSize > 100 || in.Page > 100000 || !adText(in.Keyword, 253) {
		return nil, invalidOfficial
	}
	fields, source, owner, alias, order := officialFields, officialTable+" o", "o.advertiser_id", "o.", "o.id DESC"
	where := " WHERE 1=1"
	args := []any{}
	switch in.Status {
	case "owners", "legacy":
		fields = `0 id,c.id advertiserId,c.version ownerVersion,c.brand,c.host,` + ownerState + ` AS status,` + ownerExpiry + ` AS expiresAt`
		source, owner, alias, order = adOwners+" c", "c.id", "c.", "c.id DESC"
		if in.Status == "legacy" {
			where += " AND " + legacyOwner
		}
	case "expiring":
		where += " AND " + validOfficial + " AND o.expires_at<=UTC_TIMESTAMP()+INTERVAL 30 DAY"
		order = "o.expires_at,o.id"
	case "pending", "approved", "rejected", "revoked", "expired":
		where += " AND " + recordState + "=?"
		args = append(args, in.Status)
	case "":
	default:
		return nil, invalidOfficial
	}
	if in.AdvertiserId > 0 {
		where += " AND " + owner + "=?"
		args = append(args, in.AdvertiserId)
	}
	if in.Keyword != "" {
		where += " AND (LOCATE(?," + alias + "brand)>0 OR LOCATE(?," + alias + "host)>0)"
		args = append(args, in.Keyword, in.Keyword)
	}
	from := " FROM " + source + where
	total, err := g.DB().GetValue(ctx, "SELECT COUNT(*)"+from, args...)
	if err != nil {
		return nil, err
	}
	rows, err := g.DB().GetAll(ctx, "SELECT "+fields+from+" ORDER BY "+order+" LIMIT ? OFFSET ?", append(args, in.PageSize, (in.Page-1)*in.PageSize)...)
	if err != nil {
		return nil, err
	}
	list := make([]g.Map, 0, len(rows))
	for _, row := range rows {
		list = append(list, officialRow(row))
	}
	return g.Map{"list": list, "page": in.Page, "pageSize": in.PageSize, "totalCount": total.Int(), "pageCount": (total.Int() + in.PageSize - 1) / in.PageSize}, nil
}
