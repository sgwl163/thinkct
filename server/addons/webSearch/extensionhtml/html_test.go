package extensionhtml

import (
	"strings"
	"testing"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

func renderOK(t *testing.T, raw, query string) string {
	t.Helper()
	got, err := Render(raw, query)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestSaveRenderPlaceholders(t *testing.T) {
	const raw = `<a href="https://example.org/{q}?q={$q}&amp;v=1" target="_blank">{q} / {$q}</a>` +
		`<iframe src="https://example.org/{$q}#{q}"></iframe>`
	saved := renderOK(t, raw, "")
	if strings.Count(saved, "{q}") != 3 || strings.Count(saved, "{$q}") != 3 || renderOK(t, saved, "") != saved {
		t.Fatalf("template did not survive saving: %s", saved)
	}
	const query = `中 /+&?#"<b>{q}`
	const encoded = `%E4%B8%AD%20%2F%2B%26%3F%23%22%3Cb%3E%7Bq%7D`
	got := renderOK(t, saved, query)
	nodes, err := html.ParseFragment(strings.NewReader(got), &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	if err != nil || len(nodes) != 2 || nodes[0].DataAtom != atom.A || nodes[1].DataAtom != atom.Iframe {
		t.Fatalf("unexpected DOM: %s (%v)", got, err)
	}
	text := nodes[0].FirstChild
	if text == nil || text.Type != html.TextNode || text.NextSibling != nil || text.Data != query+" / "+query {
		t.Fatalf("query was not inserted once as text: %s", got)
	}
	if attr(nodes[0], "href") != "https://example.org/"+encoded+"?q="+encoded+"&v=1" ||
		attr(nodes[1], "src") != "https://example.org/"+encoded+"#"+encoded {
		t.Fatalf("URLs did not expand: %s", got)
	}
}

func TestLegacyFlashTemplateIsKept(t *testing.T) {
	const raw = `<div id="plus"><object classid="clsid:D27CDB6E-AE6D-11cf-96B8-444553540000" codebase="http://download.macromedia.com/pub/shockwave/cabs/flash/swflash.cab#version=6,0,29,0" width="540" height="470"><param name="movie" value="http://apps3.bding.com/store/static/kvt/e734b907d9a5bb905e3722fcb85c9a2.swf"><param name="quality" value="high"><embed src="http://apps3.bding.com/store/static/kvt/e734b907d9a5bb905e3722fcb85c9a2.swf" quality="high" pluginspage="http://www.macromedia.com/shockwave/download/index.cgi?P1_Prod_Version=ShockwaveFlash" type="application/x-shockwave-flash" width="540" height="470"></embed></object></div>`
	got := renderOK(t, raw, "")
	for _, token := range []string{"<object", `classid="clsid:D27CDB6E-AE6D-11cf-96B8-444553540000"`, "<param", `name="movie"`, "<embed", `src="http://apps3.bding.com/store/static/kvt/e734b907d9a5bb905e3722fcb85c9a2.swf"`, `width="540"`, `height="470"`} {
		if !strings.Contains(got, token) {
			t.Errorf("legacy Flash template missing %s: %s", token, got)
		}
	}
}

func TestLegacyHTTPIframeTemplate(t *testing.T) {
	const raw = `<div id="plus"><iframe name="weather_inc" src="http://i.tianqi.com/index.php?c=code&id=2&num=3" width="440" height="70" frameborder="0" marginwidth="0" marginheight="0" scrolling="no"></iframe></div>`
	saved := renderOK(t, raw, "")
	for _, token := range []string{`src="http://i.tianqi.com/index.php?c=code&amp;id=2&amp;num=3"`, `width="440"`, `height="70"`, `sandbox="allow-scripts"`} {
		if !strings.Contains(saved, token) {
			t.Errorf("legacy HTTP iframe missing %s: %s", token, saved)
		}
	}
	if renderOK(t, saved, "天气") != saved || renderOK(t, saved, "") != saved {
		t.Errorf("legacy HTTP iframe changed after saving: %s", saved)
	}
	const template = `<iframe src="http://example.org/widget?q={q}"></iframe>`
	got := renderOK(t, renderOK(t, template, ""), "天气 & Go")
	if !strings.Contains(got, `src="http://example.org/widget?q=%E5%A4%A9%E6%B0%94%20%26%20Go"`) {
		t.Errorf("HTTP iframe query was not encoded: %s", got)
	}
}

func TestDisallowedDestinations(t *testing.T) {
	for _, dest := range []string{
		"https://{q}.example.org/", "https://example.org:{$q}/", "https://{q}@example.org/",
		"https://example.org&#123;q&#125;/", "https://user:pass@example.org/", "https://example.org:65536/",
		"https://", "//example.org", "/relative", "javascript:void(0)", "data:text/plain,text", "https://example.org/a b", `https://example.org\path`,
	} {
		t.Run(dest, func(t *testing.T) {
			raw := `<a href="` + dest + `" target="_blank">label</a><iframe src="` + dest + `"></iframe>`
			for _, query := range []string{"", "value"} {
				got := renderOK(t, raw, query)
				if strings.Contains(got, "href=") || strings.Contains(got, "target=") || strings.Contains(got, "iframe") || !strings.Contains(got, "label") {
					t.Errorf("invalid destination retained for %q: %s", query, got)
				}
			}
		})
	}
}

func TestAllowedMarkupAndAttributes(t *testing.T) {
	raw := `<p onclick="void(0)" style="color:red">正文</p><ul><li>项目</li></ul><table><tr><th>列</th><td>值</td></tr></table>` +
		`<script>scriptText</script><style>styleText</style><object>objectText</object><embed src="https://example.org">` +
		`<a href="http://example.org/" target="_blank" rel="opener">link</a><a href="https://example.org/" target="other">same</a>` +
		`<iframe src="https://example.org/widget" width="2000" height="1" sandbox="allow-same-origin" srcdoc="doc" onload="void(0)">fallback</iframe>`
	got := renderOK(t, raw, "")
	for _, token := range []string{"<p>正文</p>", "<ul><li>项目</li></ul>", "<table>", "<th>列</th>", "<td>值</td>",
		`href="http://example.org/" target="_blank" rel="noopener noreferrer"`, `<a href="https://example.org/">same</a>`,
		`src="https://example.org/widget"`, `sandbox="allow-scripts"`, `loading="lazy"`, `referrerpolicy="no-referrer"`, `width="2000"`, `height="1"`} {
		if !strings.Contains(got, token) {
			t.Errorf("missing %s in %s", token, got)
		}
	}
	for _, token := range []string{"onclick", "onload", "style", "<script", "scriptText", "allow-same-origin", "srcdoc", "fallback"} {
		if strings.Contains(got, token) {
			t.Errorf("unexpected %s in %s", token, got)
		}
	}
	if again := renderOK(t, got, ""); got != again {
		t.Errorf("sanitization not stable: %s", again)
	}
	for _, sizes := range []string{`width="0" height="2001"`, `width="100%" height="-2"`} {
		got := renderOK(t, `<iframe src="https://example.org" `+sizes+`></iframe>`, "test")
		if !strings.Contains(got, "<iframe") || strings.Contains(got, "width=") || strings.Contains(got, "height=") {
			t.Errorf("bad dimensions: %s", got)
		}
	}
}

func TestVisibilityAndLimits(t *testing.T) {
	for _, raw := range []string{" ", `<p>&nbsp;<br></p>`, `<script>unused</script>`, `<iframe src="javascript:void(0)"></iframe>`, `<iframe srcdoc="unused"></iframe>`} {
		if got := renderOK(t, raw, ""); got != "" {
			t.Errorf("expected empty output: %s", got)
		}
	}
	if got := renderOK(t, `<div><strong>{q}`, "ok"); got != `<div><strong>ok</strong></div>` {
		t.Errorf("unclosed tags: %s", got)
	}
	for _, raw := range []string{strings.Repeat("a", 20001), strings.Repeat("&", 5000), strings.Repeat("{q}", 15) + `<a href="https://example.org/{$q}/{q}">more</a>`} {
		if _, err := Render(raw, ""); err == nil {
			t.Errorf("expected limit error for %d bytes", len(raw))
		}
	}
	renderOK(t, strings.Repeat("a", 20000), "")
	renderOK(t, strings.Repeat("{$q}", 16), strings.Repeat("中", 200))
	if _, err := Render(strings.Repeat("&", 15000), "query"); err == nil {
		t.Error("oversized rendered legacy template accepted")
	}
}
