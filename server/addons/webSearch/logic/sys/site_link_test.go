package sys

import (
	"reflect"
	"testing"

	"hotgo/addons/webSearch/model/input/sysin"
)

func TestSiteLinkHomepageOnly(t *testing.T) {
	links := []sysin.SiteLink{
		{Title: "产品中心", URL: "https://www.example.com/products", Sort: 1, Status: 1},
		{Title: "联系我们", URL: "https://www.example.com/contact", Sort: 2, Status: 1},
	}
	tests := []struct {
		name     string
		url      string
		startURL string
		want     bool
	}{
		{name: "homepage", url: "https://www.example.com/", startURL: "https://www.example.com/", want: true},
		{name: "homepage without slash", url: "https://www.example.com/", startURL: "https://www.example.com", want: true},
		{name: "normalized homepage", url: "https://WWW.Example.com:443/#top", startURL: "https://www.example.com/", want: true},
		{name: "company news", url: "https://www.example.com/company-news", startURL: "https://www.example.com/"},
		{name: "news detail", url: "https://www.example.com/industry-news/4", startURL: "https://www.example.com/"},
		{name: "forum", url: "https://www.example.com/forum/user/1?type=like", startURL: "https://www.example.com/"},
		{name: "different query", url: "https://www.example.com/?page=2", startURL: "https://www.example.com/"},
		{name: "different host", url: "https://other.example.com/", startURL: "https://www.example.com/"},
		{name: "different protocol", url: "http://www.example.com/", startURL: "https://www.example.com/"},
		{name: "configured subdirectory", url: "https://www.example.com/docs/", startURL: "https://www.example.com/docs/", want: true},
		{name: "subdirectory child", url: "https://www.example.com/docs/install", startURL: "https://www.example.com/docs/"},
		{name: "invalid result URL", url: "not a URL", startURL: "https://www.example.com/"},
		{name: "missing start URL", url: "https://www.example.com/"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := siteLinkHomepageOnly(tt.url, tt.startURL, links)
			if tt.want {
				if !reflect.DeepEqual(got, links) {
					t.Fatalf("homepage links = %#v, want %#v", got, links)
				}
			} else if got != nil {
				t.Fatalf("non-homepage links = %#v, want nil", got)
			}
		})
	}
	if got := siteLinkHomepageOnly("https://www.example.com/", "https://www.example.com/", nil); got != nil {
		t.Fatalf("unconfigured homepage links = %#v, want nil", got)
	}
}
