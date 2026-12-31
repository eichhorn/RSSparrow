package feeds

import (
	"context"
	dom "golang.org/x/net/html"
	"os"
	"strings"
	"testing"
)

func TestAccessSignals(t *testing.T) {
	for page, want := range map[string]string{
		`<script type="application/ld+json">[{"isAccessibleForFree":false}]</script>`:                         "uncertain",
		`<div data-area="paywall">Subscribe</div>`:                                                            "premium",
		`<meta property="article:content_tier" content="locked">`:                                             "premium",
		`<script>var paywall=true</script><p>A paywall</p>`:                                                   "unknown",
		`<div class="login-wall"></div>`:                                                                      "registration",
		`<section class="cookie-wall"></section><div class="paywall"></div>`:                                  "consent",
		`<script type="application/ld+json">{"isAccessibleForFree":true}</script><div class="paywall"></div>`: "uncertain",
	} {
		doc, _ := dom.Parse(strings.NewReader(page))
		if got, _ := classify(doc); got != want {
			t.Errorf("%s: %s", page, got)
		}
	}
}
func TestSubscriberMatch(t *testing.T) {
	base := "https://news.example.org/rss"
	for _, bad := range []string{"http://example.org", "https://example.org.invalid", "https://user@example.org", "https://localhost"} {
		if PublisherURL(base, bad) {
			t.Error(bad)
		}
	}
	data := []byte(`<rss><channel><title>Articles</title><item><title>Item</title><link>https://example.org/a</link><description>Full story</description></item></channel></rss>`)
	if s, e := matchSubscriber(data, base, "https://example.org/a#heading"); e != nil || s != "Full story" {
		t.Fatal(s, e)
	}
	if _, e := matchSubscriber(data, base, "https://example.org/b"); e == nil {
		t.Fatal("unrelated story")
	}
}
func TestLiveAccess(t *testing.T) {
	if os.Getenv("RSSPARROW_LIVE_TEST") != "yes" {
		t.Skip()
	}
	const feed = "https://www.spiegel.de/schlagzeilen/index.rss"
	ctx := context.Background()
	out, e := Fetch(ctx, feed, "", "")
	if e != nil {
		t.Fatal(e)
	}
	counts := map[string]int{}
	for i := len(out.Articles) - 1; i >= 0 && i >= len(out.Articles)-8; i-- {
		s, r := CheckAccess(ctx, feed, out.Articles[i].URL)
		counts[s+"/"+r]++
	}
	t.Log(counts)
	if len(counts) == 0 || len(counts) == 1 && counts["unknown/unavailable"] > 0 {
		t.Fatal("no sample")
	}
}
