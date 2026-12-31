package feeds

import (
	"net/netip"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	for _, raw := range []string{
		`<rss version="2.0"><channel><title>News</title><item><title>A</title><link>/a</link><guid>1</guid><description><![CDATA[<p>Text</p><script>hidden</script>]]></description></item></channel></rss>`,
		`<feed xmlns="http://www.w3.org/2005/Atom"><title>News</title><entry><id>1</id><title>A</title><link href="/a"/><content>Text</content></entry></feed>`,
	} {
		title, items, err := Parse([]byte(raw), "https://example.org/feed")
		if err != nil || title != "News" || len(items) != 1 || items[0].URL != "https://example.org/a" || items[0].Content != "Text" {
			t.Fatalf("unexpected result %q %v %v", title, items, err)
		}
	}
}
func TestBoundaries(t *testing.T) {
	for _, raw := range []string{"<html/>", "<rss/>", "<!DOCTYPE rss><rss/>", strings.Repeat("<a>", 80)} {
		if _, _, err := Parse([]byte(raw), "https://example.org/"); err == nil {
			t.Fatal("accepted invalid feed")
		}
	}
	for _, raw := range []string{"file:///a", "http://test.example:8000", "https://a@b/"} {
		if _, err := Normalize(raw); err == nil {
			t.Fatal("accepted invalid URL")
		}
	}
	for _, ip := range []string{"127.0.0.1", "169.254.169.254", "10.0.0.1", "::1", "fc00::1", "::ffff:127.0.0.1", "ff02::1"} {
		if public(netip.MustParseAddr(ip)) {
			t.Fatal(ip)
		}
	}
}

func TestJSONFeed32(t *testing.T) {
	_, items, e := Parse([]byte(`{"version":"https://jsonfeed.org/version/1.1","items":[{"id":"a","url":"/x","content_html":"<p>Text</p><script>hidden</script>"},{"id":"b","url":"javascript:test","content_text":"Story"}]}`), "https://example.org")
	if e != nil || len(items) != 2 || items[0].URL != "" || items[1].URL != "https://example.org/x" || items[1].Content != "Text" {
		t.Fatal(items, e)
	}
}
