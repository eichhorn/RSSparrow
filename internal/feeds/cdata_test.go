package feeds

import (
	"bytes"
	"encoding/xml"
	"errors"
	"strings"
	"testing"
)

// WordPress RSS with two isolated backspaces in separate full-text articles.
const wordpressFeed = `<?xml version="1.0" encoding="UTF-8"?><rss version="2.0"
 xmlns:content="http://purl.org/rss/1.0/modules/content/"
 xmlns:atom="http://www.w3.org/2005/Atom" xmlns:dc="http://purl.org/dc/elements/1.1/">
 <channel><title>Review</title>
 <atom:link rel="self" href="https://example.org/feed/" type="application/rss+xml"/>
 <item><title>A</title><link>https://example.org/a</link><dc:creator><![CDATA[Jane]]></dc:creator>
 <description>Excerpt</description><content:encoded><![CDATA[<p>A` + "\x08" + `B</p>]]></content:encoded></item>
 <item><title>B</title><link>https://example.org/b</link>
 <content:encoded><![CDATA[<p>C` + "\x08" + `D 🐦</p>]]></content:encoded></item>
 </channel></rss>`

func TestWordPressCDATARecovery(t *testing.T) {
	raw := []byte(wordpressFeed)
	var syntax *xml.SyntaxError
	if err := xml.Unmarshal(raw, &struct{}{}); !errors.As(err, &syntax) || !strings.Contains(syntax.Msg, "U+0008") {
		t.Fatalf("fixture should reproduce a strict XML failure, got %v", err)
	}
	title, articles, err := Parse(raw, "https://example.org/feed/")
	if err != nil || title != "Review" || len(articles) != 2 {
		t.Fatalf("read %q, %d articles, %v", title, len(articles), err)
	}
	if articles[1].Author != "Jane" || articles[1].Content != "A B" || articles[0].Markup != "<p>C D 🐦</p>" {
		t.Fatalf("lost metadata or full text: %+v", articles)
	}
	if !bytes.Equal(raw, []byte(wordpressFeed)) {
		t.Fatal("modified source buffer")
	}
}

func TestCDATARecoveryBoundaries(t *testing.T) {
	const prefix = "<feed><entry><title>T</title><content><![CDATA[one\ttwo\nthree\r\nfour\x00five\x1fsix]]></content>"
	const suffix = "</entry></feed>"
	const base = "https://example.org/feed"
	_, items, err := Parse([]byte(prefix+suffix), base)
	if err != nil || len(items) != 1 || items[0].Content != "one\ttwo\nthree\nfour five six" {
		t.Fatal(items, err)
	}
	for _, bad := range []string{
		"<link href=\"/test\x08\"/>", "<title>Bad\x08</title>", "<title>&#8;</title>",
		"<!-- <![CDATA[ --><id>t\x08</id><!-- ]]> -->", "<?pi <![CDATA[ ?><id>t\x08</id><?pi ]]> ?>",
		"<!DOCTYPE feed>", "<a></b>", "<![CDATA[\xff]]>", "<![CDATA[not closed",
		strings.Repeat("<a>", 65) + strings.Repeat("</a>", 65),
	} {
		if _, _, err := Parse([]byte(prefix+bad+suffix), base); err == nil {
			t.Errorf("accepted corrupt XML %q", bad)
		}
	}
}
