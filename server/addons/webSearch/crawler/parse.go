package crawler

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
	"unicode"

	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
)

type Page struct {
	URL         string // Allowed same-origin canonical, otherwise the final response URL.
	Title       string
	Text        string
	Snippet     string
	ImageURL    string
	Language    string
	PublishedAt *time.Time
	Links       []string
	NoIndex     bool
}

type rule struct {
	path  string
	allow bool
}

type policy struct {
	sitemaps []string
	rules    []rule
	delay    time.Duration
}

// Compare unreserved octets literally. Encoded delimiters such as %2F stay distinct.
func robotsPath(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch == '%' && i+2 < len(s) {
			if decoded, err := url.PathUnescape(s[i : i+3]); err == nil {
				ch = decoded[0]
				i += 2
				if ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || strings.ContainsRune("-._~", rune(ch)) {
					b.WriteByte(ch)
					continue
				}
				b.WriteByte('%')
				b.WriteByte(hex[ch>>4])
				b.WriteByte(hex[ch&15])
				continue
			}
		}
		if ch >= 128 || ch == ' ' {
			b.WriteByte('%')
			b.WriteByte(hex[ch>>4])
			b.WriteByte(hex[ch&15])
		} else {
			b.WriteByte(ch)
		}
	}
	return b.String()
}

func matches(pattern, path string) bool {
	pattern, anchored := strings.CutSuffix(pattern, "$")
	prefix, rest, wildcard := strings.Cut(pattern, "*")
	if !wildcard {
		return path == prefix || !anchored && strings.HasPrefix(path, prefix)
	}
	path, ok := strings.CutPrefix(path, prefix)
	if !ok {
		return false
	}
	for {
		part, remaining, more := strings.Cut(rest, "*")
		if !more && anchored {
			return strings.HasSuffix(path, part)
		}
		_, after, found := strings.Cut(path, part)
		if !found || !more {
			return found
		}
		path, rest = after, remaining
	}
}

func (p policy) allows(path string) bool {
	path = robotsPath(path)
	best, allowed := -1, true
	for _, r := range p.rules {
		if matches(r.path, path) {
			length := len(strings.TrimSuffix(r.path, "$")) - strings.Count(r.path, "*")
			if length > best || length == best && r.allow {
				best, allowed = length, r.allow
			}
		}
	}
	return allowed
}

func (c *Client) robots(ctx context.Context, origin string) (policy, error) {
	if p, ok := c.policies[origin]; ok {
		return p, nil
	}
	var p policy
	current := origin + "/robots.txt"
	for hop := 0; hop <= maxHops; hop++ {
		resp, err := c.request(ctx, current)
		if err != nil {
			return p, err
		}
		if redirect(resp.StatusCode) {
			resp.Body.Close()
			current, err = c.resolve(resp.Header.Get("Location"), current)
			if err != nil {
				return p, err
			}
			continue
		}
		defer resp.Body.Close()
		switch resp.StatusCode {
		case http.StatusOK:
			body, err := readBounded(resp.Body, maxRobots)
			if err != nil {
				return p, err
			}
			p = parseRobots(body)
		case 204, 404, 410:
			// No policy published.
		case 401, 403, 451:
			p.rules = []rule{{path: "/"}}
		default:
			return p, fmt.Errorf("robots.txt 暂时不可用，HTTP %d", resp.StatusCode)
		}
		c.policies[origin] = p
		return p, nil
	}
	return p, fmt.Errorf("robots.txt 重定向次数超限")
}

