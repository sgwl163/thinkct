package sys

import (
	"bytes"
	"context"
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	_ "golang.org/x/image/webp"
	"hotgo/addons/webSearch/model/input/sysin"
	"hotgo/internal/dao"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/storager"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
)

func adPath(p string) bool {
	cfg := storager.GetConfig()
	if cfg == nil {
		return false
	}
	base := strings.Trim(cfg.LocalPath, "/")
	return base != "" && len(p) <= 512 && strings.HasPrefix(p, base+"/") && path.Clean(p) == p && !strings.ContainsAny(p, `\:%?#`) && !strings.Contains(p, "..")
}
func assetID(ctx context.Context, p string, checkOwner bool) int64 {
	if p == "" || !adPath(p) {
		return 0
	}
	m := dao.SysAttachment.Ctx(ctx).Where(g.Map{"drive": "local", "path": p, "status": 1, "app_id": "admin"})
	if checkOwner {
		m = m.Where("member_id", contexts.GetUserId(ctx))
	}
	id, e := m.Value("id")
	if e != nil {
		return 0
	}
	return id.Int64()
}
func adImageURL(value string) bool {
	u, err := url.Parse(value)
	if err != nil || u.Host == "" {
		return false
	}
	return u.Scheme == "http" || u.Scheme == "https" || (u.Scheme == "" && strings.HasPrefix(value, "//"))
}

func publicAssets(ctx context.Context, ad *sysin.Sponsored) {
	for _, p := range []*string{&ad.Icon, &ad.Image} {
		if *p == "" || adImageURL(*p) {
			continue
		}
		id := assetID(ctx, *p, false)
		*p = ""
		if id > 0 {
			*p = fmt.Sprintf("/api/webSearch/ads/media/%d", id)
		}
	}
}
func (adService) Media(ctx context.Context, id int64) ([]byte, string, error) {
	o, e := readOptions(ctx)
	if e != nil || !o.DeliveryOpen {
		return nil, "", invalidAd
	}
	v, e := dao.SysAttachment.Ctx(ctx).Where(g.Map{"id": id, "drive": "local", "app_id": "admin", "status": 1}).Value("path")
	if e != nil || !adPath(v.String()) {
		return nil, "", invalidAd
	}
	p := v.String()
	ok, e := g.DB().GetValue(ctx, `SELECT 1 FROM `+adJoin+` WHERE `+activeAd+` AND ((c.slot='top' AND ?) OR (c.slot='side' AND ?)) AND (c.image_path=? OR COALESCE(NULLIF(c.icon_path,''),NULLIF(a.icon_path,''),?)=?) LIMIT 1`, o.TopOpen, o.SideOpen, p, o.DefaultIconPath, p)
	if e != nil || ok.Int() != 1 {
		return nil, "", invalidAd
	}
	return readAdImage(ctx, p)
}
func readAdImage(ctx context.Context, p string) ([]byte, string, error) {
	root, e := os.OpenRoot(g.Cfg().MustGet(ctx, "server.serverRoot").String())
	if e != nil {
		return nil, "", invalidAd
	}
	defer root.Close()
	f, e := root.Open(p)
	if e != nil {
		return nil, "", invalidAd
	}
	defer f.Close()
	const maxBytes = 5 << 20
	b, e := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if e != nil || len(b) > maxBytes {
		return nil, "", invalidAd
	}
	return checkedAdImage(b)
}
func checkedAdImage(b []byte) ([]byte, string, error) {
	mime := http.DetectContentType(b)
	cfg, _, e := image.DecodeConfig(bytes.NewReader(b))
	if e != nil || cfg.Width < 2 || cfg.Height < 2 || (mime != "image/png" && mime != "image/jpeg" && mime != "image/webp") {
		return nil, "", invalidAd
	}
	return b, mime, nil
}
