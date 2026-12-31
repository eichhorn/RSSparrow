package feeds

import (
	"bytes"
	"context"
	"encoding/binary"
	"golang.org/x/net/html"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Only request public site roots, never a subscription's path or query.
func siteRoot(raw string) string {
	if raw == "" {
		return ""
	}
	s, e := Normalize(raw)
	if e != nil {
		return ""
	}
	u, e := url.Parse(s)
	if e != nil {
		return ""
	}
	return u.Scheme + "://" + u.Host + "/"
}
func iconLinks(r io.Reader, base *url.URL) []string {
	var links []string
	z := html.NewTokenizer(io.LimitReader(r, 192<<10))
	for len(links) < 5 {
		k := z.Next()
		if k == html.ErrorToken {
			break
		}
		if k != html.StartTagToken && k != html.SelfClosingTagToken {
			continue
		}
		t := z.Token()
		if t.Data == "body" {
			break
		}
		if t.Data != "link" {
			continue
		}
		n := &html.Node{Attr: t.Attr}
		rel := " " + strings.Join(strings.Fields(strings.ToLower(attr(n, "rel"))), " ") + " "
		if !strings.Contains(rel, " icon ") && !strings.Contains(rel, " apple-touch-icon ") && !strings.Contains(rel, " apple-touch-icon-precomposed ") {
			continue
		}
		if src := imageAddress(base, attr(n, "href")); src != "" {
			links = append(links, src)
		}
	}
	return links
}
func iconType(b []byte) string {
	if len(b) >= 22 && bytes.Equal(b[:4], []byte{0, 0, 1, 0}) && binary.LittleEndian.Uint16(b[4:]) > 0 {
		end := uint64(binary.LittleEndian.Uint32(b[14:])) + uint64(binary.LittleEndian.Uint32(b[18:]))
		if end <= uint64(len(b)) && end > 22 {
			return "image/x-icon"
		}
	}
	typ := http.DetectContentType(b)
	switch typ {
	case "image/png", "image/webp", "image/gif", "image/jpeg":
		return typ
	}
	return ""
}
func iconRequest(ctx context.Context, address string) (*http.Response, error) {
	req, e := http.NewRequestWithContext(ctx, "GET", address, nil)
	if e != nil {
		return nil, e
	}
	req.Header.Set("User-Agent", UserAgent)
	return client.Do(req)
}
func Favicon(ctx context.Context, feed, story string) ([]byte, string) {
	seen := map[string]bool{}
	for _, root := range []string{siteRoot(feed), siteRoot(story)} {
		if root == "" || seen[root] || ctx.Err() != nil {
			continue
		}
		seen[root] = true
		var links []string
		if res, e := iconRequest(ctx, root); e == nil {
			if res.StatusCode == 200 {
				links = iconLinks(res.Body, res.Request.URL)
			}
			if final := siteRoot(res.Request.URL.String()); final != "" {
				links = append(links, final+"favicon.ico")
			}
			res.Body.Close()
		}
		for _, src := range append(links, root+"favicon.ico", root+"apple-touch-icon.png") {
			if seen[src] || ctx.Err() != nil {
				continue
			}
			seen[src] = true
			res, e := iconRequest(ctx, src)
			if e != nil {
				continue
			}
			const limit = 512 << 10
			if res.StatusCode != 200 || res.ContentLength > limit {
				res.Body.Close()
				continue
			}
			b, e := io.ReadAll(io.LimitReader(res.Body, limit+1))
			res.Body.Close()
			if e == nil && len(b) <= limit {
				if typ := iconType(b); typ != "" {
					return b, typ
				}
			}
		}
	}
	return nil, ""
}
