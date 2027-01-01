package feeds

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

func siteDocument(raw, body string) (Result, error) {
	u, _ := url.Parse(raw)
	return Result{}, &documentError{u, []byte(body)}
}

func TestWebsiteDiscovery(t *testing.T) {
	const home = "https://example.org/"
	const article = home + "stories/today?ref=mail"
	const dir = "https://feeds.example.org/"
	for _, tc := range []struct {
		name, input, want string
		pages             map[string]string
	}{
		{"article via homepage", article, home + "updates/main", map[string]string{
			article: "<html>No metadata</html>",
			home:    `<base href="/updates/"><link type="application/rss+xml; charset=utf-8" rel="ALTERNATE" href="main">`,
		}},
		{"separate directory", "example.org", dir + "news.atom", map[string]string{
			home: `<a href="//feeds.example.org/">RSS</a>`,
			dir:  `<a href="/news.atom">Feed</a><a href="/">Loop</a>`,
		}},
		{"WordPress", "example.org", home + "?feed=rss2", map[string]string{
			home: `<a href="/?feed=rss2">Subscribe</a>`,
		}},
		{"JSON feed", "example.org", home + "news", map[string]string{
			home: `<a type="application/feed+json" href="/news">Subscribe</a>`,
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, r, err := discoverWith(t.Context(), tc.input, func(_ context.Context, address, _, _ string) (Result, error) {
				if html, ok := tc.pages[address]; ok {
					return siteDocument(address, html)
				}
				if address != tc.want {
					t.Errorf("unexpected request %q", address)
					return Result{}, ErrNoFeed
				}
				return Result{Articles: []Article{{Title: "News"}}}, nil
			})
			if err != nil || got != tc.want || len(r.Articles) != 1 {
				t.Fatal(got, err)
			}
		})
	}
}

func TestWebsiteLimits(t *testing.T) {
	const home = "https://example.org/"
	base, _ := url.Parse(home)
	page := `<base href="https://other.example/"><a href="//feeds.example.org.evil.test/feed">
 <a href="http://rss.example.org/feed"><a href="//other.example.org/rss"><a href="https://rss.example.org:8080/">
 <a href="/?feed=rss2&amp;feed=other"><a href="/feed.json">`
	if got := candidates(base, []byte(page)); !slices.Equal(got, []string{home + "feed.json"}) {
		t.Fatal(got)
	}
	page = ""
	for i := range 10 {
		page += fmt.Sprintf(`<a href="/%d/rss">`, i)
	}
	page += `<link rel="alternate" href="/top" type="application/atom+xml">`
	if got := candidates(base, []byte(page)); len(got) != 8 || got[0] != home+"top" {
		t.Fatal(got)
	}
	var count atomic.Int32
	_, _, err := discoverWith(t.Context(), home, func(_ context.Context, address, _, _ string) (Result, error) {
		count.Add(1)
		if address == home {
			return siteDocument(address, page)
		}
		return siteDocument(address, `<a href="./next/feed">`)
	})
	if !errors.Is(err, ErrNoFeed) || count.Load() != 17 {
		t.Fatal(count.Load(), err)
	}
}

func TestWebsiteFallback(t *testing.T) {
	const home = "https://example.org/"
	address, _, err := discoverWith(t.Context(), home, func(_ context.Context, address, _, _ string) (Result, error) {
		if !strings.HasPrefix(address, home) {
			t.Errorf("unexpected external probe %q", address)
		}
		switch address {
		case home:
			return siteDocument("https://consent.example.com/", `<link rel="alternate" type="application/rss+xml" href="/wrong">`)
		case home + "feed.xml", home + "index.xml":
			return Result{resolved: home + "actual", Articles: []Article{{Title: "News"}}}, nil
		}
		return Result{}, ErrNoFeed
	})
	if err != nil || address != home+"feed.xml" {
		t.Fatal(address, err)
	}
}

func TestLargeHomepagePrefix(t *testing.T) {
	old := client
	defer func() { client = old }()
	const home = "https://example.org/"
	client = &http.Client{Transport: feedResponse{home, "text/html", `<!doctype html><link rel="alternate" type="application/rss+xml" href="/feed">` + strings.Repeat("x", Limit)}}
	_, err := Fetch(t.Context(), home, "", "")
	var doc *documentError
	if !errors.As(err, &doc) || len(doc.data) != Limit || !slices.Equal(candidates(doc.base, doc.data), []string{home + "feed"}) {
		t.Fatal(err)
	}
}
