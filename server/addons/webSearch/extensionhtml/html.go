// Package extensionhtml 统一处理扩展模板的保存、预览与公开展示。
package extensionhtml

import (
	"net/url"
	"strconv"
	"strings"
	"unicode"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/microcosm-cc/bluemonday"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const (
	maxBytes         = 20000
	maxPlaceholders  = 16
	maxRenderedBytes = 64 << 10
)

var policy = newPolicy()

func newPolicy() *bluemonday.Policy {
	p := bluemonday.NewPolicy()
	p.AllowElements("p", "br", "hr", "span", "div", "h1", "h2", "h3", "h4", "h5", "h6", "b", "strong", "i", "em", "u", "s", "small", "sub", "sup", "mark", "pre", "code", "blockquote", "ul", "ol", "li", "dl", "dt", "dd", "table", "caption", "thead", "tbody", "tfoot", "tr", "td", "th", "a", "iframe", "object", "embed", "param")
	p.SkipElementsContent("svg", "math", "template")
	p.AllowElementsContent("object")
	// 保留 URL 模板原文，避免提前转义路径中的花括号。下方在 DOM 中校验模板和最终地址。
	p.RequireParseableURLs(false)
	p.AllowAttrs("href", "target", "title").OnElements("a")
	p.AllowAttrs("src", "width", "height", "title").OnElements("iframe")
	// 兼容旧版日历、天气代码常见的 object/embed/param 写法。
	p.AllowAttrs("classid", "codebase", "data", "type", "width", "height").OnElements("object")
	p.AllowAttrs("src", "quality", "pluginspage", "type", "width", "height").OnElements("embed")
	p.AllowAttrs("name", "value").OnElements("param")
	return p
}

// RenderPair 对正文和侧栏应用相同的过滤和占位符规则。
func RenderPair(content, sidebar, query string) (string, string, error) {
	content, err := Render(content, query)
	if err != nil {
		return "", "", err
	}
	sidebar, err = Render(sidebar, query)
	if err != nil {
		return "", "", err
	}
	return content, sidebar, nil
}

// Render 的空查询表示保存模板。展示时仍需过滤，避免旧数据绕过当前策略。
func Render(raw, query string) (string, error) {
	if len(raw) > maxBytes {
		return "", gerror.New("扩展 HTML 每个字段不能超过20000字节")
	}
	if strings.TrimSpace(raw) == "" {
		return "", nil
	}
	root := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div}
	sanitized := policy.Sanitize(raw)
	nodes, err := html.ParseFragment(strings.NewReader(sanitized), root)
	if err != nil {
		return "", gerror.Wrap(err, "扩展 HTML 解析失败")
	}
	for _, node := range nodes {
		root.AppendChild(node)
	}
	// 同时适用于路径、参数与片段，空格统一使用 %20。替换一次，避免递归展开查询词。
	encoded := strings.ReplaceAll(url.QueryEscape(query), "+", "%20")
	text := strings.NewReplacer("{q}", query, "{$q}", query)
	link := strings.NewReplacer("{q}", encoded, "{$q}", encoded)
	remaining := maxPlaceholders
	var visible bool
	var walk func(*html.Node) error
	walk = func(parent *html.Node) error {
		for n := parent.FirstChild; n != nil; {
			next := n.NextSibling
			switch {
			case n.Type == html.TextNode:
				visible = visible || strings.TrimSpace(n.Data) != ""
				remaining -= placeholders(n.Data)
				if remaining >= 0 && query != "" {
					n.Data = text.Replace(n.Data)
				}
			case n.DataAtom == atom.Object || n.DataAtom == atom.Embed:
				// 兼容旧版 object/embed 模板，避免保存时整个区域被误判为空。
				visible = true
			case n.DataAtom == atom.A || n.DataAtom == atom.Iframe:
				frame := n.DataAtom == atom.Iframe
				key := "href"
				if frame {
					key = "src"
				}
				dest := attr(n, key)
				remaining -= placeholders(dest)
				valid := validURL(dest)
				if valid && remaining >= 0 && query != "" {
					dest = link.Replace(dest)
					valid = validURL(dest)
				}
				if !valid && frame {
					parent.RemoveChild(n)
				} else if !valid {
					n.Attr = nil
				} else {
					visible = visible || frame
					setAttributes(n, key, dest, frame)
				}
			}
			if remaining < 0 {
				return gerror.New("每个扩展 HTML 字段最多允许16个搜索词占位符")
			}
			if n.FirstChild != nil && n.Parent != nil {
				if err := walk(n); err != nil {
					return err
				}
			}
			n = next
		}
		return nil
	}
	if err := walk(root); err != nil {
		return "", err
	}
	if !visible {
		return "", nil
	}
	var out strings.Builder
	for n := root.FirstChild; n != nil; n = n.NextSibling {
		if err := html.Render(&out, n); err != nil {
			return "", gerror.Wrap(err, "扩展 HTML 渲染失败")
		}
	}
	if query == "" && out.Len() > maxBytes {
		return "", gerror.New("过滤后的扩展 HTML 不能超过20000字节")
	}
	if out.Len() > maxRenderedBytes {
		return "", gerror.New("渲染后的扩展 HTML 不能超过64 KiB")
	}
	return strings.TrimSpace(out.String()), nil
}

func placeholders(s string) int {
	return strings.Count(s, "{q}") + strings.Count(s, "{$q}")
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func validURL(raw string) bool {
	if strings.Contains(raw, `\`) || strings.IndexFunc(raw, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) >= 0 || hasAuthorityPlaceholder(raw) {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Opaque != "" {
		return false
	}
	if port := u.Port(); port != "" {
		if _, err = strconv.ParseUint(port, 10, 16); err != nil {
			return false
		}
	}
	// 兼容旧版 HTTP 小工具，保留管理员填写的协议，由浏览器判断是否允许加载。
	return u.Scheme == "https" || u.Scheme == "http"
}

func hasAuthorityPlaceholder(raw string) bool {
	separator := strings.Index(raw, "://")
	if separator < 0 {
		return false
	}
	authority := raw[separator+3:]
	if end := strings.IndexAny(authority, "/?#"); end >= 0 {
		authority = authority[:end]
	}
	return placeholders(authority) > 0
}

func setAttributes(n *html.Node, key, dest string, frame bool) {
	attrs := []html.Attribute{{Key: key, Val: dest}}
	if title := attr(n, "title"); title != "" {
		attrs = append(attrs, html.Attribute{Key: "title", Val: title})
	}
	if frame {
		// iframe 内部为原始文本，禁止保留回退 HTML、srcdoc 或自定义沙箱权限。
		for n.FirstChild != nil {
			n.RemoveChild(n.FirstChild)
		}
		attrs = append(attrs, html.Attribute{Key: "sandbox", Val: "allow-scripts"}, html.Attribute{Key: "loading", Val: "lazy"}, html.Attribute{Key: "referrerpolicy", Val: "no-referrer"})
		for _, field := range []string{"width", "height"} {
			v, err := strconv.ParseUint(attr(n, field), 10, 16)
			if err == nil && v > 0 && v <= 2000 {
				attrs = append(attrs, html.Attribute{Key: field, Val: strconv.FormatUint(v, 10)})
			}
		}
	} else if strings.EqualFold(attr(n, "target"), "_blank") {
		attrs = append(attrs, html.Attribute{Key: "target", Val: "_blank"}, html.Attribute{Key: "rel", Val: "noopener noreferrer"})
	}
	n.Attr = attrs
}
