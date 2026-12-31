package feeds

import (
	"context"
	dom "golang.org/x/net/html"
	"html"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type ImageRoute func(string) string

func attr(n *dom.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return strings.TrimSpace(a.Val)
		}
	}
	return ""
}
func imageAddress(base *url.URL, raw string) string {
	if raw == "" || strings.HasPrefix(raw, "#") {
		return ""
	}
	u, e := base.Parse(raw)
	if e != nil || u.Hostname() == "" || strings.HasSuffix(strings.ToLower(u.Path), ".svg") {
		return ""
	}
	address, _ := Normalize(u.String())
	return address
}
func imageSource(n *dom.Node, base *url.URL) string {
	for _, k := range []string{"width", "height"} {
		if v, e := strconv.Atoi(strings.TrimSuffix(attr(n, k), "px")); e == nil && v < 40 {
			return ""
		}
	}
	for p, i := n, 0; p != nil && i < 4; p, i = p.Parent, i+1 {
		cls := strings.ToLower(attr(p, "class"))
		if strings.Contains(cls, "avatar") || strings.Contains(cls, "storyauthor") || strings.Contains(cls, "tracking-pixel") {
			return ""
		}
	}
	for _, k := range []string{"data-src", "data-original", "data-lazy-src"} {
		if a := imageAddress(base, attr(n, k)); a != "" {
			return a
		}
	}
	for _, k := range []string{"data-srcset", "srcset"} {
		set := attr(n, k)
		if set == "" || strings.Contains(set, "data:") {
			continue
		}
		best, width := "", 0
		for _, v := range strings.Split(set, ",") {
			f := strings.Fields(v)
			if len(f) != 2 || !strings.HasSuffix(f[1], "w") {
				continue
			}
			w, _ := strconv.Atoi(strings.TrimSuffix(f[1], "w"))
			if w > 0 && (width == 0 || width < 1280 && w > width || width >= 1280 && w >= 1280 && w < width) {
				if a := imageAddress(base, f[0]); a != "" {
					best, width = a, w
				}
			}
		}
		if best != "" {
			return best
		}
	}
	return imageAddress(base, attr(n, "src"))
}
func leadImage(doc *dom.Node, base *url.URL) (string, string) {
	var address, alt string
	for n := range doc.Descendants() {
		if n.Type != dom.ElementNode {
			continue
		}
		if n.Data == "meta" {
			switch attr(n, "property") {
			case "og:image":
				if address == "" {
					address = imageAddress(base, attr(n, "content"))
				}
			case "og:image:alt":
				alt = attr(n, "content")
			}
		}
		if n.Data == "img" && n.Parent != nil && n.Parent.Parent != nil && strings.Contains(attr(n.Parent.Parent, "class"), "StoryMainImage") {
			if src := imageSource(n, base); src != "" {
				return src, attr(n, "alt")
			}
		}
	}
	return address, alt
}
func inlineImage(src, alt string) string {
	return `<img loading="lazy" decoding="async" referrerpolicy="no-referrer" alt="` + html.EscapeString(alt) + `" src="` + html.EscapeString(src) + `">`
}

// FetchImage accepts only raster signatures. Reuse the feed transport for every redirect.
func FetchImage(ctx context.Context, address string) ([]byte, string, error) {
	address, e := Normalize(address)
	if e != nil {
		return nil, "", unavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	req, e := http.NewRequestWithContext(ctx, "GET", address, nil)
	if e != nil {
		return nil, "", unavailable
	}
	req.Header.Set("Accept", "image/webp,image/jpeg,image/png,image/gif")
	req.Header.Set("User-Agent", UserAgent)
	res, e := client.Do(req)
	if e != nil {
		return nil, "", unavailable
	}
	defer res.Body.Close()
	const limit = 8 << 20
	if res.StatusCode != 200 || res.ContentLength > limit {
		return nil, "", unavailable
	}
	data, e := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if e != nil || len(data) > limit {
		return nil, "", unavailable
	}
	typ := http.DetectContentType(data)
	switch typ {
	case "image/png", "image/jpeg", "image/webp", "image/gif":
		return data, typ, nil
	}
	return nil, "", unavailable
}
