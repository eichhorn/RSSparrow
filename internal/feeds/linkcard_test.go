package feeds

import (
	"context"
	"net/url"
	"strings"
	"testing"
)

func TestLinkMetadata(t *testing.T) {
	base, _ := url.Parse("https://example.org/a/b")
	card, src := linkMetadata(strings.NewReader(`<title>Fallback</title><meta property="og:title" content="Birds &amp; trees"><meta name="description" content=" Info  here "><meta property="og:image" content="/blue.jpg"><body><meta property="og:title" content="Ignore">`), base)
	if card.Host != "example.org" || card.Title != "Birds & trees" || card.Description != "Info here" || src != "https://example.org/blue.jpg" {
		t.Fatal(card, src)
	}
	for _, raw := range []string{"file:///", "http://127.0.0.1/", "http://[::1]/", "https://example.org:8080/"} {
		if _, e := InspectLink(context.Background(), raw); e == nil {
			t.Fatal(raw)
		}
	}
}
