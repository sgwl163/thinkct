package crawler

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/xml"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

const (
	maxMaps      = 10
	maxMapDepth  = 2
	maxLocations = 50000
)

type mapEntry struct {
	Location string `xml:"loc"`
	Modified string `xml:"lastmod"`
}

// Read only direct entries of the correct root. Never treat image/video locs as pages.
func parseMap(ctx context.Context, body []byte) (bool, []mapEntry, error) {
	d := xml.NewDecoder(bytes.NewReader(bytes.TrimPrefix(body, []byte("\xef\xbb\xbf"))))
	root, child := "", ""
	var entries []mapEntry
	closed := false
	for {
		if err := ctx.Err(); err != nil {
			return false, nil, err
		}
		token, err := d.Token()
		if err == io.EOF && closed {
			return root == "sitemapindex", entries, nil
		}
		if err != nil {
			return false, nil, err
		}
		switch t := token.(type) {
		case xml.StartElement:
			if closed {
				return false, nil, ErrExcluded
			}
			if root == "" {
				root = t.Name.Local
				switch root {
				case "urlset":
					child = "url"
				case "sitemapindex":
					child = "sitemap"
				default:
					return false, nil, ErrExcluded
				}
				continue
			}
			if t.Name.Local != child {
				if err := d.Skip(); err != nil {
					return false, nil, err
				}
				continue
			}
			var e mapEntry
			if err := d.DecodeElement(&e, &t); err != nil {
				return false, nil, err
			}
			if len(entries) >= maxLocations {
				return false, nil, ErrExcluded
			}
			e.Location = strings.TrimSpace(e.Location)
			if e.Location != "" && len(e.Location) <= 2048 {
				entries = append(entries, e)
			}
		case xml.EndElement:
			closed = true
		case xml.Directive:
			return false, nil, ErrExcluded
		case xml.CharData:
			if len(bytes.TrimSpace(t)) != 0 {
				return false, nil, ErrExcluded
			}
		}
	}
}

func (c *Client) mapBody(ctx context.Context, current string) ([]byte, error) {
	for hop := 0; hop <= maxHops; hop++ {
		u, err := url.Parse(current)
		if err != nil {
			return nil, ErrExcluded
		}
		p, err := c.robots(ctx, u.Scheme+"://"+u.Host)
		if err != nil {
			return nil, err
		}
		if !p.allows(u.RequestURI()) {
			return nil, ErrExcluded
		}
		resp, err := c.request(ctx, current)
		if err != nil {
			return nil, err
		}
		if redirect(resp.StatusCode) {
			resp.Body.Close()
			current, err = c.ResolvePage(resp.Header.Get("Location"), current)
			if err != nil {
				return nil, err
			}
			continue
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, ErrExcluded
		}
		var flags directives
		for _, v := range resp.Header.Values("X-Robots-Tag") {
			flags.header(v)
		}
		if flags.noFollow {
			return nil, ErrExcluded
		}
		r := bufio.NewReader(io.LimitReader(resp.Body, maxBody+1))
		if magic, _ := r.Peek(2); bytes.Equal(magic, []byte{0x1f, 0x8b}) {
			gz, err := gzip.NewReader(r)
			if err != nil {
				return nil, err
			}
			defer gz.Close()
			return readBounded(gz, maxBody)
		}
		return readBounded(r, maxBody)
	}
	return nil, ErrExcluded
}

func modifiedHint(raw string) time.Time {
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t
	}
	t, _ := time.Parse(time.DateOnly, raw)
	return t
}

// Discover returns only candidates. Fetch still evaluates robots and page directives.
func (c *Client) Discover(ctx context.Context, seed string, budget int) []string {
	if budget <= 0 || ctx.Err() != nil {
		return nil
	}
	budget = min(budget, 5000)
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	select {
	case c.gate <- struct{}{}:
		defer func() { <-c.gate }()
	case <-ctx.Done():
		return nil
	}
	seed, err := c.ResolvePage(seed, "")
	if err != nil {
		return nil
	}
	u, _ := url.Parse(seed)
	origin := u.Scheme + "://" + u.Host
	p, err := c.robots(ctx, origin)
	if err != nil {
		return nil
	}
	roots := p.sitemaps
	if len(roots) == 0 {
		roots = []string{origin + "/sitemap.xml"}
	}
	type file struct {
		raw   string
		depth int
	}
	var queue []file
	seen := map[string]bool{}
	addMap := func(raw string, depth int) {
		if len(seen) >= maxMaps || depth > maxMapDepth {
			return
		}
		if s, e := c.ResolvePage(raw, ""); e == nil && !seen[s] {
			seen[s] = true
			queue = append(queue, file{s, depth})
		}
	}
	for _, raw := range roots {
		addMap(raw, 0)
	}
	var links []string
	hints := map[string]time.Time{seed: {}}
	for i := 0; i < len(queue) && ctx.Err() == nil && len(links) < budget; i++ {
		f := queue[i]
		body, err := c.mapBody(ctx, f.raw)
		if err != nil {
			continue
		}
		index, entries, err := parseMap(ctx, body)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if ctx.Err() != nil || len(links) >= budget {
				break
			}
			if index {
				addMap(entry.Location, f.depth+1)
				continue
			}
			link, err := c.ResolvePage(entry.Location, "")
			if err != nil {
				continue
			}
			if _, ok := hints[link]; ok {
				continue
			}
			hints[link] = modifiedHint(entry.Modified)
			links = append(links, link)
		}
	}
	// Prioritize recent candidates within the bounded sample, never skip on lastmod alone.
	sort.SliceStable(links, func(i, j int) bool { return hints[links[i]].After(hints[links[j]]) })
	return links
}
