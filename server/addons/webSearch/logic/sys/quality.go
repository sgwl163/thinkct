package sys

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/webSearch/model/input/sysin"
)

const (
	searchEvents      = "hg_websearch_search_event"
	clickEvents       = "hg_websearch_click_event"
	attributionWindow = 30 * time.Minute
	eventRetention    = 30 * 24 * time.Hour
)

func qualityKey() []byte {
	key := os.Getenv("WEBSEARCH_ANALYTICS_KEY")
	if len(strings.TrimSpace(key)) < 32 {
		return nil
	}
	return []byte(key)
}

// Discard both label and fingerprint for likely contact, identifier and URL searches.
var privateQuery = regexp.MustCompile(`(?i)@|://|www\.|\p{N}([\s().+-]*\p{N}){6}|\b(?:[0-9]{1,3}\.){3}[0-9]{1,3}\b|[a-z0-9_-]{24,}|(?:password|token|密码|口令|密钥|身份证)`)

func queryLabel(raw string, key []byte) (string, []byte) {
	text := strings.ToLower(normalizeSearchText(raw))
	if text == "" || len([]rune(text)) > 200 || privateQuery.MatchString(text) || strings.ContainsAny(text, "\x00<>?=&") {
		return "", nil
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(text))
	return text, mac.Sum(nil)
}

type returnedIDs struct {
	Organic        []string `json:"organic"`
	Recommendation []string `json:"recommendation"`
}

func idsForPage(result *sysin.SearchModel) returnedIDs {
	var ids returnedIDs
	for _, item := range result.Results {
		ids.Organic = append(ids.Organic, item.ID)
	}
	for _, item := range result.Recommendations {
		ids.Recommendation = append(ids.Recommendation, item.ID)
	}
	return ids
}

func (s *sSysSearch) PublicSearch(ctx context.Context, in *sysin.SearchInp) (*sysin.SearchModel, error) {
	start := time.Now()
	result, err := s.Search(ctx, in)
	if err != nil {
		return nil, err
	}
	result.ResponseTime = time.Since(start).Milliseconds()
	if key := qualityKey(); len(key) > 0 {
		recordSearch(ctx, in, result, key, func(ctx context.Context, row g.Map) error {
			_, err := g.DB().Model(searchEvents).Ctx(ctx).Data(row).Insert()
			return err
		})
	}
	result.Sponsored = sponsored(ctx, in, result)
	return result, nil
}

func recordSearch(ctx context.Context, in *sysin.SearchInp, result *sysin.SearchModel, key []byte, insert func(context.Context, g.Map) error) {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return
	}
	searchID := hex.EncodeToString(id[:])
	ids, err := json.Marshal(idsForPage(result))
	if err != nil {
		return
	}
	text, hash := queryLabel(in.Query, key)
	ctx, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
	defer cancel()
	row := g.Map{"search_id": searchID, "query_text": text, "query_hash": hash, "page": in.Page, "page_size": in.PageSize, "has_site_filter": in.Site != "", "period_filter": in.Period, "total": result.Total, "result_count": len(result.Results), "response_ms": result.ResponseTime, "result_ids": string(ids), "created_at": utcTimestamp(time.Now())}
	if err := insert(ctx, row); err == nil {
		result.SearchID = searchID
	}
}

func utcTimestamp(t time.Time) string { return t.UTC().Format("2006-01-02 15:04:05.000") }

var invalidClick = errors.New("点击记录无效或已过期")

func validClick(in *sysin.ClickInp) bool {
	if in == nil || len(in.SearchID) != 32 || in.Position < 1 || in.Position > 20 || len(in.DocumentID) > 19 {
		return false
	}
	if _, err := hex.DecodeString(in.SearchID); err != nil || strings.ToLower(in.SearchID) != in.SearchID {
		return false
	}
	id, err := strconv.ParseInt(in.DocumentID, 10, 64)
	if err != nil || id <= 0 || strconv.FormatInt(id, 10) != in.DocumentID {
		return false
	}
	return in.Source == "organic" || (in.Source == "recommendation" && in.Position <= recommendationLimit)
}

