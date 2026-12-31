package feeds

import (
	dom "golang.org/x/net/html"
	"net/url"
	"strings"
	"testing"
)

func TestArticleImages(t *testing.T) {
	base, _ := url.Parse("https://example.org/stories/test")
	page := `<article><p>` + strings.Repeat("Readable editorial content with some punctuation, and another sentence. ", 12) + `</p><figure><picture><img src="placeholder.jpg" data-src="../real.jpg" alt="A &amp; B" onerror="bad()"></picture><figcaption>Credit</figcaption></figure><img src="/pixel" width="1"><img src="javascript:bad()"><img src="/bad.svg"><img srcset="/small 480w, /big 1440w, /huge 3200w"></article>`
	doc, _ := dom.Parse(strings.NewReader(page))
	var urls []string
	route := func(src string) string { urls = append(urls, src); return "/local/image" }
	body, err := renderText(doc, base, route)
	if err != nil || len(urls) != 2 || urls[0] != "https://example.org/real.jpg" || urls[1] != "https://example.org/big" || strings.Contains(body, "onerror") || !strings.Contains(body, "A &amp; B") || !strings.Contains(body, "Credit") {
		t.Fatal(urls, err)
	}
	page = `<html><head><meta property="og:image" content="/cover.jpg"></head><body>` + page + `</body></html>`
	urls = nil
	body, err = extract(strings.NewReader(page), base, route)
	if err != nil || !strings.Contains(body, "/local/image") || !strings.Contains(strings.Join(urls, ","), "cover.jpg") {
		t.Fatal(err, urls)
	}
}
