package crawler

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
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
	ImageURL    string // Derived cover image for existing crawler consumers.
	Images      []Image
	ImageStats  ImageStats
	Language    string
	PublishedAt *time.Time
	Links       []string
	NoIndex     bool
}

type Image struct {
	URL         string
	Description string
	AltText     string
	Title       string
	Source      string
	Width       int
	Height      int
}

type ImageStats struct {
	Candidates        int
	Kept              int
	Filtered          int
	Duplicates        int
	ScopeFiltered     int
	RobotsFiltered    int
	QualityFiltered   int
	LimitFiltered     int
	DirectiveFiltered int
	PolicyError       bool
	Suppressed        bool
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
	for part := range strings.FieldsFuncSeq(value, func(r rune) bool { return r == ',' || r == ';' }) {
		fields := strings.Fields(strings.ReplaceAll(part, ":", " : "))
		for i := 0; i < len(fields); i++ {
			name := strings.ToLower(fields[i])
			if i+1 < len(fields) && fields[i+1] == ":" {
				i++
				if i+1 < len(fields) {
					i++
					if name == "max-image-preview" && strings.EqualFold(fields[i], "none") {
						d.noImageIndex = true
					}
				}
				continue
			}
			switch name {
			case "none":
				d.noIndex, d.noFollow = true, true
			case "noindex":
				d.noIndex = true
			case "nofollow":
				d.noFollow = true
			case "noimageindex":
				d.noImageIndex = true
			}
		}
	}
}

func (d *directives) header(value string) {
	applies := true
	for part := range strings.FieldsFuncSeq(value, func(r rune) bool { return r == ',' || r == ';' }) {
		if name, setting, scoped := strings.Cut(part, ":"); scoped {
			name = strings.TrimSpace(name)
			switch strings.ToLower(name) {
			case "max-image-preview", "max-snippet", "max-video-preview", "unavailable_after":
				// These directives have a colon, but are not agent scopes.
			default:
				if len(strings.Fields(name)) == 1 {
					applies = name == "*" || strings.EqualFold(name, bot)
					part = setting
				}
			}
		}
		if applies {
			d.apply(part)
		}
	}
}

const (
	maxImageCandidates   = 300
	maxImages            = 30
	maxImageURL          = 2048
	maxImageDescription  = 1000
	maxImageAltText      = 1000
	maxImageTitle        = 500
	maxImageSource       = 16
	maxSnippetCharacters = 1000
)

type imageCandidate struct {
	priority    int
	url         string
	description string
	altText     string
	title       string
	source      string
	width       int
	height      int
	decorative  bool
}

func imagePriority(source string) int {
	switch source {
	case "og":
		return 1
	case "twitter":
		return 2
	case "image_src":
		return 3
	case "picture":
		return 4
	case "img_srcset":
		return 5
	case "lazy":
		return 6
	default:
		return 7
	}
}

func imageSource(source string) string {
	switch source {
	case "og_image":
		return "og"
	case "picture_srcset", "picture_src":
		return "picture"
	case "img_lazy":
		return "lazy"
	case "img_src":
		return "img"
	default:
		return source
	}
}

func imageDimension(value string) int {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0
	}
	width, _, _ := strings.Cut(value, "w")
	if width == value {
		width, _, _ = strings.Cut(value, "x")
	}
	n, err := strconv.Atoi(strings.TrimSpace(width))
	if err != nil || n < 0 || n > 100000 {
		return 0
	}
	return n
}

func srcsetCandidates(value, source string, metadata imageCandidate) []imageCandidate {
	var candidates []imageCandidate
	for _, entry := range strings.Split(value, ",") {
		fields := strings.Fields(strings.TrimSpace(entry))
		if len(fields) == 0 {
			continue
		}
		candidate := metadata
		candidate.url, candidate.source = fields[0], source
		if len(fields) > 1 {
			if strings.HasSuffix(fields[1], "w") && candidate.width == 0 {
				candidate.width = imageDimension(fields[1])
			} else if strings.HasSuffix(fields[1], "x") && candidate.width == 0 {
				if density, err := strconv.ParseFloat(strings.TrimSuffix(fields[1], "x"), 64); err == nil && density > 0 {
					candidate.width = int(density * 1000)
				}
			}
		}
		candidate.priority = imagePriority(source)
		candidates = append(candidates, candidate)
	}
	return candidates
}

