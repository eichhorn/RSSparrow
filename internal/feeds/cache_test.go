package feeds

import (
	"context"
	"net/http"
	"os"
	"strings"
	"testing"
)

func TestPreload(t *testing.T) {
	old := client
	defer func() { client = old }()
	page := "<article><p>" + strings.Repeat("Long text, intended for the reader. ", 36) + `</p><p>Anzeige</p><figure><img src="/photo.png" width="600" height="300"><figcaption>Sample</figcaption></figure></article>`
	client = &http.Client{Transport: cleanupTransport{page}}
	x, issue := Preload(context.Background(), "https://www.example.org/rss", "https://example.org/article", "labels")
	if issue != "" || !strings.Contains(x.HTML, "Long text") || strings.Contains(x.HTML, "Anzeige") || x.Removed != 1 || len(x.Images) != 1 {
		t.Fatal(issue, x.Removed, len(x.Images))
	}
	for _, name := range []string{"one", "two"} {
		result := x.Render(func(src string) string {
			if src != "https://example.org/photo.png" {
				t.Error(src)
			}
			return "/images/" + name
		})
		if !strings.Contains(result, "/images/"+name) || strings.Contains(result, "cache-image-") {
			t.Error("proxy binding")
		}
	}
	for _, raw := range []string{"https://unrelated.invalid/x", "http://example.org/article"} {
		if _, issue = Preload(context.Background(), "https://example.org/rss", raw, "off"); issue != "origin" {
			t.Error(issue)
		}
	}
}

func TestLivePreload(t *testing.T) {
	if os.Getenv("RSSPARROW_LIVE_TEST") != "yes" {
		t.Skip()
	}
	const feed = "https://www.spiegel.de/schlagzeilen/index.rss"
	ctx := context.Background()
	out, err := Fetch(ctx, feed, "", "")
	if err != nil {
		t.Fatal("feed unavailable")
	}
	t.Logf("HTTP %d, %d ms, %s %s", out.Measure.Status, out.Measure.Millis, out.Measure.Kind, out.Measure.Encoding)
	counts := map[string]int{}
	for i := len(out.Articles) - 1; i >= 0 && i >= len(out.Articles)-8; i-- {
		x, issue := Preload(ctx, feed, out.Articles[i].URL, "labels")
		if issue != "" {
			counts[issue]++
			continue
		}
		if x.HTML == "" {
			t.Fatal("empty extract")
		}
		counts["ready"]++
		if counts["ready"] >= 2 {
			break
		}
	}
	t.Log(counts)
	if counts["ready"] == 0 {
		t.Fatal("no public sample")
	}
}
