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

func TestCruiselevelCover(t *testing.T) {
	base, _ := url.Parse("https://example.org/story/")
	const dir = "/wp-content/uploads/2020/08/"
	page := `<html><head><meta property="og:image" content="` + dir + `glosse.png"></head>
<body><article><figure><img src="` + dir + `glosse-1024x576.png" srcset="` +
		dir + `glosse-1024x576.png 1024w, ` + dir + `glosse-300x169.png 300w, ` +
		dir + `glosse-768x432.png 768w, ` + dir + `glosse-1536x864.png 1536w, ` +
		dir + `glosse.png 1920w"><figcaption>Credit</figcaption></figure><p>` +
		strings.Repeat("Editorial copy, with punctuation and enough words for extraction. ", 15) +
		`</p></article></body></html>`
	var urls []string
	body, err := extract(strings.NewReader(page), base, func(src string) string {
		urls = append(urls, src)
		return "/local/image"
	})
	if err != nil || len(urls) != 1 || urls[0] != "https://example.org"+dir+"glosse-1536x864.png" ||
		strings.Count(body, "<img ") != 1 || !strings.Contains(body, "Credit") || !strings.Contains(body, "Editorial copy") {
		t.Fatal(err, urls, body)
	}
}

func TestCoverKey(t *testing.T) {
	const cover = "https://example.org/wp-content/uploads/photo.jpg?id=1"
	for _, tc := range []struct {
		address string
		match   bool
	}{
		{cover + "&w=800&height=600", true},
		{strings.Replace(cover, ".jpg", "-800x600.jpg", 1), true},
		{cover + "&crop=left", false},
		{cover + "&w=other", false},
		{strings.Replace(cover, "id=1", "id=2", 1), false},
		{strings.Replace(cover, "example.org", "other.org", 1), false},
	} {
		if (coverKey(cover) == coverKey(tc.address)) != tc.match {
			t.Error(tc.address)
		}
	}
}
