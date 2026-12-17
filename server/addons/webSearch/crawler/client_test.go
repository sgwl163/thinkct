package crawler

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"
)

const testOrigin = "https://example.org"

type fakeTransport func(*http.Request) (*http.Response, error)

func (fn fakeTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

type reply struct {
	url                           string
	status                        int
	body, location, media, robots string
}

// No fallback transport: an unexpected request (including a disallowed hop) fails the test.
func scripted(t *testing.T, steps ...reply) *Client {
	t.Helper()
	c := New([]string{"example.org", "other.org"}, 0)
	if tr := c.http.Transport.(*http.Transport); tr.Proxy != nil || tr.DialContext == nil {
		t.Fatal("expected direct transport with address validation")
	}
	c.interval = 0
	c.http.Transport = fakeTransport(func(r *http.Request) (*http.Response, error) {
		if len(steps) == 0 || r.URL.String() != steps[0].url {
			t.Fatalf("unexpected request: %s", r.URL)
		}
		if r.UserAgent() != "WebCrawler/1.0" || r.Method != http.MethodGet || r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
			t.Fatalf("unexpected request headers: %v", r.Header)
		}
		step := steps[0]
		steps = steps[1:]
		h := make(http.Header)
		if step.media == "" {
			step.media = "text/html; charset=utf-8"
		}
		h.Set("Content-Type", step.media)
		if step.location != "" {
			h.Set("Location", step.location)
		}
		if step.robots != "" {
			h.Set("X-Robots-Tag", step.robots)
		}
		return &http.Response{StatusCode: step.status, Header: h, Body: io.NopCloser(strings.NewReader(step.body)), Request: r}, nil
	})
	t.Cleanup(func() {
		if len(steps) != 0 {
			t.Errorf("missing request: %s", steps[0].url)
		}
	})
	return c
}

func TestNormalizeAndScope(t *testing.T) {
	for _, tc := range []struct{ raw, base, want string }{
		{"HTTPS://Example.ORG.:443#top", "", testOrigin + "/"},
		{"../Case?q=1&q=2#part", testOrigin + "/dir/article", testOrigin + "/Case?q=1&q=2"},
		{"http://bücher.example:80", "", "http://xn--bcher-kva.example/"},
		{"https://[2606:4700:4700::1111]/", "", "https://[2606:4700:4700::1111]/"},
	} {
		got, err := Normalize(tc.raw, tc.base)
		if err != nil || got != tc.want {
			t.Errorf("Normalize(%q) = %q, %v; want %q", tc.raw, got, err, tc.want)
		}
	}
	c := scripted(t)
	for _, raw := range []string{"https://sub.example.org/", "https://example.org.invalid/", "https://user:secret@example.org/", testOrigin + ":8080/", "file:///path", "http://127.0.0.1/", testOrigin + "/" + strings.Repeat("x", 2048)} {
		_, err := c.Fetch(t.Context(), raw)
		if !errors.Is(err, ErrExcluded) || strings.Contains(err.Error(), "secret") {
			t.Errorf("scope error: %v", err)
		}
	}
}

func TestPublicAddress(t *testing.T) {
	for _, ip := range []string{"0.0.0.0", "127.0.0.1", "10.0.0.1", "172.16.0.1", "192.168.0.1", "100.64.0.1", "169.254.169.254", "168.63.129.16", "198.18.1.1", "192.0.2.1", "224.0.0.1", "::1", "::ffff:127.0.0.1", "fe80::1", "fd00::1", "2001:db8::1", "64:ff9b::7f00:1", "2002:7f00:1::"} {
		if public(netip.MustParseAddr(ip)) {
			t.Errorf("accepted %s", ip)
		}
	}
	for _, ip := range []string{"1.1.1.1", "2606:4700:4700::1111"} {
		if !public(netip.MustParseAddr(ip)) {
			t.Errorf("rejected %s", ip)
		}
	}
}

