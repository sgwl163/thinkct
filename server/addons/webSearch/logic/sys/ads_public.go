package sys

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	_ "hotgo/addons/webSearch/consts"
	"hotgo/addons/webSearch/model/input/sysin"
	"hotgo/addons/webSearch/service"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	adOwners  = "hg_websearch_ad_advertiser"
	adLeads   = "hg_websearch_ad_application"
	adPlans   = "hg_websearch_ad_campaign"
	adWords   = "hg_websearch_ad_keyword"
	adEvents  = "hg_websearch_ad_event"
	adOptions = "hg_websearch_ad_settings"
)

type adService struct{}

func init() { service.RegisterSysAds(adService{}) }

var adUnavailable = gerror.New("推广服务暂不可用")
var invalidAd = gerror.New("请检查推广资料、版本和当前状态")

func readOptions(ctx context.Context) (o sysin.AdSettings, err error) {
	v, e := g.DB().GetValue(ctx, "SELECT options_json FROM "+adOptions+" WHERE id=1")
	if e != nil && !isNoRows(e) {
		return o, adUnavailable
	}
	if v != nil && !v.IsEmpty() {
		if json.Unmarshal(v.Bytes(), &o) != nil {
			return sysin.AdSettings{}, adUnavailable
		}
	}
	return o, nil
}
func (adService) Info(ctx context.Context) (*sysin.AdInfo, error) {
	o, e := readOptions(ctx)
	return &sysin.AdInfo{ApplyOpen: o.ApplyOpen, Contact: o.Contact}, e
}

var publicHost = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}$`)

func adHost(s string) bool {
	return len(s) <= 253 && publicHost.MatchString(s) && !strings.HasSuffix(s, ".local") && !strings.HasSuffix(s, ".internal") && !strings.HasSuffix(s, ".localhost")
}
func adURL(s, host string) bool {
	u, e := url.Parse(s)
	return e == nil && len(s) <= 2048 && u.User == nil && u.Scheme == "https" && strings.EqualFold(u.Host, host) && adHost(host) && !strings.ContainsAny(s, "\\<>\r\n\t ")
}

var adEmail = regexp.MustCompile(`^[^\s<>@]+@[^\s<>@]+\.[^\s<>@]+$`)
var adPhone = regexp.MustCompile(`^\+?[0-9 ().-]{6,30}$`)
var requestID = regexp.MustCompile(`(?i)^[a-f0-9]{8}-[a-f0-9]{4}-[1-8][a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$`)

func validContact(s string) bool {
	if adEmail.MatchString(s) {
		return true
	}
	if !adPhone.MatchString(s) {
		return false
	}
	digits := 0
	for _, c := range s {
		if c >= '0' && c <= '9' {
			digits++
		}
	}
	return digits >= 6
}

func adText(s string, n int) bool {
	return utf8.RuneCountInString(s) <= n && !strings.ContainsAny(s, "<>\x00")
}
func validApplication(a *sysin.AdApplication) bool {
	u, e := url.Parse(a.Website)
	return e == nil && adURL(a.Website, strings.ToLower(u.Host)) && adText(a.Website, 1000) &&
		a.Consent && requestID.MatchString(a.RequestId) && strings.TrimSpace(a.Brand) != "" && adText(a.Brand, 100) &&
		validContact(a.Contact) && adText(a.Contact, 150) && adText(a.Notes, 500) && adText(a.Keywords, 300) &&
		(a.Slot == "both" || a.Slot == "side" || a.Slot == "top")
}

var leadQuota struct {
	sync.Mutex
	minute int64
	count  int
}

func allowLead(now time.Time) bool {
	leadQuota.Lock()
	defer leadQuota.Unlock()
	if m := now.Unix() / 60; leadQuota.minute != m {
		leadQuota.minute = m
		leadQuota.count = 0
	}
	leadQuota.count++
	return leadQuota.count <= 60
}
func adRandom() string { var b [16]byte; rand.Read(b[:]); return hex.EncodeToString(b[:]) }
func (adService) Apply(ctx context.Context, a *sysin.AdApplication) (*sysin.AdReceipt, error) {
	if !validApplication(a) {
		return nil, invalidAd
	}
	now := time.Now().UTC()
	if !allowLead(now) {
		return nil, gerror.New("请稍后重试")
	}
	o, e := readOptions(ctx)
	if e != nil || !o.ApplyOpen {
		return nil, gerror.New("当前未开放推广申请")
	}
	digest := sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%d", strings.ToLower(a.Contact), strings.ToLower(a.Website), now.Unix()/600)))
	_, e = g.DB().Exec(ctx, `INSERT INTO `+adLeads+` (request_id,receipt,dedupe,brand,website,contact,slot,keywords,notes,created_at) VALUES (?,?,?,?,?,?,?,?,?,UTC_TIMESTAMP(3)) ON DUPLICATE KEY UPDATE id=id`, a.RequestId, adRandom(), digest[:], a.Brand, a.Website, a.Contact, a.Slot, a.Keywords, a.Notes)
	if e != nil {
		return nil, adUnavailable
	}
	v, e := g.DB().GetValue(ctx, "SELECT receipt FROM "+adLeads+" WHERE request_id=? OR dedupe=? ORDER BY request_id=? DESC LIMIT 1", a.RequestId, digest[:], a.RequestId)
	if e != nil || v.IsEmpty() {
		return nil, adUnavailable
	}
	return &sysin.AdReceipt{Receipt: v.String()}, nil
}
func collecting(o sysin.AdSettings) bool { return o.EventOpen && len(qualityKey()) > 0 }
func tokenHash(t string) []byte {
	h := hmac.New(sha256.New, qualityKey())
	h.Write([]byte("webSearch:ads:" + t))
	return h.Sum(nil)
}
func (adService) Event(ctx context.Context, a *sysin.AdEvent) error {
	if len(a.Token) != 32 || (a.Type != "click" && a.Type != "impression") {
		return invalidAd
	}
	if _, e := hex.DecodeString(a.Token); e != nil {
		return invalidAd
	}
	o, e := readOptions(ctx)
	if e != nil || !collecting(o) {
		return e
	}
	_, e = g.DB().Exec(ctx, `UPDATE `+adEvents+` SET impression_at=COALESCE(impression_at,UTC_TIMESTAMP(3)),click_at=IF(?,COALESCE(click_at,UTC_TIMESTAMP(3)),click_at) WHERE delivery_hash=? AND selected=1 AND created_at>UTC_TIMESTAMP(3)-INTERVAL 30 MINUTE`, a.Type == "click", tokenHash(a.Token))
	if e != nil {
		return adUnavailable
	}
	return nil
}

const eraseLead = `contact='',notes='',keywords='',note='',dedupe=NULL,cleared_at=UTC_TIMESTAMP()`

func purgeAds(ctx context.Context) error {
	_, a := g.DB().Exec(ctx, `DELETE FROM `+adEvents+` WHERE created_at<UTC_TIMESTAMP()-INTERVAL 30 DAY ORDER BY created_at LIMIT 1000`)
	_, b := g.DB().Exec(ctx, `UPDATE `+adLeads+` SET `+eraseLead+` WHERE cleared_at IS NULL AND closed_at < UTC_TIMESTAMP()-INTERVAL 90 DAY LIMIT 1000`)
	return errors.Join(a, b)
}
