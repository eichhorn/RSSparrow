package feeds

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
)

// Only the expected feed is reachable. A homepage consent screen must not
// prevent subscribing, and polling must use the URL returned by discovery.
func checkSiteFeed(t *testing.T, input, want string) {
	t.Helper()
	old := client
	t.Cleanup(func() { client = old })
	client = &http.Client{Transport: feedResponse{
		want, "application/rss+xml",
		`<rss><channel><title>News</title><item><title>Today</title></item></channel></rss>`,
	}}
	address, first, err := Discover(t.Context(), input)
	if err != nil || address != want || len(first.Articles) != 1 {
		t.Fatalf("Discover(%q) = %q, %d articles, %v; want %q and one article", input, address, len(first.Articles), err, want)
	}
	next, err := Fetch(t.Context(), address, first.ETag, "")
	if err != nil || len(next.Articles) != 1 || next.Articles[0].UID != first.Articles[0].UID {
		t.Fatalf("refresh of %q returned %d articles, %v", address, len(next.Articles), err)
	}
}

func TestPublisherHomepages(t *testing.T) {
	for _, site := range []struct{ domain, feed string }{
		{"golem.de", "https://rss.golem.de/rss.php?feed=RSS2.0"},
		{"tagesschau.de", "https://www.tagesschau.de/xml/rss2/"},
		{"spiegel.de", "https://www.spiegel.de/schlagzeilen/index.rss"},
		{"heise.de", "https://www.heise.de/rss/heise-atom.xml"},
		{"technologyreview.com", "https://www.technologyreview.com/feed/"},
	} {
		for _, raw := range []string{
			site.domain, "www." + site.domain, "http://" + site.domain, "http://www." + site.domain + "/",
			"https://" + site.domain, "https://" + site.domain + "/", "https://www." + site.domain, "//www." + site.domain + "/",
			" HTTPS://WWW." + strings.ToUpper(site.domain) + ":443/#news ", site.feed,
		} {
			t.Run(raw, func(t *testing.T) { checkSiteFeed(t, raw, site.feed) })
		}
	}
	for _, raw := range []string{"rss.golem.de", "http://rss.golem.de/", "https://rss.golem.de/"} {
		t.Run(raw, func(t *testing.T) { checkSiteFeed(t, raw, "https://rss.golem.de/rss.php?feed=RSS2.0") })
	}
}

func TestPublisherHintsOnlyApplyToRoots(t *testing.T) {
	for _, tt := range []struct{ raw, want string }{
		{"golem.de/news/rss.xml", "https://golem.de/news/rss.xml"},
		{"rss.golem.de/rss.php?feed=RSS2.0&topic=tech", "https://rss.golem.de/rss.php?feed=RSS2.0&topic=tech"},
		{"https://www.golem.de/?feed=atom", "https://www.golem.de/?feed=atom"},
		{"golem.de/news?url=https://example.org", "https://golem.de/news?url=https://example.org"},
		{"www.spiegel.de/politik/index.rss", "https://www.spiegel.de/politik/index.rss"},
		{"http://www.heise.de/security/feed", "http://www.heise.de/security/feed"},
		{"technologyreview.com/?feed=rss2", "https://technologyreview.com/?feed=rss2"},
		{"blog.tagesschau.de", "https://blog.tagesschau.de/"},
		{"www.golem.de.example.org", "https://www.golem.de.example.org/"},
		{"notgolem.de", "https://notgolem.de/"},
	} {
		t.Run(tt.raw, func(t *testing.T) {
			// A failed, unrelated hint could still fall back to the right
			// address. Ensure it isn't attempted in the first place.
			if hint := homepageFeed(tt.want); hint != "" {
				t.Fatalf("unexpected homepage hint %q for %q", hint, tt.want)
			}
			checkSiteFeed(t, tt.raw, tt.want)
		})
	}
}

func TestDiscoveryRejectsNonSites(t *testing.T) {
	for _, raw := range []string{
		"", "/rss", "not a domain", "example", "ftp://golem.de", "file:///golem.de", "custom.scheme://golem.de",
		"javascript:alert(1)", "user@golem.de", "https://user@golem.de", "golem.de:8080",
	} {
		_, _, err := discoverWith(t.Context(), raw, func(_ context.Context, address, _, _ string) (Result, error) {
			t.Errorf("unexpected request for %q from %q", address, raw)
			return Result{}, ErrNoFeed
		})
		if !errors.Is(err, ErrNoFeed) {
			t.Errorf("Discover(%q) returned %v, want ErrNoFeed", raw, err)
		}
	}
	if _, err := Normalize("golem.de"); err == nil {
		t.Error("shorthand must be limited to discovery")
	}
}

func TestStaleHomepageFeed(t *testing.T) {
	const home = "https://www.golem.de/"
	const stale = "https://rss.golem.de/rss.php?feed=RSS2.0"
	const current = home + "new.xml"
	var mu sync.Mutex
	var calls []string
	fetch := func(_ context.Context, address, _, _ string) (Result, error) {
		mu.Lock()
		defer mu.Unlock()
		calls = append(calls, address)
		switch address {
		case stale:
			return Result{}, errors.New("retired feed")
		case home:
			u, _ := url.Parse(home)
			return Result{}, &documentError{u, []byte(`<link rel="alternate" type="application/rss+xml" href="/new.xml">`)}
		case current:
			return Result{Articles: []Article{{Title: "Today"}}}, nil
		default:
			return Result{}, ErrNoFeed
		}
	}
	address, result, err := discoverWith(t.Context(), home, fetch)
	if err != nil || address != current || len(result.Articles) != 1 || !slices.Equal(calls, []string{stale, home, current}) {
		t.Fatalf("got %q, %v, requests %v", address, err, calls)
	}
}
