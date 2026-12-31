package feeds

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"net/url"
	"strings"
	"testing"
)

func TestPreviewSources(t *testing.T) {
	base, _ := url.Parse("https://example.org/news/item")
	for _, markup := range []string{`<meta name="twitter:image" content="/other"><meta property="og:image" content="../photo">`, `<meta name="twitter:image" content="/photo">`, `<img src="logo"><article><img src="/photo"></article>`} {
		if got := previewURL(strings.NewReader(markup), base, true); got != "https://example.org/photo" {
			t.Fatal(got)
		}
	}
}
func TestPreviewResize(t *testing.T) {
	for _, n := range []int{1, 320} {
		var b bytes.Buffer
		png.Encode(&b, image.NewRGBA(image.Rect(0, 0, n, n)))
		data := resizePreview(b.Bytes())
		if n == 1 {
			if len(data) != 0 {
				t.Fatal("pixel accepted")
			}
			continue
		}
		cfg, e := jpeg.DecodeConfig(bytes.NewReader(data))
		if e != nil || cfg.Width != 160 || cfg.Height != 160 {
			t.Fatal(cfg, e)
		}
	}
}