func attributed(in *sysin.ClickInp, encoded string) bool {
	var ids returnedIDs
	if !validClick(in) || json.Unmarshal([]byte(encoded), &ids) != nil {
		return false
	}
	list := ids.Organic
	if in.Source == "recommendation" {
		list = ids.Recommendation
	}
	return in.Position <= len(list) && list[in.Position-1] == in.DocumentID
}

func (s *sSysSearch) Click(ctx context.Context, in *sysin.ClickInp) error {
	if !validClick(in) || len(qualityKey()) == 0 {
		return invalidClick
	}
	now := time.Now()
	ids, err := g.DB().Model(searchEvents).Ctx(ctx).Where("search_id", in.SearchID).Where("created_at >= ?", utcTimestamp(now.Add(-attributionWindow))).Value("result_ids")
	if err != nil || ids == nil || !attributed(in, ids.String()) {
		return invalidClick
	}
	_, err = g.DB().Exec(ctx, `INSERT INTO hg_websearch_click_event (search_id,document_id,source,result_position,created_at) VALUES (?,?,?,?,?) ON DUPLICATE KEY UPDATE search_id=search_id`, in.SearchID, in.DocumentID, in.Source, in.Position, utcTimestamp(now))
	if err != nil {
		return errors.New("点击统计暂不可用")
	}
	return nil
}

// One row per search before aggregation, so multi-click requests cannot inflate CTR.
const qualitySummary = `SELECT COUNT(*) AS searches, COALESCE(SUM(s.total=0),0) AS zero_count,
 COALESCE(SUM(s.result_count>0),0) AS eligible,
 COALESCE(SUM(c.organic>0),0) AS clicked, COALESCE(SUM(c.organic),0) AS organic_clicks,
 COALESCE(SUM(c.recommended),0) AS recommendation_clicks, COALESCE(ROUND(AVG(s.response_ms),1),0) AS avg_ms
 FROM hg_websearch_search_event s LEFT JOIN (
 SELECT search_id, SUM(source='organic') AS organic, SUM(source='recommendation') AS recommended
 FROM hg_websearch_click_event WHERE created_at >= ? GROUP BY search_id
 ) c ON c.search_id=s.search_id WHERE s.page=1 AND s.created_at >= ?`

func (s *sSysSearch) Quality(ctx context.Context, days int) (*sysin.QualityModel, error) {
	if days != 1 && days != 7 && days != 30 {
		return nil, errors.New("统计范围仅支持 1、7 或 30 天")
	}
	since := utcTimestamp(time.Now().Add(-time.Duration(days) * 24 * time.Hour))
	var result sysin.QualityModel
	if err := g.DB().GetScan(ctx, &result, qualitySummary, since, since); err != nil {
		return nil, errors.New("读取搜索汇总失败，请核对插件升级状态")
	}
	result.Enabled = len(qualityKey()) > 0
	for i, dest := range []*[]sysin.KeywordCount{&result.Hot, &result.NoResults} {
		*dest = []sysin.KeywordCount{}
		sql := `SELECT MIN(query_text) AS keyword, COUNT(*) AS hits FROM hg_websearch_search_event WHERE page=1 AND created_at>=? AND query_text<>'' AND query_hash IS NOT NULL`
		if i == 1 {
			sql += " AND total=0"
		}
		sql += " GROUP BY query_hash HAVING COUNT(*)>=3 ORDER BY hits DESC,keyword ASC LIMIT 20"
		if err := g.DB().GetScan(ctx, dest, sql, since); err != nil {
			return nil, errors.New("读取搜索词统计失败")
		}
	}
	return &result, nil
}

func purgeQualityEvents(ctx context.Context) error {
	return expireEvents(time.Now(), func(table, cutoff string) error {
		_, err := g.DB().Exec(ctx, "DELETE FROM "+table+" WHERE created_at < ? ORDER BY created_at LIMIT 1000", cutoff)
		return err
	})
}

func expireEvents(now time.Time, remove func(string, string) error) error {
	cutoff := utcTimestamp(now.Add(-eventRetention))
	return errors.Join(remove(clickEvents, cutoff), remove(searchEvents, cutoff))
}
