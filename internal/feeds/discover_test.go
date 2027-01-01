package feeds

import (
	"context"
	"errors"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

func TestCandidates(t *testing.T) {
	base, _ := url.Parse("https://example.org/news/")
	links := candidates(base, []byte(`<head><link href="http://example.org/plain" rel="alternate" type="application/rss+xml"><link href="../rss" type="application/rss+xml" rel="alternate"><link rel="alternate" type="application/atom+xml" href="/rss"><link rel="alternate" href="/atom" type="application/atom+xml"></head>`))
	if len(links) != 2 || links[0] != "https://example.org/rss" || links[1] != "https://example.org/atom" {
		t.Fatal(links)
	}
	if _, _, err := Discover(context.Background(), "https://127.0.0.1/rss"); err == nil {
		t.Fatal("accepted local feed")
	}
}
func TestLiveDiscovery(t *testing.T) {
	if os.Getenv("RSSPARROW_LIVE_TEST") != "yes" {
		t.Skip("opt-in public network test")
	}
	for _, raw := range []string{
		"tagesschau.de", "spiegel.de", "golem.de", "https://golem.de", "http://heise.de",
		"https://rss.golem.de/", "https://www.technologyreview.com/feed/",
		"https://t3n.de/", "https://t3n.de/rss.xml", "https://t3n.de/sitemap_news.xml", "https://heise.de/", "https://go.dev/blog/feed.atom",
	} {
		address, out, err := Discover(context.Background(), raw)
		var choices *Choices
		if errors.As(err, &choices) && len(choices.Items) > 1 {
			t.Log(choices.Items)
			continue
		}
		if err != nil || len(out.Articles) == 0 {
			t.Errorf("%s: %v", raw, err)
			continue
		}
		t.Log(address, out.Title, len(out.Articles), len(out.Articles[len(out.Articles)-1].Content))
	}
}

func TestNewsSitemap(t *testing.T) {
	const base = "https://example.org/sitemap_news.xml"
	const start = `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:n="http://www.google.com/schemas/sitemap-news/0.9">`
	const row = `<url><loc>https://example.org/story</loc><n:news><n:publication><n:name>Magazine</n:name></n:publication><n:title>Today</n:title><n:publication_date>2026-12-27T16:00:00+01:00</n:publication_date></n:news></url>`
	title, items, err := Parse([]byte(start+row+row+"</urlset>"), base)
	if err != nil || title != "Magazine" || len(items) != 1 || items[0].Title != "Today" || items[0].URL != "https://example.org/story" || items[0].Content != "" || items[0].Published != time.Date(2026, 12, 27, 15, 0, 0, 0, time.UTC).Unix() {
		t.Fatal(title, items, err)
	}
	for _, bad := range []string{"<url><loc>https://example.org/</loc></url>", strings.Replace(row, "2026-12-27", "invalid", 1), strings.Replace(row, "https://", "file://", 1)} {
		if _, _, err := Parse([]byte(start+bad+"</urlset>"), base); err == nil {
			t.Fatal(bad)
		}
	}
}

func TestDirectory(t *testing.T) {
	const base = "https://example.org/"
	fetch := func(_ context.Context, raw, _, _ string) (Result, error) {
		u, _ := url.Parse(raw)
		switch raw {
		case base:
			return Result{}, &documentError{u, []byte(`<body><footer><a href="/rss.xml">News</a><a href="/feeds/">Feeds</a><a href="//other.org/feed">Other</a><a href="/rss.xml#repeat">RSS</a></footer>`)}
		case base + "feeds/":
			return Result{}, &documentError{u, []byte(`<a href="/sitemap_news.xml">More</a><a href="/feeds/">loop</a>`)}
		case base + "rss.xml", base + "sitemap_news.xml":
			return Result{Title: raw, Articles: []Article{{Title: "News"}}}, nil
		default:
			t.Errorf("unexpected request %s", raw)
			return Result{}, ErrNoFeed
		}
	}
	_, _, err := discoverWith(context.Background(), base, fetch)
	var choices *Choices
	if !errors.As(err, &choices) || len(choices.Items) != 2 || choices.Items[0].URL != base+"rss.xml" || choices.Items[1].Count != 1 {
		t.Fatal(err)
	}
}
