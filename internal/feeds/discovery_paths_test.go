package feeds

import (
	"context"
	"errors"
	"net/url"
	"slices"
	"sync/atomic"
	"testing"
)

func TestRSSDirectoryLinks(t *testing.T) {
	base, _ := url.Parse("https://example.org/")
	page := `<a href="/rss/news/">News</a>
 <a href="/de/rss/updates.xml">Updates</a>
 <a href="/tech/news/news-atom.xml">Tech</a>
 <a href="//feeds.example.org/magazine/index">Magazine</a>
 <a href="//feeds.example.org.evil.test/magazine/index">Other</a>
 <a href="/other/index">Index</a>
 <a href="/rss/more.html">Article</a>
 <a href="/rss/artikel.feed.xml">Articles</a>
 <a href="/feeds/topic">Topic</a>`
	want := []string{"https://example.org/rss/news/", "https://example.org/de/rss/updates.xml", "https://example.org/tech/news/news-atom.xml", "https://feeds.example.org/magazine/index", "https://example.org/rss/artikel.feed.xml", "https://example.org/feeds/topic"}
	if got := candidates(base, []byte(page)); !slices.Equal(got, want) {
		t.Fatal(got)
	}
}

func TestCommonPathsWithinBudget(t *testing.T) {
	const home = "https://example.org/"
	for _, suffix := range []string{"feed/", "feed", "rss.xml", "atom.xml", "feed.xml", "rss", "index.xml", "feed.json", "?feed=rss2", "feed/atom/", "blog/index.xml", "rss/index.xml", "rss/news/", "topnews.rss", "rss/artikel.feed.xml", "sitemap_news.xml"} {
		t.Run(suffix, func(t *testing.T) {
			var calls atomic.Int32
			got, _, err := discoverWith(t.Context(), home, func(_ context.Context, address, _, _ string) (Result, error) {
				calls.Add(1)
				switch address {
				case home:
					return siteDocument(home, "<html>No metadata</html>")
				case home + suffix:
					return Result{Articles: []Article{{Title: "News"}}}, nil
				}
				return Result{}, ErrNoFeed
			})
			if err != nil || got != home+suffix || calls.Load() > 17 || suffix == "feed/" && calls.Load() != 9 {
				t.Fatal(got, err, calls.Load())
			}
		})
	}
}

func TestRepositoryReleaseDiscovery(t *testing.T) {
	const repo = "github.com/team-name/project.go"
	const want = "https://" + repo + "/releases.atom"
	for _, input := range []string{repo, "http://" + repo + "/", "https://" + repo + ".git", repo + "/releases/", want} {
		t.Run(input, func(t *testing.T) { checkSiteFeed(t, input, want) })
	}
	for _, raw := range []string{repo + "/issues", repo + "?ref=test", repo + "/releases.atom", "github.com/user", "github.com/team/..", "github.com.evil.test/user/repo", "other.org/user/repo", "github.com/team/project%2Fname"} {
		if hint := releaseFeed("https://" + raw); hint != "" {
			t.Fatal(raw, hint)
		}
	}
	_, _, err := discoverWith(t.Context(), repo, func(_ context.Context, address, _, _ string) (Result, error) {
		if address != want {
			t.Errorf("unexpected fallback %s", address)
		}
		return siteDocument(address, `<a href="/feed">Unrelated</a>`)
	})
	if !errors.Is(err, ErrNoFeed) {
		t.Fatal(err)
	}
}
