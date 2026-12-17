package sysin

import (
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/gogf/gf/v2/errors/gerror"
)

type SiteLink struct {
	Title  string `json:"title"`
	URL    string `json:"url"`
	Sort   int    `json:"sort"`
	Status int    `json:"status"`
}

func normalizeSiteLink(link SiteLink) (SiteLink, error) {
	link.Title = strings.TrimSpace(link.Title)
	link.URL = strings.TrimSpace(link.URL)
	parsed, err := url.Parse(link.URL)
	if utf8.RuneCountInString(link.Title) == 0 || utf8.RuneCountInString(link.Title) > 120 ||
		err != nil || len(link.URL) > 2048 || parsed == nil || parsed.Hostname() == "" || parsed.User != nil ||
		(parsed.Scheme != "http" && parsed.Scheme != "https") || link.Sort < 0 ||
		(link.Status != 1 && link.Status != 2) {
		return SiteLink{}, gerror.New("站点子链接的名称、HTTP/HTTPS 地址、排序或状态不正确")
	}
	return link, nil
}

func validateSiteLinks(links []SiteLink) ([]SiteLink, error) {
	if len(links) > 12 {
		return nil, gerror.New("每个搜索站点最多配置12条子链接")
	}
	out := make([]SiteLink, len(links))
	for index, link := range links {
		normalized, err := normalizeSiteLink(link)
		if err != nil {
			return nil, err
		}
		out[index] = normalized
	}
	return out, nil
}