func parseRobots(body []byte) policy {
	// Group consecutive user-agent lines; merge matching groups, falling back to * only if none match.
	var generic, specific policy
	var anySpecific, inRules, wildcard, exact bool
	text := strings.TrimPrefix(string(body), "\xef\xbb\xbf")
	for line := range strings.FieldsFuncSeq(text, func(r rune) bool { return r == '\r' || r == '\n' }) {
		line, _, _ = strings.Cut(line, "#")
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key, value = strings.ToLower(strings.TrimSpace(key)), strings.TrimSpace(value)
		// Sitemap declarations are global, independent of user-agent groups.
		if key == "sitemap" && value != "" && len(generic.sitemaps) < maxMaps {
			generic.sitemaps = append(generic.sitemaps, value)
			specific.sitemaps = generic.sitemaps
			continue
		}
		if key == "user-agent" {
			if inRules {
				wildcard, exact, inRules = false, false, false
			}
			wildcard = wildcard || value == "*"
			exact = exact || strings.EqualFold(value, bot)
			anySpecific = anySpecific || exact
			continue
		}
		if key != "allow" && key != "disallow" && key != "crawl-delay" {
			continue
		}
		inRules = true
		if value == "" || !exact && !wildcard {
			continue
		}
		p := &generic
		if exact {
			p = &specific
		}
		if key == "crawl-delay" {
			if d, err := time.ParseDuration(value + "s"); err == nil {
				p.delay = max(p.delay, d)
			}
		} else {
			p.rules = append(p.rules, rule{path: robotsPath(value), allow: key == "allow"})
		}
	}
	if anySpecific {
		return specific
	}
	return generic
}

func attr(n *html.Node, name string) string {
	for _, a := range n.Attr {
		if a.Key == name {
			return strings.TrimSpace(a.Val)
		}
	}
	return ""
}

func hasDirective(value, directive string) bool {
	for part := range strings.FieldsFuncSeq(value, func(r rune) bool { return r == ',' || r == ';' || unicode.IsSpace(r) }) {
		if strings.EqualFold(part, directive) {
			return true
		}
	}
	return false
}

type directives struct{ noIndex, noFollow, noImageIndex bool }

func (d *directives) apply(value string) {
	none := hasDirective(value, "none")
	d.noIndex = d.noIndex || none || hasDirective(value, "noindex")
	d.noFollow = d.noFollow || none || hasDirective(value, "nofollow")
	d.noImageIndex = d.noImageIndex || hasDirective(value, "noimageindex") || maxImagePreviewNone(value)
}

func maxImagePreviewNone(value string) bool {
	for part := range strings.FieldsFuncSeq(value, func(r rune) bool { return r == ',' || r == ';' || unicode.IsSpace(r) }) {
		name, setting, scoped := strings.Cut(part, ":")
		if scoped && strings.EqualFold(name, "max-image-preview") && strings.EqualFold(setting, "none") {
			return true
		}
	}
	return false
}

func (d *directives) header(value string) {
	applies := true
	for part := range strings.SplitSeq(value, ",") {
		part = strings.TrimSpace(part)
		if name, setting, scoped := strings.Cut(part, ":"); scoped {
			name = strings.TrimSpace(name)
			switch strings.ToLower(name) {
			case "max-image-preview":
				if applies && strings.EqualFold(strings.TrimSpace(setting), "none") {
					d.noImageIndex = true
				}
				continue
			case "max-snippet", "max-video-preview", "unavailable_after":
				continue
			default:
				applies = name == "*" || strings.EqualFold(name, bot)
				part = setting
			}
		}
		if applies {
			d.apply(part)
		}
	}
}