func TestRobotsGroupsAndPatterns(t *testing.T) {
	p := parseRobots([]byte("\xef\xbb\xbfUser-agent: *\r\nDisallow: /\r\n" + `
User-agent: other
User-agent: WEBCRAWLER
Disallow: /hidden
Allow: /hidden/open
Disallow: /*.pdf$
Disallow: /café
Disallow: /encoded%2f
Crawl-delay: 0.5
User-agent: other
Disallow: /unrelated
User-agent: WebCrawler
Disallow: /exact$
Disallow: /tie
Allow: /tie # same specificity
Crawl-delay: 65
`))
	if p.delay != 65*time.Second {
		t.Errorf("delay = %s", p.delay)
	}
	for path, want := range map[string]bool{"/": true, "/unrelated": true, "/hidden": false, "/%68idden/x": false, "/hidden/open/1": true, "/a/b.pdf": false, "/a.pdf?q=1": true, "/caf%C3%A9": false, "/encoded/": true, "/encoded%2F": false, "/tie": true, "/exact": false, "/exact/": true} {
		if p.allows(path) != want {
			t.Errorf("allows(%q) want %t", path, want)
		}
	}
	if parseRobots([]byte("User-agent: *\nDisallow: /\nUser-agent: WebCrawler\nDisallow:\nUser-agent: another\nDisallow: /a")).allows("/a") == false {
		t.Error("empty rule leaked across groups")
	}
}

func TestRedirectPolicyAndCache(t *testing.T) {
	c := scripted(t,
		reply{url: testOrigin + "/robots.txt", status: 302, location: "/policy"},
		reply{url: testOrigin + "/policy", status: 200, body: "User-agent: *\nDisallow: /denied"},
		reply{url: testOrigin + "/next", status: 301, location: "https://other.org/denied"},
		reply{url: "https://other.org/robots.txt", status: 200, body: "User-agent: *\nDisallow: /denied"},
	)
	for _, path := range []string{"/denied", "/next", "/denied/again"} {
		if _, err := c.Fetch(t.Context(), testOrigin+path); !errors.Is(err, ErrExcluded) {
			t.Errorf("%s: %v", path, err)
		}
	}
}

func TestOutOfScopeRedirect(t *testing.T) {
	for _, location := range []string{"//not-allowed.org/", "http://169.254.169.254/", "https://user:secret@example.org/"} {
		for _, robots := range []bool{true, false} {
			steps := []reply{{url: testOrigin + "/robots.txt", status: 302, location: location}}
			if !robots {
				steps = []reply{{url: testOrigin + "/robots.txt", status: 404}, {url: testOrigin + "/", status: 307, location: location}}
			}
			_, err := scripted(t, steps...).Fetch(t.Context(), testOrigin)
			if !errors.Is(err, ErrExcluded) || strings.Contains(err.Error(), "secret") {
				t.Errorf("redirect error: %v", err)
			}
		}
	}
}

func TestResponseHandling(t *testing.T) {
	for _, tc := range []struct {
		name        string
		robots      bool
		status      int
		media, body string
		excluded    bool
	}{
		{"gone", false, 410, "", "", true}, {"missing", false, 404, "", "", true},
		{"pdf", false, 200, "application/pdf", "<html>", true},
		{"large", false, 200, "", strings.Repeat("x", maxBody+1), true},
		{"busy", false, 429, "", "", false}, {"unavailable", false, 503, "", "", false},
		{"robots forbidden", true, 403, "", "", true}, {"robots busy", true, 429, "", "", false},
		{"robots unavailable", true, 503, "", "", false}, {"robots large", true, 200, "", strings.Repeat("x", maxRobots+1), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			last := reply{url: testOrigin + "/robots.txt", status: tc.status, media: tc.media, body: tc.body}
			var steps []reply
			if !tc.robots {
				steps = append(steps, reply{url: last.url, status: 404})
				last.url = testOrigin + "/"
			}
			_, err := scripted(t, append(steps, last)...).Fetch(t.Context(), testOrigin)
			if err == nil || errors.Is(err, ErrExcluded) != tc.excluded {
				t.Fatalf("unexpected result: %v", err)
			}
		})
	}
}

func TestHTMLExtraction(t *testing.T) {
	const body = `<html lang="zh-CN"><head><title> 示例  标题 </title><meta name="description" content="简介">
	<meta property="article:published_time" content="2026-01-02T09:10:11+08:00"><meta property="og:image" content="/media/page.jpg"><meta name="twitter:image" content="https://example.org/later.jpg"><link rel="canonical" href="/article#title"></head>
	<body><nav>导航</nav><main>正文<script>noise</script><style>noise</style><a href="next#one">链接</a>
	<a href="next#two"></a><a href="/skip" rel="external NOFOLLOW"></a><a href="//outside.org/x"></a></main><footer>页脚</footer></body></html>`
	c := scripted(t, reply{url: testOrigin + "/robots.txt", status: 404}, reply{url: testOrigin + "/", status: 302, location: "/dir/index"}, reply{url: testOrigin + "/dir/index", status: 200, body: body})
	p, err := c.Fetch(t.Context(), testOrigin)
	if err != nil || p.URL != testOrigin+"/article" || p.Title != "示例 标题" || p.Text != "正文 链接" || p.Snippet != "简介" || p.Language != "zh-CN" || p.PublishedAt == nil || p.PublishedAt.Format(time.RFC3339) != "2026-01-02T09:10:11+08:00" || p.ImageURL != testOrigin+"/media/page.jpg" || !slices.Equal(p.Links, []string{testOrigin + "/dir/next"}) {
		t.Fatalf("page = %+v, err = %v", p, err)
	}
}

