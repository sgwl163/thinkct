package crawler

import (
	"compress/gzip"
	"context"
	"slices"
	"strings"
	"testing"
)

func TestMapDiscovery(t *testing.T) {
	c := scripted(t,
		reply{url: testOrigin + "/robots.txt", status: 200, body: "Sitemap: https://example.org/index.xml\nUser-agent: WebCrawler\nDisallow: /blocked"},
		reply{url: testOrigin + "/index.xml", status: 200, body: `<sitemapindex><sitemap><loc>https://example.org/index.xml</loc></sitemap><sitemap><loc>https://example.org/blocked.xml</loc></sitemap><sitemap><loc>https://example.org/a.xml</loc></sitemap></sitemapindex>`},
		reply{url: testOrigin + "/a.xml", status: 200, body: `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"><url><loc>https://example.org/a</loc></url><url><loc>https://example.org/a#x</loc></url><url><loc>https://example.org/private</loc></url><url><loc>https://outsider.org/x</loc></url><url><loc>https://example.org/b</loc><lastmod>2026-01-01</lastmod></url><url><loc>https://example.org/c</loc></url></urlset>`})
	c.excludes = compilePatterns([]string{"/private"})
	if got := c.Discover(t.Context(), testOrigin, 2); !slices.Equal(got, []string{testOrigin + "/b", testOrigin + "/a"}) {
		t.Fatal(got)
	}
}

func TestMapFallbackAndLimits(t *testing.T) {
	var buf strings.Builder
	gz := gzip.NewWriter(&buf)
	gz.Write([]byte(strings.Repeat("x", maxBody+1)))
	gz.Close()
	for _, r := range []reply{
		{status: 302, location: "https://outsider.org/a.xml"},
		{status: 200, body: `<urlset><url><loc>https://example.org/a</loc></url>`},
		{status: 200, body: buf.String()},
		{status: 200, body: `<urlset><url><loc>https://example.org/a</loc></url></urlset>`, robots: "nofollow"},
	} {
		r.url = testOrigin + "/sitemap.xml"
		c := scripted(t, reply{url: testOrigin + "/robots.txt", status: 404}, r)
		if got := c.Discover(t.Context(), testOrigin, 5); len(got) != 0 {
			t.Fatal(got)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if got := scripted(t).Discover(ctx, testOrigin, 1); len(got) != 0 {
		t.Fatal(got)
	}
}
