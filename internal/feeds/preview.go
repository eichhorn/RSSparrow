package feeds

import (
	"bytes"
	"context"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
	dom "golang.org/x/net/html"
	"image"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func feedPreview(e Entry, root *url.URL, link, markup string) string {
	for _, c := range e.Contents {
		if c.Medium == "image" || strings.HasPrefix(c.Type, "image/") {
			if src := imageAddress(root, c.URL); src != "" {
				return src
			}
		}
	}
	for _, l := range e.Links {
		if l.Rel == "enclosure" && strings.HasPrefix(l.Type, "image/") {
			if src := imageAddress(root, l.Href); src != "" {
				return src
			}
		}
	}
	if strings.HasPrefix(e.Enclosure.Type, "image/") {
		if src := imageAddress(root, e.Enclosure.URL); src != "" {
			return src
		}
	}
	if src := imageAddress(root, e.Thumbnail.URL); src != "" {
		return src
	}
	if link != "" {
		if u, err := url.Parse(link); err == nil {
			root = u
		}
	}
	return previewURL(strings.NewReader(markup), root, false)
}

// Tokenize bounded input without running Readability or any page scripts.
func previewURL(r io.Reader, base *url.URL, page bool) string {
	z := dom.NewTokenizer(io.LimitReader(r, 256<<10))
	var twitter, inline string
	inside := !page
	for {
		k := z.Next()
		if k == dom.ErrorToken {
			break
		}
		if k != dom.StartTagToken && k != dom.SelfClosingTagToken {
			continue
		}
		t := z.Token()
		n := &dom.Node{Attr: t.Attr, Data: t.Data}
		switch t.Data {
		case "meta":
			if page {
				src := imageAddress(base, attr(n, "content"))
				switch strings.ToLower(first(attr(n, "property"), attr(n, "name"))) {
				case "og:image", "og:image:url", "og:image:secure_url":
					if src != "" {
						return src
					}
				case "twitter:image", "twitter:image:src":
					twitter = src
				}
			}
		case "body":
			if twitter != "" {
				return twitter
			}
		case "article":
			inside = true
		case "img":
			if inside && inline == "" {
				inline = imageSource(n, base)
				if inline != "" {
					return inline
				}
			}
		}
	}
	return first(twitter, inline)
}
func previewMeta(ctx context.Context, raw string) string {
	address, e := Normalize(raw)
	if e != nil {
		return ""
	}
	req, e := http.NewRequestWithContext(ctx, "GET", address, nil)
	if e != nil {
		return ""
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", "text/html, application/xhtml+xml")
	res, e := client.Do(req)
	if e != nil {
		return ""
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || !strings.Contains(strings.ToLower(res.Header.Get("Content-Type")), "html") {
		return ""
	}
	return previewURL(res.Body, res.Request.URL, true)
}
func Thumbnail(ctx context.Context, raw, candidate string, modes ...string) []byte {
	ctx, cancel := context.WithTimeout(ctx, 11*time.Second)
	defer cancel()
	for i := 0; i < 2; i++ {
		src := candidate
		if i == 1 {
			src = previewMeta(ctx, raw)
			if src == candidate {
				break
			}
		}
		if src == "" {
			continue
		}
		if len(modes) > 0 && BlockedImage(modes[0], src) {
			continue
		}
		data, _, e := FetchImage(ctx, src)
		if e == nil {
			if b := resizePreview(data); len(b) > 0 {
				return b
			}
		}
	}
	return nil
}
func resizePreview(data []byte) []byte {
	conf, _, err := image.DecodeConfig(bytes.NewReader(data))
	w, h := conf.Width, conf.Height
	if err != nil || w < 96 || h < 80 || w > 8192 || h > 8192 || w*h > 16000000 || w > 4*h || h > 4*w {
		return nil
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	size := min(w, h)
	x := (w - size) / 2
	y := (h - size) / 3
	dst := image.NewRGBA(image.Rect(0, 0, 160, 160))
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, image.Rect(x, y, x+size, y+size), draw.Src, nil)
	var buf bytes.Buffer
	if jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 82}) != nil {
		return nil
	}
	return buf.Bytes()
}
