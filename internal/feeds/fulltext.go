package feeds

import (
	"bytes"
	readability "codeberg.org/readeck/go-readability/v2"
	"context"
	"errors"
	dom "golang.org/x/net/html"
	"golang.org/x/net/html/charset"
	"html"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

var unavailable = errors.New("article unavailable")

// FullText reuses the public-address dialer and redirect checks, without a cookie jar.
func FullText(ctx context.Context, raw string, routes ...ImageRoute) (string, error) {
	return FullTextWithConsent(ctx, raw, Consent{}, routes...)
}
func FullTextWithConsent(ctx context.Context, raw string, c Consent, routes ...ImageRoute) (string, error) {
	return ProbeText(ctx, raw, c, nil, routes...)
}
func ProbeText(ctx context.Context, raw string, c Consent, hints *[]string, routes ...ImageRoute) (string, error) {
	return ReadArticle(ctx, raw, c, hints, nil, routes...)
}

func ReadArticle(ctx context.Context, raw string, c Consent, hints *[]string, cleanup *Cleanup, routes ...ImageRoute) (string, error) {
	address, err := Normalize(raw)
	if err != nil {
		return "", unavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 14*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return "", unavailable
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", "text/html, application/xhtml+xml")
	local := *client
	if cleanup != nil && cleanup.publisher != "" {
		local.CheckRedirect = func(r *http.Request, via []*http.Request) error {
			if !PublisherURL(cleanup.publisher, r.URL.String()) {
				return denied
			}
			return client.CheckRedirect(r, via)
		}
	}
	if c.Valid() && req.URL.Scheme == "https" && req.URL.Host == c.Host {
		c.apply(req)
		local.CheckRedirect = func(next *http.Request, via []*http.Request) error {
			next.Header.Del("Cookie")
			if err := client.CheckRedirect(next, via); err != nil {
				return err
			}
			for _, prior := range via {
				if prior.URL.Host != c.Host {
					return nil
				}
			}
			c.apply(next)
			return nil
		}
	}
	resp, err := local.Do(req)
	if err != nil {
		return "", unavailable
	}
	defer resp.Body.Close()
	if resp.Request.URL.Path != req.URL.Path && consentPage(resp.Request.URL) {
		if hints != nil && req.URL.Scheme == "https" && resp.Request.URL.Host == req.URL.Host {
			if page, e := io.ReadAll(io.LimitReader(resp.Body, 256<<10)); e == nil {
				*hints = preferenceHints(page)
			}
		}
		return "", ErrConsent
	}
	if resp.StatusCode == 402 {
		return "", ErrPaywall
	}
	typ := resp.Header.Get("Content-Type")
	media, _, _ := mime.ParseMediaType(typ)
	if resp.StatusCode != 200 || (media != "text/html" && media != "application/xhtml+xml") || resp.ContentLength > Limit {
		return "", unavailable
	}
	rawBytes, err := io.ReadAll(io.LimitReader(resp.Body, Limit+1))
	if err != nil || len(rawBytes) > Limit {
		return "", unavailable
	}
	reader, err := charset.NewReader(bytes.NewReader(rawBytes), typ)
	if err != nil {
		return "", unavailable
	}
	body, err := extractWithCleanup(reader, resp.Request.URL, cleanup, routes...)
	if err == unavailable && cleanup != nil && cleanup.Removed > 0 && !ValidPolicy(cleanup.Mode) {
		// Retry the same bytes through the standard sanitizer without a second request.
		cleanup.Removed = 0
		cleanup.Fallback = true
		reader, err = charset.NewReader(bytes.NewReader(rawBytes), typ)
		if err != nil {
			return "", unavailable
		}
		return extract(reader, resp.Request.URL, routes...)
	}
	return body, err
}
func extract(r io.Reader, base *url.URL, routes ...ImageRoute) (string, error) {
	return extractWithCleanup(r, base, nil, routes...)
}
func extractWithCleanup(r io.Reader, base *url.URL, cleanup *Cleanup, routes ...ImageRoute) (string, error) {
	doc, err := dom.Parse(r)
	if err != nil {
		return "", unavailable
	}
	count := 0
	for n := range doc.Descendants() {
		if n.Type == dom.ElementNode {
			count++
			if count > 30000 {
				return "", unavailable
			}
		}
	}
	if state, _ := classify(doc); state == "premium" {
		return "", ErrPaywall
	}
	cleanup.filter(doc, base.String())
	lead, alt := leadImage(doc, base)
	article, err := readability.FromDocument(doc, base)
	if err != nil || article.Node == nil {
		return "", unavailable
	}
	var sample strings.Builder
	for n := range article.Node.Descendants() {
		if n.Type == dom.TextNode {
			sample.WriteString(n.Data)
			sample.WriteByte(' ')
			if sample.Len() > 15000 {
				break
			}
		}
	}
	if consentCopy(sample.String()) {
		return "", ErrConsent
	}
	if len(routes) == 0 {
		return renderText(article.Node, base)
	}
	seen := map[string]bool{}
	route := func(src string) string {
		if src == "" || seen[src] || len(seen) >= 96 {
			return ""
		}
		seen[src] = true
		return routes[0](src)
	}
	body, e := renderText(article.Node, base, route)
	if e != nil {
		return "", e
	}
	if lead != "" {
		key := coverKey(lead)
		for address := range seen {
			if coverKey(address) == key {
				return body, nil
			}
		}
		if src := route(lead); src != "" {
			body = "<figure>" + inlineImage(src, alt) + "</figure>" + body
		}
	}
	return body, nil
}

// Rebuild markup from known elements only. Never return publisher HTML directly.
func renderText(root *dom.Node, base *url.URL, routes ...ImageRoute) (string, error) {
	var b strings.Builder
	size := 0
	var visit func(*dom.Node)
	visit = func(n *dom.Node) {
		if b.Len() > 384000 {
			return
		}
		if n.Type == dom.TextNode {
			size += utf8.RuneCountInString(strings.TrimSpace(n.Data))
			b.WriteString(html.EscapeString(n.Data))
			return
		}
		if n.Type != dom.ElementNode && n.Type != dom.DocumentNode || n.Namespace != "" {
			return
		}
		tag := n.Data
		attrs := ""
		for _, a := range n.Attr {
			if a.Key == "hidden" || a.Key == "aria-hidden" && a.Val == "true" {
				return
			}
		}
		switch tag {
		case "script", "style", "form", "iframe", "template", "noscript", "nav", "footer", "aside", "button", "object", "video", "audio", "canvas", "dialog", "input", "select", "textarea":
			return
		case "img":
			if len(routes) > 0 {
				if address := imageSource(n, base); address != "" {
					if src := routes[0](address); src != "" {
						b.WriteString(inlineImage(src, attr(n, "alt")))
					}
				}
			}
			return
		case "br":
			b.WriteString("<br>")
			return
		case "h1":
			tag = "h2"
		case "p", "h2", "h3", "h4", "h5", "h6", "blockquote", "strong", "b", "i", "em", "code", "pre", "ul", "ol", "li", "sub", "sup", "s", "small", "figure", "figcaption", "table", "thead", "tbody", "th", "tr", "td", "div":
		case "a":
			tag = ""
			for _, a := range n.Attr {
				if a.Key != "href" || a.Val == "" {
					continue
				}
				u, e := base.Parse(a.Val)
				if e != nil {
					continue
				}
				link, e := Normalize(u.String())
				if e == nil {
					tag = "a"
					attrs = ` target="_blank" rel="noopener noreferrer" href="` + html.EscapeString(link) + `"`
				}
				break
			}
		default:
			tag = ""
		}
		if tag != "" {
			b.WriteString("<" + tag + attrs + ">")
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			visit(c)
		}
		if tag != "" {
			b.WriteString("</" + tag + ">")
		}
	}
	visit(root)
	if size < 180 || b.Len() > 384000 {
		return "", unavailable
	}
	return b.String(), nil
}