func TestImageMetadataScopeAndDirectives(t *testing.T) {
	c := scripted(t)
	p, err := c.parse(t.Context(), testOrigin+"/page", []byte(`<base href="/assets/"><meta property="og:image:secure_url" content="https://blocked.example/image.jpg"><meta property="og:image" content="preview.jpg"><meta name="twitter:image" content="https://example.org/twitter.jpg">`), "text/html", nil, policy{})
	if err != nil || p.ImageURL != testOrigin+"/assets/preview.jpg" {
		t.Fatalf("image fallback and base resolution = %q, err=%v", p.ImageURL, err)
	}
	p, err = c.parse(t.Context(), testOrigin+"/page", []byte(`<meta property="og:image" content="https://example.org/preview.jpg"><meta name="robots" content="noimageindex">`), "text/html", nil, policy{})
	if err != nil || p.ImageURL != "" {
		t.Fatalf("noimageindex image = %q, err=%v", p.ImageURL, err)
	}
	p, err = c.parse(t.Context(), testOrigin+"/page", []byte(`<meta property="og:image" content="https://example.org/preview.jpg"><meta name="robots" content="max-image-preview:none">`), "text/html", nil, policy{})
	if err != nil || p.ImageURL != "" {
		t.Fatalf("max-image-preview image = %q, err=%v", p.ImageURL, err)
	}
}

func TestIndexAndFollowIndependent(t *testing.T) {
	for _, tc := range []struct {
		head, header     string
		excluded, follow bool
	}{
		{`<meta name="robots" content="nofollow">`, "", false, false},
		{`<meta name="WebCrawler" content="noindex">`, "", true, true},
		{`<meta name="otherbot" content="none">`, "otherbot: none", false, true},
		{"", "WebCrawler:noindex, nofollow", true, false},
		{"", "otherbot: max-image-preview:none", false, true},
		{"", "max-image-preview:none", false, true},
		{"", "none", true, false}, {"", "nofollow", false, false}, {"", "noindex", true, true},
	} {
		c := scripted(t, reply{url: testOrigin + "/robots.txt", status: 404}, reply{url: testOrigin + "/", status: 200, body: tc.head + `<a href="/next">next</a>`, robots: tc.header})
		p, err := c.Fetch(t.Context(), testOrigin)
		if errors.Is(err, ErrExcluded) != tc.excluded || (err != nil) != tc.excluded || p.NoIndex != tc.excluded || (len(p.Links) == 1) != tc.follow {
			t.Errorf("%+v: page=%+v, err=%v", tc, p, err)
		}
	}
}

func TestCanonicalAndLimits(t *testing.T) {
	c := scripted(t)
	for _, href := range []string{"/denied", "https://other.org/page", "http://example.org/page"} {
		p, err := c.parse(t.Context(), testOrigin+"/actual", []byte(`<link rel="canonical" href="`+href+`"><p>body`), "text/html", nil, policy{rules: []rule{{path: "/denied"}}})
		if err != nil || p.URL != testOrigin+"/actual" || p.Snippet != "body" || p.PublishedAt != nil {
			t.Errorf("canonical %q: %+v, %v", href, p, err)
		}
	}
	var b strings.Builder
	b.WriteString(`<base href="/dir/"><title>` + strings.Repeat("界", 501) + `</title>`)
	for i := 0; i < 1002; i++ {
		fmt.Fprintf(&b, `<a href="%d"></a>`, i)
	}
	p, err := c.parse(t.Context(), testOrigin+"/", []byte(b.String()), "text/html; charset=utf-8", nil, policy{})
	if err != nil || p.Title != strings.Repeat("界", 500) || len(p.Links) != 1000 || p.Links[999] != testOrigin+"/dir/999" {
		t.Fatalf("clipping: %d links, %v", len(p.Links), err)
	}
	p, err = c.parse(t.Context(), testOrigin+"/", []byte("<p>\xd6\xd0\xce\xc4</p>"), "text/html; charset=gbk", nil, policy{})
	if err != nil || p.Text != "中文" {
		t.Errorf("charset: %q, %v", p.Text, err)
	}
}

