package feeds

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	dom "golang.org/x/net/html"
	"golang.org/x/net/publicsuffix"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var ErrPaywall = errors.New("subscription required")

func publisher(raw string) string {
	n, e := Normalize(raw)
	if e != nil {
		return ""
	}
	u, _ := url.Parse(n)
	d, _ := publicsuffix.EffectiveTLDPlusOne(u.Hostname())
	return d
}
func PublisherURL(feed, raw string) bool {
	d := publisher(feed)
	return d != "" && strings.HasPrefix(raw, "https://") && publisher(raw) == d
}

// Never forward credentials through a redirect. Do not retain response cookies.
func publisherGet(ctx context.Context, feed, raw string, private bool) ([]byte, int, error) {
	if !PublisherURL(feed, raw) {
		return nil, 0, unavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, e := http.NewRequestWithContext(ctx, "GET", raw, nil)
	if e != nil {
		return nil, 0, unavailable
	}
	req.Header.Set("User-Agent", UserAgent)
	c := *client
	c.CheckRedirect = func(r *http.Request, via []*http.Request) error {
		if private || !PublisherURL(feed, r.URL.String()) || consentPage(r.URL) {
			return denied
		}
		return client.CheckRedirect(r, via)
	}
	res, e := c.Do(req)
	if e != nil {
		return nil, 0, unavailable
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, res.StatusCode, unavailable
	}
	if !private && !strings.Contains(strings.ToLower(res.Header.Get("Content-Type")), "html") {
		return nil, 0, unavailable
	}
	b, e := io.ReadAll(io.LimitReader(res.Body, Limit+1))
	if e != nil || len(b) > Limit {
		return nil, 0, unavailable
	}
	return b, 200, nil
}
func CheckAccess(ctx context.Context, feed, raw string) (string, string) {
	b, status, e := publisherGet(ctx, feed, raw, false)
	if status == 402 {
		return "premium", "http402"
	}
	if status == 401 {
		return "registration", "http401"
	}
	if e != nil {
		return "unknown", "unavailable"
	}
	doc, e := dom.Parse(bytes.NewReader(b))
	if e != nil {
		return "unknown", "parse"
	}
	return classify(doc)
}
func classify(doc *dom.Node) (string, string) {
	paid, hint, login, free := false, false, false, false
	for n := range doc.Descendants() {
		if n.Type != dom.ElementNode {
			continue
		}
		switch n.Data {
		case "script", "meta", "div", "section", "aside", "article", "main", "form", "dialog":
		default:
			continue
		}
		var prop, value string
		for _, a := range n.Attr {
			v := strings.ToLower(strings.TrimSpace(a.Val))
			switch a.Key {
			case "property", "name":
				prop = v
			case "content":
				value = v
			case "type":
				if n.Data == "script" && v == "application/ld+json" && n.FirstChild != nil {
					var data any
					if json.Unmarshal([]byte(n.FirstChild.Data), &data) == nil {
						accessHints(data, &hint, &free)
					}
				}
			case "class", "id", "data-area", "data-testid", "data-component":
				if n.Data == "script" || n.Data == "meta" {
					continue
				}
				for _, token := range strings.Fields(v) {
					switch token {
					case "paywall", "article-paywall", "subscription-wall", "paywall-overlay", "paywall-gate":
						paid = true
					case "registration-wall", "registrationwall", "login-wall":
						login = true
					case "consent-wall", "cookie-wall":
						return "consent", "consent"
					}
				}
			}
		}
		if n.Data == "meta" && prop == "article:content_tier" && value == "locked" {
			paid = true
		}
	}
	if login {
		return "registration", "login"
	}
	if paid && !free {
		return "premium", "wall"
	}
	if hint || paid {
		return "uncertain", "metadata"
	}
	if free {
		return "open", "metadata"
	}
	return "unknown", "none"
}
func accessHints(data any, hint, free *bool) {
	switch v := data.(type) {
	case []any:
		for _, x := range v {
			accessHints(x, hint, free)
		}
	case map[string]any:
		if x, ok := v["@graph"]; ok {
			accessHints(x, hint, free)
		}
		switch v["isAccessibleForFree"] {
		case false, "false", "False":
			*hint = true
		case true, "true", "True":
			*free = true
		}
	}
}
func SubscriberText(ctx context.Context, feed, private, address string) (string, error) {
	if !PublisherURL(feed, address) {
		return "", unavailable
	}
	b, _, e := publisherGet(ctx, feed, private, true)
	if e != nil {
		return "", unavailable
	}
	return matchSubscriber(b, feed, address)
}
func matchSubscriber(b []byte, base, address string) (string, error) {
	target, e := Normalize(address)
	if e != nil {
		return "", unavailable
	}
	_, items, e := Parse(b, base)
	if e != nil {
		return "", unavailable
	}
	for _, a := range items {
		if link, e := Normalize(a.URL); e == nil && link == target && strings.TrimSpace(a.Content) != "" {
			return a.Content, nil
		}
	}
	return "", unavailable
}
