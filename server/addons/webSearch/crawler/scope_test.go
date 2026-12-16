package crawler

import (
	"errors"
	"slices"
	"testing"
)

func TestPagePatterns(t *testing.T) {
	c := NewWithPatterns([]string{"example.org"}, 0, []string{"/$", "/docs/", "/产品/"}, []string{"/docs/private/", "/*?*preview=", "/*.pdf$"})
	for raw, want := range map[string]bool{
		"/": true, "/?id=1": false, "/docs/guide#top": true, "/Docs/guide": false, "/产品/一": true, "/docs/private/a": false, "/docs/%70rivate/a": false, "/docs/a?x=1&preview=yes": false, "/docs/a.pdf": false, "/docs/a.pdf?id=1": true, "https://other.org/docs/": false, "http://127.0.0.1/docs/": false,
	} {
		if _, err := c.ResolvePage(raw, testOrigin); (err == nil) != want {
			t.Errorf("%q: want allowed=%v, got %v", raw, want, err)
		}
	}
}

func TestPageScopeAtFetchAndDiscovery(t *testing.T) {
	c := scripted(t,
		reply{url: testOrigin + "/robots.txt", status: 302, location: "/policy"},
		reply{url: testOrigin + "/policy", status: 200, body: "User-agent: *\nDisallow: /docs/blocked"},
		reply{url: testOrigin + "/docs/go", status: 302, location: "/other"},
		reply{url: testOrigin + "/docs/a", status: 200, body: `<link rel="canonical" href="/other"><a href="/other">skip</a><a href="b">ok</a>`},
	)
	c.includes = compilePatterns([]string{"/docs/"})
	for _, path := range []string{"/", "/docs/blocked", "/docs/go"} {
		if _, err := c.Fetch(t.Context(), testOrigin+path); !errors.Is(err, ErrExcluded) {
			t.Fatalf("%s: %v", path, err)
		}
	}
	p, err := c.Fetch(t.Context(), testOrigin+"/docs/a")
	if err != nil || p.URL != testOrigin+"/docs/a" || !slices.Equal(p.Links, []string{testOrigin + "/docs/b"}) {
		t.Fatalf("page=%+v err=%v", p, err)
	}
}