func imagePlaceholder(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return true
	}
	name := strings.ToLower(u.Path)
	for _, marker := range []string{"placeholder", "place-holder", "spacer", "transparent", "blank.gif", "pixel", "1x1", "tracking"} {
		if strings.Contains(name, marker) {
			return true
		}
	}
	return false
}

func qualityImage(candidate imageCandidate) bool {
	if candidate.decorative || imagePlaceholder(candidate.url) {
		return false
	}
	if candidate.width > 0 && candidate.height > 0 && (candidate.width <= 24 && candidate.height <= 24 || candidate.width <= 1 || candidate.height <= 1) {
		return false
	}
	return true
}

func imageAttr(n *html.Node, names ...string) string {
	for _, name := range names {
		if value := attr(n, name); value != "" {
			return value
		}
	}
	return ""
}

func figureCaption(n *html.Node) string {
	var caption strings.Builder
	var walk func(*html.Node)
	walk = func(current *html.Node) {
		if current.Type == html.ElementNode && (current.Data == "script" || current.Data == "style") {
			return
		}
		if current.Type == html.TextNode && caption.Len() < 2000 {
			caption.WriteString(current.Data)
			caption.WriteByte(' ')
		}
		for child := current.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	var find func(*html.Node)
	find = func(current *html.Node) {
		if current.Type == html.ElementNode && current.Data == "figcaption" {
			walk(current)
			return
		}
		for child := current.FirstChild; child != nil; child = child.NextSibling {
			find(child)
			if caption.Len() > 0 {
				return
			}
		}
	}
	find(n)
	return clip(caption.String(), 1000)
}

func decorativeImage(n *html.Node) bool {
	if role := strings.ToLower(attr(n, "role")); role == "presentation" || role == "none" {
		return true
	}
	if strings.EqualFold(attr(n, "aria-hidden"), "true") {
		return true
	}
	for _, token := range strings.Fields(strings.ToLower(attr(n, "class"))) {
		switch token {
		case "icon", "decorative", "spacer", "placeholder":
			return true
		}
	}
	return false
}

func (c *Client) parse(ctx context.Context, raw string, body []byte, contentType string, headers []string, robots policy) (Page, error) {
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
	var canonical, ogTitle, ogDescription, metaDescription string
	var imageCandidates []imageCandidate
	ogImageIndex, twitterImageIndex := -1, -1
	addCandidate := func(candidate imageCandidate) int {
		if strings.TrimSpace(candidate.url) == "" {
			return -1
		}
		page.ImageStats.Candidates++
		if len(imageCandidates) >= maxImageCandidates {
			page.ImageStats.Filtered++
			page.ImageStats.LimitFiltered++
			return -1
		}
		if candidate.priority == 0 {
			candidate.priority = imagePriority(candidate.source)
		}
		imageCandidates = append(imageCandidates, candidate)
		return len(imageCandidates) - 1
	}
	base, baseSet := raw, false
	seenLinks := map[string]bool{raw: true}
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
				property := strings.ToLower(attr(n, "property"))
				name := strings.ToLower(attr(n, "name"))
				switch name {
				case "robots", strings.ToLower(bot):
					flags.apply(content)
				case "description":
					if metaDescription == "" {
						metaDescription = clip(content, 1000)
					}
				case "language":
					if page.Language == "" {
						page.Language = clip(content, 20)
					}
				case "date":
					if page.PublishedAt == nil {
						page.PublishedAt = parseTime(content)
					}
				case "twitter:image", "twitter:image:src":
					twitterImageIndex = addCandidate(imageCandidate{url: content, source: "twitter"})
				case "twitter:image:alt":
					if twitterImageIndex >= 0 {
						imageCandidates[twitterImageIndex].altText = clip(content, 1000)
					}
				case "twitter:title":
					if page.Title == "" {
						page.Title = clip(content, 500)
					}
				case "twitter:description":
					if ogDescription == "" {
						ogDescription = clip(content, 1000)
					}
				}
				switch property {
				case "og:image", "og:image:url":
					if content != "" {
						ogImageIndex = addCandidate(imageCandidate{url: content, source: "og_image"})
					}
				case "og:image:secure_url":
					if ogImageIndex >= 0 {
						imageCandidates[ogImageIndex].url = content
					}
				case "og:image:alt":
					if ogImageIndex >= 0 {
						imageCandidates[ogImageIndex].altText = clip(content, 1000)
					}
				case "og:image:description":
					if ogImageIndex >= 0 {
						imageCandidates[ogImageIndex].description = clip(content, 1000)
					}
				case "og:image:title":
					if ogImageIndex >= 0 {
						imageCandidates[ogImageIndex].title = clip(content, 500)
					}
				case "og:image:width":
					if ogImageIndex >= 0 {
						imageCandidates[ogImageIndex].width = imageDimension(content)
					}
				case "og:image:height":
					if ogImageIndex >= 0 {
						imageCandidates[ogImageIndex].height = imageDimension(content)
					}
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
				if hasDirective(attr(n, "rel"), "image_src") {
					addCandidate(imageCandidate{url: attr(n, "href"), source: "image_src"})
				}
			case "source":
				if srcset := imageAttr(n, "srcset", "data-srcset"); srcset != "" {
					for _, candidate := range srcsetCandidates(srcset, "picture_srcset", imageCandidate{}) {
						addCandidate(candidate)
					}
				}
				if src := imageAttr(n, "src", "data-src", "data-original"); src != "" {
					addCandidate(imageCandidate{url: src, source: "picture_src"})
				}
			case "img":
				metadata := imageCandidate{
					altText:     clip(attr(n, "alt"), 1000),
					title:       clip(attr(n, "title"), 500),
					description: figureCaption(n),
					width:       imageDimension(attr(n, "width")),
					height:      imageDimension(attr(n, "height")),
					decorative:  decorativeImage(n) || attr(n, "alt") == "" && strings.EqualFold(attr(n, "aria-hidden"), "true"),
				}
				if srcset := attr(n, "srcset"); srcset != "" {
					for _, candidate := range srcsetCandidates(srcset, "img_srcset", metadata) {
						addCandidate(candidate)
					}
				}
				for _, key := range []string{"data-srcset", "data-lazy-srcset"} {
					if srcset := attr(n, key); srcset != "" {
						for _, candidate := range srcsetCandidates(srcset, "img_lazy", metadata) {
							addCandidate(candidate)
						}
					}
				}
				for _, key := range []string{"data-src", "data-lazy-src", "data-original", "data-original-src", "data-actualsrc", "data-echo", "data-url", "data-lazy"} {
					if src := attr(n, key); src != "" {
						candidate := metadata
						candidate.url, candidate.source = src, "img_lazy"
						addCandidate(candidate)
					}
				}
				if src := attr(n, "src"); src != "" {
					candidate := metadata
					candidate.url, candidate.source = src, "img_src"
					addCandidate(candidate)
				}
			case "a":
				href := attr(n, "href")
				if !flags.noFollow && len(page.Links) < 1000 && href != "" && !strings.HasPrefix(href, "#") && !hasDirective(attr(n, "rel"), "nofollow") {
					if link, err := c.ResolvePage(href, base); err == nil && !seenLinks[link] {
						seenLinks[link] = true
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
	if page.Title == "" {
		page.Title = clip(ogTitle, 500)
	}
	page.Text = clip(text.String(), 100000)
	if page.Snippet == "" {
		page.Snippet = clip(metaDescription, maxSnippetCharacters)
	}
	if page.Snippet == "" {
		page.Snippet = clip(ogDescription, maxSnippetCharacters)
	}
	if page.Snippet == "" {
		page.Snippet = clip(text.String(), maxSnippetCharacters)
	}
	if flags.noIndex || flags.noImageIndex {
		page.ImageStats.Suppressed = true
		page.ImageStats.DirectiveFiltered = len(imageCandidates)
		page.ImageStats.Filtered += page.ImageStats.DirectiveFiltered
	}
	if flags.noIndex {
		return Page{URL: raw, NoIndex: true, Links: page.Links, ImageStats: page.ImageStats}, fmt.Errorf("%w：页面声明不允许索引", ErrExcluded)
	}
	if link, err := c.ResolvePage(canonical, base); err == nil {
		original, _ := url.Parse(raw)
		target, _ := url.Parse(link)
		if target.Scheme == original.Scheme && target.Host == original.Host && robots.allows(target.RequestURI()) {
			page.URL = link
		}
	}
	if flags.noImageIndex {
		return page, nil
	}

	merged := make([]Image, 0, len(imageCandidates))
	indices := make(map[string]int, len(imageCandidates))
	for _, candidate := range imageCandidates {
		resolved, resolveErr := c.resolve(candidate.url, base)
		if resolveErr != nil {
			page.ImageStats.Filtered++
			page.ImageStats.ScopeFiltered++
			continue
		}
		parsed, _ := url.Parse(resolved)
		if parsed.Scheme != "https" || len(resolved) > maxImageURL {
			page.ImageStats.Filtered++
			page.ImageStats.ScopeFiltered++
			continue
		}
		if index, ok := indices[resolved]; ok {
			page.ImageStats.Duplicates++
			current := &merged[index]
			if current.Description == "" {
				current.Description = clip(candidate.description, maxImageDescription)
			}
			if current.AltText == "" {
				current.AltText = clip(candidate.altText, maxImageAltText)
			}
			if current.Title == "" {
				current.Title = clip(candidate.title, maxImageTitle)
			}
			if current.Width == 0 || candidate.width > current.Width {
				current.Width = candidate.width
			}
			if current.Height == 0 || candidate.height > current.Height {
				current.Height = candidate.height
			}
			continue
		}
		indices[resolved] = len(merged)
		source := candidate.source
		if len(source) > maxImageSource {
			source = source[:maxImageSource]
		}
		merged = append(merged, Image{URL: resolved, Description: clip(candidate.description, maxImageDescription), AltText: clip(candidate.altText, maxImageAltText), Title: clip(candidate.title, maxImageTitle), Source: source, Width: candidate.width, Height: candidate.height})
	}

	originURL, _ := url.Parse(raw)
	pageOrigin := originURL.Scheme + "://" + originURL.Host
	imagePolicies := map[string]policy{pageOrigin: robots}
	policyFailed := map[string]bool{}
	decorative := make(map[string]bool, len(imageCandidates))
	for _, candidate := range imageCandidates {
		if resolved, resolveErr := c.resolve(candidate.url, base); resolveErr == nil {
			if _, ok := indices[resolved]; ok {
				if previous, exists := decorative[resolved]; exists {
					decorative[resolved] = previous && candidate.decorative
				} else {
					decorative[resolved] = candidate.decorative
				}
			}
		}
	}
	for _, image := range merged {
		if candidateDecorative := decorative[image.URL]; candidateDecorative || imagePlaceholder(image.URL) || image.Width > 0 && image.Height > 0 && image.Width <= 24 && image.Height <= 24 || image.Width > 0 && image.Width <= 1 || image.Height > 0 && image.Height <= 1 {
			page.ImageStats.Filtered++
			page.ImageStats.QualityFiltered++
			continue
		}
		imageURL, _ := url.Parse(image.URL)
		imageOrigin := imageURL.Scheme + "://" + imageURL.Host
		if _, ok := imagePolicies[imageOrigin]; !ok && !policyFailed[imageOrigin] {
			imagePolicy, policyErr := c.robots(ctx, imageOrigin)
			if policyErr != nil {
				policyFailed[imageOrigin] = true
				page.ImageStats.PolicyError = true
			} else {
				imagePolicies[imageOrigin] = imagePolicy
			}
		}
		if policyFailed[imageOrigin] {
			continue
		}
		if !imagePolicies[imageOrigin].allows(imageURL.RequestURI()) {
			page.ImageStats.Filtered++
			page.ImageStats.RobotsFiltered++
			continue
		}
		if len(page.Images) >= maxImages {
			page.ImageStats.Filtered++
			page.ImageStats.LimitFiltered++
			continue
		}
		page.Images = append(page.Images, image)
	}
	if page.ImageStats.PolicyError {
		// A partial image set must never replace the last successful snapshot.
		page.Images = nil
		return page, ErrImagePolicyUnavailable
	}
	for i := range page.Images {
		if page.Images[i].Description == "" {
			page.Images[i].Description = page.Images[i].AltText
			if page.Images[i].Description == "" {
				page.Images[i].Description = page.Images[i].Title
			}
		}
	}
	page.ImageStats.Kept = len(page.Images)
	if len(page.Images) > 0 {
		page.ImageURL = page.Images[0].URL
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
