package feeds

import (
	"bytes"
	"context"
	"errors"
	"golang.org/x/net/html"
	"net/url"
	"path"
	"strings"
	"sync"
	"time"
)

type documentError struct {
	base *url.URL
	data []byte
}

func (*documentError) Error() string { return "unsupported feed document" }

var ErrNoFeed = errors.New("no readable feed")
var ErrEmpty = errors.New("feed contains no articles")

// Some directories select the feed format through a PHP endpoint's query.
func feedScript(name string, u *url.URL) bool {
	if name != "rss.php" && name != "atom.php" && name != "feed.php" {
		return false
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil || len(query["feed"]) != 1 {
		return false
	}
	switch strings.ToLower(query.Get("feed")) {
	case "rss", "rss1", "rss1.0", "rss2", "rss2.0", "atom", "atom1", "atom1.0":
		return true
	}
	return false
}

func candidates(base *url.URL, data []byte) []string {
	var links []string
	seen := map[string]bool{}
	add := func(href string) {
		u, err := base.Parse(strings.TrimSpace(href))
		if err != nil || base.Scheme == "https" && u.Scheme != "https" {
			return
		}
		raw, err := Normalize(u.String())
		if err == nil && raw != base.String() && !seen[raw] {
			links = append(links, raw)
			seen[raw] = true
		}
	}
	z := html.NewTokenizer(bytes.NewReader(data))
	for len(links) < 8 {
		kind := z.Next()
		if kind == html.ErrorToken {
			break
		}
		if kind != html.StartTagToken && kind != html.SelfClosingTagToken {
			continue
		}
		tag := z.Token()
		if tag.Data != "a" && tag.Data != "link" {
			continue
		}
		var rel, mime, href string
		for _, a := range tag.Attr {
			switch a.Key {
			case "rel":
				rel = strings.ToLower(a.Val)
			case "type":
				mime = strings.ToLower(strings.TrimSpace(strings.SplitN(a.Val, ";", 2)[0]))
			case "href":
				href = a.Val
			}
		}
		if tag.Data == "a" {
			u, err := base.Parse(strings.TrimSpace(href))
			if err != nil || !strings.EqualFold(strings.TrimPrefix(u.Hostname(), "www."), strings.TrimPrefix(base.Hostname(), "www.")) {
				continue
			}
			name := strings.ToLower(path.Base(u.Path))
			if feedScript(name, u) || name == "rss" || name == "feed" || name == "feeds" || name == "atom" || strings.HasSuffix(name, ".rss") || strings.HasSuffix(name, ".atom") ||
				(strings.HasSuffix(name, ".xml") && (strings.Contains(name, "rss") || strings.Contains(name, "atom") || strings.Contains(name, "feed") || strings.Contains(name, "news") && strings.Contains(name, "sitemap"))) {
				add(href)
			}
			continue
		}
		if mime != "application/feed+json" && mime != "application/rss+xml" && mime != "application/atom+xml" && mime != "application/rdf+xml" {
			continue
		}
		for _, r := range strings.Fields(rel) {
			if r == "alternate" && href != "" {
				add(href)
			}
		}
	}
	if len(links) == 0 && base.Path == "/" && (base.Hostname() == "www.heise.de" || base.Hostname() == "heise.de") {
		add("https://www.heise.de/rss/heise-atom.xml")
	}
	return links
}

type Choice struct {
	URL   string `json:"url"`
	Title string `json:"title"`
	Count int    `json:"count"`
}
type Choices struct{ Items []Choice }

func (*Choices) Error() string { return "choose a feed" }

func Discover(ctx context.Context, raw string) (string, Result, error) {
	return discoverWith(ctx, raw, Fetch)
}

func discoverWith(ctx context.Context, raw string, fetch func(context.Context, string, string, string) (Result, error)) (string, Result, error) {
	ctx, cancel := context.WithTimeout(ctx, 22*time.Second)
	defer cancel()
	address, err := Normalize(strings.TrimSpace(raw))
	if err != nil {
		return "", Result{}, ErrNoFeed
	}
	address = canonicalFeedURL(address)
	out, err := fetch(ctx, address, "", "")
	var doc *documentError
	if !errors.As(err, &doc) {
		if err == nil && len(out.Articles) == 0 {
			err = ErrEmpty
		}
		return address, out, err
	}
	if len(doc.data) > Limit {
		return "", Result{}, ErrFeedTooLarge
	}
	links := candidates(doc.base, doc.data)
	seen := map[string]bool{address: true, doc.base.String(): true}
	var choices Choices
	var first Result
	// Keep document order regardless of network timing. Only one directory hop.
	for round := 0; round < 2 && ctx.Err() == nil; round++ {
		var batch []string
		for _, link := range links {
			if !seen[link] && len(batch) < 8 {
				batch = append(batch, link)
				seen[link] = true
			}
		}
		results := make([]Result, len(batch))
		directories := make([][]string, len(batch))
		var wg sync.WaitGroup
		for worker := 0; worker < 3; worker++ {
			wg.Add(1)
			go func(start int) {
				defer wg.Done()
				for i := start; i < len(batch) && ctx.Err() == nil; i += 3 {
					child, stop := context.WithTimeout(ctx, 5*time.Second)
					result, e := fetch(child, batch[i], "", "")
					stop()
					var page *documentError
					if e == nil {
						results[i] = result
					} else if round == 0 && errors.As(e, &page) && len(page.data) <= Limit && page.base.Host == doc.base.Host {
						directories[i] = candidates(page.base, page.data)
					}
				}
			}(worker)
		}
		wg.Wait()
		links = nil
		for i, r := range results {
			links = append(links, directories[i]...)
			if len(r.Articles) == 0 {
				continue
			}
			if len(choices.Items) == 0 {
				first = r
			}
			choices.Items = append(choices.Items, Choice{batch[i], r.Title, len(r.Articles)})
		}
		if len(choices.Items) == 0 && doc.base.Path == "/" {
			for _, p := range []string{"/feed", "/rss.xml", "/atom.xml", "/sitemap_news.xml"} {
				u, _ := doc.base.Parse(p)
				links = append(links, u.String())
			}
		}
		if len(links) == 0 {
			break
		}
	}
	switch len(choices.Items) {
	case 0:
		return "", Result{}, ErrNoFeed
	case 1:
		return choices.Items[0].URL, first, nil
	default:
		return "", Result{}, &choices
	}
}