func (c *Client) parse(raw string, body []byte, contentType string, headers []string, robots policy) (Page, error) {
	reader, err := charset.NewReader(bytes.NewReader(body), contentType)
	if err != nil {
		return Page{}, err
	}
	root, err := html.Parse(reader)
	if err != nil {
		return Page{}, err
	}
	page := Page{URL: raw}
	var flags directives
	for _, h := range headers {
		flags.header(h)
	}
	var text strings.Builder
	var canonical, ogTitle, ogDescription string
	type imageCandidate struct {
		priority int
		url      string
	}
	var imageCandidates []imageCandidate
	base, baseSet := raw, false
	seen := map[string]bool{raw: true}
	var visit func(*html.Node, bool)
	visit = func(n *html.Node, skipText bool) {
		if n.Type == html.TextNode && !skipText && text.Len() < 400000 {
			if s := strings.TrimSpace(n.Data); s != "" {
				text.WriteString(s)
				text.WriteByte(' ')
			}
		}
		if n.Type == html.ElementNode {
			switch n.Data {
			case "script", "style", "noscript", "svg", "canvas", "template":
				return
			case "head", "nav", "footer", "header", "aside":
				skipText = true
			case "html":
				page.Language = clip(attr(n, "lang"), 20)
			case "base":
				if href := attr(n, "href"); href != "" && !baseSet {
					base, _ = Normalize(href, raw)
					baseSet = true
				}
			case "title":
				if page.Title == "" && n.FirstChild != nil {
					page.Title = clip(n.FirstChild.Data, 500)
				}
				return
			case "meta":
				content := attr(n, "content")
				switch strings.ToLower(attr(n, "name")) {
				case "robots", strings.ToLower(bot):
					flags.apply(content)
				case "description":
					if page.Snippet == "" {
						page.Snippet = clip(content, 1000)
					}
				case "language":
					if page.Language == "" {
						page.Language = clip(content, 20)
					}
				case "date":
					if page.PublishedAt == nil {
						page.PublishedAt = parseTime(content)
					}
				}
				property := strings.ToLower(attr(n, "property"))
				name := strings.ToLower(attr(n, "name"))
				priority := 0
				switch property {
				case "og:image:secure_url":
					priority = 1
				case "og:image", "og:image:url":
					priority = 2
				}
				if name == "twitter:image" || name == "twitter:image:src" {
					priority = 3
				}
				if priority > 0 && content != "" && len(imageCandidates) < 16 {
					imageCandidates = append(imageCandidates, imageCandidate{priority: priority, url: content})
				}
				switch property {
				case "og:title":
					ogTitle = content
				case "og:description":
					ogDescription = content
				case "article:published_time":
					if page.PublishedAt == nil {
						page.PublishedAt = parseTime(content)
					}
				}
			case "time":
				if !skipText && page.PublishedAt == nil {
					page.PublishedAt = parseTime(attr(n, "datetime"))
				}
			case "link":
				if canonical == "" && hasDirective(attr(n, "rel"), "canonical") {
					canonical = attr(n, "href")
				}
				if hasDirective(attr(n, "rel"), "image_src") && len(imageCandidates) < 16 {
					if image := attr(n, "href"); image != "" {
						imageCandidates = append(imageCandidates, imageCandidate{priority: 4, url: image})
					}
				}
			case "a":
				href := attr(n, "href")
				if !flags.noFollow && len(page.Links) < 1000 && href != "" && !strings.HasPrefix(href, "#") && !hasDirective(attr(n, "rel"), "nofollow") {
					if link, err := c.ResolvePage(href, base); err == nil && !seen[link] {
						seen[link] = true
						page.Links = append(page.Links, link)
					}
				}
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			visit(child, skipText)
		}
	}
	visit(root, false)
	if flags.noFollow {
		page.Links = nil
	}
	if flags.noIndex {
		page.ImageURL = ""
		return Page{URL: raw, NoIndex: true, Links: page.Links}, fmt.Errorf("%w：页面声明不允许索引", ErrExcluded)
	}
	if link, err := c.ResolvePage(canonical, base); err == nil {
		original, _ := url.Parse(raw)
		target, _ := url.Parse(link)
		if target.Scheme == original.Scheme && target.Host == original.Host && robots.allows(target.RequestURI()) {
			page.URL = link
		}
	}
	if !flags.noImageIndex {
		sort.SliceStable(imageCandidates, func(i, j int) bool { return imageCandidates[i].priority < imageCandidates[j].priority })
		for _, candidate := range imageCandidates {
			resolved, resolveErr := c.resolve(candidate.url, base)
			if resolveErr != nil {
				continue
			}
			if strings.HasPrefix(resolved, "https://") {
				page.ImageURL = resolved
				break
			}
		}
	}
	page.Text = clip(text.String(), 100000)
	if page.Title == "" {
		page.Title = clip(ogTitle, 500)
	}
	if page.Snippet == "" {
		page.Snippet = clip(ogDescription, 1000)
	}
	if page.Snippet == "" {
		page.Snippet = clip(page.Text, 1000)
	}
	return page, nil
}

func clip(value string, limit int) string {
	value = strings.Join(strings.Fields(value), " ")
	for i := range value {
		if limit == 0 {
			return value[:i]
		}
		limit--
	}
	return value
}

func parseTime(value string) *time.Time {
	for _, layout := range []string{time.RFC3339, "2006-01-02", "2006-01-02 15:04:05"} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return &parsed
		}
	}
	return nil
}