func TestPacingHonorsContext(t *testing.T) {
	c := scripted(t, reply{url: testOrigin + "/robots.txt", status: 200, body: "User-agent: *\nCrawl-delay: 60"})
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	if _, err := c.Fetch(ctx, testOrigin); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("pacing error: %v", err)
	}
}

func TestImageStatsLimitsAndDirectives(t *testing.T) {
	c := scripted(t)
	var body strings.Builder
	for i := 0; i < maxImageCandidates+5; i++ {
		fmt.Fprintf(&body, `<img src="https://example.org/image-%d.jpg">`, i)
	}
	page, err := c.parse(t.Context(), testOrigin+"/page", []byte(body.String()), "text/html", nil, policy{})
	if err != nil {
		t.Fatal(err)
	}
	if page.ImageStats.Candidates != maxImageCandidates+5 || page.ImageStats.Kept != maxImages || len(page.Images) != maxImages || page.ImageStats.LimitFiltered != maxImageCandidates+5-maxImages {
		t.Fatalf("image limits not counted: stats=%+v images=%d", page.ImageStats, len(page.Images))
	}

	page, err = c.parse(t.Context(), testOrigin+"/page", []byte(`<img src="https://example.org/a.jpg"><img src="https://example.org/b.jpg"><meta name="robots" content="noimageindex">`), "text/html", nil, policy{})
	if err != nil || len(page.Images) != 0 || page.ImageStats.Candidates != 2 || page.ImageStats.Filtered != 2 || page.ImageStats.DirectiveFiltered != 2 {
		t.Fatalf("noimageindex stats=%+v images=%d err=%v", page.ImageStats, len(page.Images), err)
	}
}

func TestImageStatsScopeQualityRobotsAndLongURLDedup(t *testing.T) {
	c := scripted(t)
	longURL := testOrigin + "/" + strings.Repeat("x", maxImageURL)
	body := `<img src="https://example.org/blocked.jpg"><img src="https://example.org/icon.jpg" class="icon">` +
		`<img src="` + longURL + `"><img src="` + longURL + `">` +
		`<img src="https://example.org/duplicate.jpg"><img src="https://example.org/duplicate.jpg">`
	page, err := c.parse(t.Context(), testOrigin+"/page", []byte(body), "text/html", nil, policy{rules: []rule{{path: "/blocked.jpg"}}})
	if err != nil {
		t.Fatal(err)
	}
	if page.ImageStats.Candidates != 6 || page.ImageStats.RobotsFiltered != 1 || page.ImageStats.QualityFiltered != 1 || page.ImageStats.ScopeFiltered != 2 || page.ImageStats.Duplicates != 1 || page.ImageStats.Filtered != 4 || len(page.Images) != 1 {
		t.Fatalf("filter, duplicate and long URL stats=%+v images=%d", page.ImageStats, len(page.Images))
	}
}

func TestImagePolicyTemporaryFailureRetriesAndRecovers(t *testing.T) {
	c := scripted(t,
		reply{url: testOrigin + "/robots.txt", status: 404},
		reply{url: testOrigin + "/page", status: 200, body: `<img src="https://other.org/image.jpg">`},
		reply{url: "https://other.org/robots.txt", status: 503},
		reply{url: testOrigin + "/page", status: 200, body: `<img src="https://other.org/image.jpg">`},
		reply{url: "https://other.org/robots.txt", status: 404},
	)
	first, err := c.Fetch(t.Context(), testOrigin+"/page")
	if !errors.Is(err, ErrImagePolicyUnavailable) || !first.ImageStats.PolicyError || len(first.Images) != 0 {
		t.Fatalf("temporary policy failure page=%+v err=%v", first, err)
	}
	second, err := c.Fetch(t.Context(), testOrigin+"/page")
	if err != nil || second.ImageStats.PolicyError || len(second.Images) != 1 || second.ImageStats.Kept != 1 {
		t.Fatalf("policy recovery page=%+v err=%v", second, err)
	}
}
