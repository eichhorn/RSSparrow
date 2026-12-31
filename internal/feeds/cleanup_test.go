package feeds

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"

	dom "golang.org/x/net/html"
)

func TestCleanupModes(t *testing.T) {
	base, _ := url.Parse("https://example.org/")
	const page = `<article class="sponsored"><h1>Sponsored feature</h1>
 <div data-ad-slot="123">Buy now</div><div class="ad-container">Promotion</div>
 <p><strong>Anzeige</strong></p><div>Advertisement:</div>
 <p>Anzeige erstatten</p><p>Sponsored by the publisher</p><p class="advice">Advice</p>
 <pre><code><div class="ad">Example code</div></code></pre>
 <blockquote><p>Werbung</p></blockquote>
 <figure><figcaption><p>Anzeige</p></figcaption></figure>
 <p><a href="/news">Anzeige</a></p><p>Das Wort Werbung kommt hier vor.</p></article>`
	for mode, want := range map[string]int{"off": 0, "ads": 2, "labels": 4} {
		doc, _ := dom.Parse(strings.NewReader(page + strings.Repeat("<p>News report</p>", 25)))
		c := Cleanup{Mode: mode}
		c.apply(doc)
		body, e := renderText(doc, base)
		if e != nil || c.Removed != want || strings.Contains(body, "Buy now") != (mode == "off") || strings.Contains(body, "Advertisement:") != (mode != "labels") {
			t.Fatalf("%s: %d %v %s", mode, c.Removed, e, body)
		}
		for _, s := range []string{"Sponsored feature", "Sponsored by", "Anzeige erstatten", "Advice", "Example code", "<blockquote><p>Werbung", "<figcaption><p>Anzeige", "/news", "Das Wort Werbung"} {
			if !strings.Contains(body, s) {
				t.Errorf("%s lost %s", mode, s)
			}
		}
	}
}

type cleanupTransport struct{ page string }

func (tr cleanupTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{Request: req, StatusCode: 200, Header: http.Header{"Content-Type": {"text/html; charset=utf-8"}}, Body: io.NopCloser(strings.NewReader(tr.page))}, nil
}

func TestCleanupExtraction(t *testing.T) {
	old := client
	defer func() { client = old }()
	paragraph := "<p>" + strings.Repeat("Editorial content, independent reporting, and enough words for extraction. ", 10) + "</p>"
	for _, tc := range []struct {
		name, page string
		fallback   bool
		err        error
	}{
		{"normal", paragraph + "<p>Anzeige</p>" + `<div data-ad-slot="123"><img src="/promo.jpg"></div>` + paragraph, false, nil},
		{"fallback", `<div data-ad-unit="incorrect">` + paragraph + "</div>", true, nil},
		{"wall", `<div class="paywall ad"></div>` + paragraph, false, ErrPaywall},
	} {
		client = &http.Client{Transport: cleanupTransport{"<article>" + tc.page + "</article>"}}
		c := Cleanup{Mode: "labels"}
		body, e := ReadArticle(context.Background(), "https://example.org/story", Consent{}, nil, &c, func(s string) string { t.Errorf("unexpected image %s", s); return "" })
		if e != tc.err || c.Fallback != tc.fallback || e == nil && (!strings.Contains(body, "Editorial content") || strings.Contains(body, "Anzeige")) {
			t.Errorf("%s: %v %+v", tc.name, e, c)
		}
	}
}

func TestCleanupSample(t *testing.T) {
	file := os.Getenv("RSSPARROW_CLEANUP_SAMPLE")
	if file == "" {
		t.Skip()
	}
	b, e := os.ReadFile(file)
	if e != nil {
		t.Fatal(e)
	}
	base, _ := url.Parse("https://example.org/")
	c := Cleanup{Mode: "labels"}
	original, _ := extract(strings.NewReader(string(b)), base)
	result, e := extractWithCleanup(strings.NewReader(string(b)), base, &c)
	t.Logf("removed=%d bytes=%d original=%d result=%v", c.Removed, len(result), len(original), e)
	if e != nil && e != ErrPaywall {
		t.Fatal(e)
	}
}
