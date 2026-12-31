package feeds

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/html"
)

// LinkCard contains plain text and a re-encoded JPEG. Never forward cookies,
// authorization headers, remote HTML or the original image to the browser.
type LinkCard struct {
	Host        string `json:"host"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Image       []byte `json:"image,omitempty"`
}

func linkMetadata(r io.Reader, base *url.URL) (LinkCard, string) {
	card := LinkCard{Host: base.Hostname()}
	z := html.NewTokenizer(io.LimitReader(r, 256<<10))
	var title, src string
	for {
		kind := z.Next()
		if kind == html.ErrorToken {
			break
		}
		if kind != html.StartTagToken && kind != html.SelfClosingTagToken {
			continue
		}
		token := z.Token()
		if token.Data == "body" {
			break
		}
		if token.Data == "title" && z.Next() == html.TextToken {
			title = string(z.Text())
			continue
		}
		if token.Data != "meta" {
			continue
		}
		var key, value string
		for _, a := range token.Attr {
			switch a.Key {
			case "name", "property":
				key = strings.ToLower(a.Val)
			case "content":
				value = a.Val
			}
		}
		switch key {
		case "og:title":
			card.Title = value
		case "description", "og:description", "twitter:description":
			if key == "og:description" || card.Description == "" {
				card.Description = value
			}
		case "og:image", "twitter:image":
			if src == "" {
				src = imageAddress(base, value)
			}
		}
	}
	if card.Title == "" {
		card.Title = title
	}
	card.Title = Plain(strings.Join(strings.Fields(card.Title), " "), 300)
	card.Description = Plain(strings.Join(strings.Fields(card.Description), " "), 520)
	return card, src
}

func InspectLink(ctx context.Context, raw string) (LinkCard, error) {
	address, e := Normalize(raw)
	if e != nil {
		return LinkCard{}, e
	}
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	req, e := http.NewRequestWithContext(ctx, "GET", address, nil)
	if e != nil {
		return LinkCard{}, e
	}
	req.Header.Set("Accept", "text/html, application/xhtml+xml")
	req.Header.Set("User-Agent", UserAgent+" (link preview)")
	res, e := client.Do(req)
	if e != nil {
		return LinkCard{}, e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || !strings.Contains(strings.ToLower(res.Header.Get("Content-Type")), "html") {
		return LinkCard{}, denied
	}
	card, src := linkMetadata(res.Body, res.Request.URL)
	if src != "" {
		if data, _, e := FetchImage(ctx, src); e == nil {
			card.Image = resizePreview(data)
		}
	}
	return card, nil
}
