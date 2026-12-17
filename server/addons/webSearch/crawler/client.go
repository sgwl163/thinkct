// Package crawler fetches public HTML from explicitly configured sites only.
package crawler

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/idna"
)

const (
	bot       = "WebCrawler"
	maxBody   = 4 << 20
	maxRobots = 512 << 10
	maxHops   = 5
)

// ErrExcluded marks a permanent exclusion, not a temporary network failure.
var ErrExcluded = errors.New("页面不在收录范围内")

// ErrImagePolicyUnavailable means image indexing must wait for a usable robots policy.
var ErrImagePolicyUnavailable = errors.New("图片来源 robots.txt 暂时不可用")

func Host(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return hostname(u.Hostname())
}

func hostname(s string) string {
	s = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(s)), ".")
	if ip, err := netip.ParseAddr(s); err == nil {
		if !public(ip) {
			return ""
		}
		return ip.String()
	}
	h, err := idna.Lookup.ToASCII(s)
	if err != nil || !strings.Contains(h, ".") || strings.HasSuffix(h, ".local") || strings.HasSuffix(h, ".localhost") {
		return ""
	}
	return h
}

// Normalize keeps significant query parameters and path case, discarding fragments.
func Normalize(raw, base string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.Contains(raw, `\`) {
		return "", ErrExcluded
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", ErrExcluded
	}
	if base != "" {
		parent, err := url.Parse(base)
		if err != nil {
			return "", ErrExcluded
		}
		u = parent.ResolveReference(u)
	}
	if u.User != nil || u.Opaque != "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", ErrExcluded
	}
	if p := u.Port(); p != "" && !(p == "80" && u.Scheme == "http" || p == "443" && u.Scheme == "https") {
		return "", ErrExcluded
	}
	h := hostname(u.Hostname())
	if h == "" {
		return "", ErrExcluded
	}
	if strings.Contains(h, ":") {
		h = "[" + h + "]"
	}
	u.Host, u.Fragment, u.RawFragment = h, "", ""
	if u.Path == "" {
		u.Path = "/"
	}
	result := u.String()
	if len(result) > 2048 {
		return "", ErrExcluded
	}
	return result, nil
}

var reserved = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"), netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"), netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"), netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"), netip.MustParsePrefix("2001::/23"),
	netip.MustParsePrefix("2001:db8::/32"), netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("3fff::/20"), netip.MustParsePrefix("168.63.129.16/32"),
}

func public(ip netip.Addr) bool {
	if ip.Zone() != "" {
		return false
	}
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || (ip.Is6() && ip.As16()[0]>>5 != 1) {
		return false
	}
	for _, p := range reserved {
		if p.Contains(ip) {
			return false
		}
	}
	return true
}

// Resolve once and connect only to a validated address. The URL host stays intact for TLS.
func dial(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil, err
	}
	if len(ips) == 0 {
		return nil, errors.New("域名未返回地址")
	}
	for _, ip := range ips {
		if !public(ip) {
			return nil, ErrExcluded
		}
	}
	d := net.Dialer{Timeout: 5 * time.Second}
	for _, ip := range ips {
		var conn net.Conn
		conn, err = d.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if err == nil {
			return conn, nil
		}
	}
	return nil, err
}

type Client struct {
	hosts    map[string]bool
	includes []string
	excludes []string
	interval time.Duration
	http     *http.Client
	gate     chan struct{}
	last     map[string]time.Time
	policies map[string]policy
}

// New creates one serial client per crawl. Reuse it for pacing and robots caching.
func New(hosts []string, interval time.Duration) *Client {
	return NewWithPatterns(hosts, interval, nil, nil)
}

// NewWithPatterns applies optional URL path/query patterns in addition to host scope.
func NewWithPatterns(hosts []string, interval time.Duration, includes, excludes []string) *Client {
	allowed := make(map[string]bool)
	for _, h := range hosts {
		if h = hostname(h); h != "" {
			allowed[h] = true
		}
	}
	transport := &http.Transport{DialContext: dial, TLSHandshakeTimeout: 5 * time.Second, ResponseHeaderTimeout: 8 * time.Second,
		MaxResponseHeaderBytes: 64 << 10, MaxConnsPerHost: 1, IdleConnTimeout: 15 * time.Second}
	client := &http.Client{Transport: transport, Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return &Client{hosts: allowed, includes: compilePatterns(includes), excludes: compilePatterns(excludes), interval: max(interval, 250*time.Millisecond), http: client, gate: make(chan struct{}, 1), last: map[string]time.Time{}, policies: map[string]policy{}}
}

func compilePatterns(patterns []string) []string {
	out := make([]string, len(patterns))
	for i, pattern := range patterns {
		out[i] = robotsPath(strings.TrimSpace(pattern))
	}
	return out
}

// ResolvePage checks scope without making a request. Fetch also checks robots on every hop.
func (c *Client) ResolvePage(raw, base string) (string, error) {
	normal, err := c.resolve(raw, base)
	if err != nil {
		return "", err
	}
	if len(c.includes)+len(c.excludes) == 0 {
		return normal, nil
	}
	u, _ := url.Parse(normal)
	path := robotsPath(u.RequestURI())
	for _, pattern := range c.excludes {
		if matches(pattern, path) {
			return "", ErrExcluded
		}
	}
	if len(c.includes) == 0 {
		return normal, nil
	}
	for _, pattern := range c.includes {
		if matches(pattern, path) {
			return normal, nil
		}
	}
	return "", ErrExcluded
}

// Robots policy requests and preview metadata retain host and URL checks, not page filters.
func (c *Client) resolve(raw, base string) (string, error) {
	normal, err := Normalize(raw, base)
	if err != nil || !c.hosts[Host(normal)] {
		return "", ErrExcluded
	}
	return normal, nil
}

func (c *Client) request(ctx context.Context, raw string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, ErrExcluded
	}
	origin := req.URL.Scheme + "://" + req.URL.Host
	delay := max(c.interval, c.policies[origin].delay)
	if wait := time.Until(c.last[origin].Add(delay)); wait > 0 {
		t := time.NewTimer(wait)
		defer t.Stop()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-t.C:
		}
	}
	req.Header.Set("User-Agent", bot+"/1.0")
	c.last[origin] = time.Now()
	resp, err := c.http.Do(req)
	if err != nil {
		if errors.Is(err, ErrExcluded) {
			return nil, ErrExcluded
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errors.New("请求站点失败或超时")
	}
	return resp, nil
}

func readBounded(r io.Reader, limit int) ([]byte, error) {
	body, err := io.ReadAll(io.LimitReader(r, int64(limit)+1))
	if err != nil {
		return nil, err
	}
	if len(body) > limit {
		return nil, fmt.Errorf("%w：响应过大", ErrExcluded)
	}
	return body, nil
}

func redirect(status int) bool {
	switch status {
	case 301, 302, 303, 307, 308:
		return true
	}
	return false
}

// CheckAccess performs a normal, non-authenticated crawler request without saving content.
// It honors host allowlists, public-address checks, robots.txt, URL rules, and redirects.
func (c *Client) CheckAccess(ctx context.Context, raw string) (Page, error) {
	page, err := c.Fetch(ctx, raw)
	if errors.Is(err, ErrImagePolicyUnavailable) {
		// Access checks report whether the HTML page is reachable.
		return page, nil
	}
	return page, err
}

func (c *Client) Fetch(ctx context.Context, raw string) (Page, error) {
	select {
	case c.gate <- struct{}{}:
		defer func() { <-c.gate }()
	case <-ctx.Done():
		return Page{}, ctx.Err()
	}
	current, err := c.ResolvePage(raw, "")
	if err != nil {
		return Page{}, err
	}
	for hop := 0; hop <= maxHops; hop++ {
		u, _ := url.Parse(current)
		rules, err := c.robots(ctx, u.Scheme+"://"+u.Host)
		if err != nil {
			return Page{}, err
		}
		if !rules.allows(u.RequestURI()) {
			return Page{}, fmt.Errorf("%w：robots.txt 禁止抓取", ErrExcluded)
		}
		resp, err := c.request(ctx, current)
		if err != nil {
			return Page{}, err
		}
		if redirect(resp.StatusCode) {
			resp.Body.Close()
			current, err = c.ResolvePage(resp.Header.Get("Location"), current)
			if err != nil {
				return Page{}, err
			}
			continue
		}
		defer resp.Body.Close()
		switch resp.StatusCode {
		case 200:
		case 401, 403, 404, 410, 451:
			return Page{}, fmt.Errorf("%w：HTTP %d", ErrExcluded, resp.StatusCode)
		default:
			return Page{}, fmt.Errorf("抓取返回 HTTP %d", resp.StatusCode)
		}
		contentType := resp.Header.Get("Content-Type")
		kind, _, err := mime.ParseMediaType(contentType)
		if err != nil || (kind != "text/html" && kind != "application/xhtml+xml") {
			return Page{}, ErrExcluded
		}
		body, err := readBounded(resp.Body, maxBody)
		if err != nil {
			return Page{}, err
		}
		return c.parse(ctx, current, body, contentType, resp.Header.Values("X-Robots-Tag"), rules)
	}
	return Page{}, fmt.Errorf("%w：重定向次数超限", ErrExcluded)
}
