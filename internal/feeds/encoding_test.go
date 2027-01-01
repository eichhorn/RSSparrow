package feeds

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestFeedEncoding(t *testing.T) {
	const latin = `<?xml version="1.0" encoding="ISO-8859-1"?>`
	const bom = "\xef\xbb\xbf"
	const windows = "application/rss+xml; charset=windows-1252"
	for _, tt := range []struct {
		name, prefix, header, raw, want, encoding string
	}{
		{"Latin-1", latin, windows, "Gr\xfc\xdfe \x80", "Grüße \u0080", "ISO-8859-1"},
		{"CP1252", `<?xml version='1.0' encoding = 'windows-1252'?>`, "", "\x93Caf\xe9\x94 \x80", "“Café” €", "WINDOWS-1252"},
		{"CP1252 alias", `<?xml version="1.0" encoding="cp1252"?>`, "", "1\x80", "1€", "WINDOWS-1252"},
		{"Latin-1 alias", `<?xml version="1.0" encoding="iso8859-1"?>`, "", "L\xf6sung", "Lösung", "ISO-8859-1"},
		{"HTTP charset", `<?xml version="1.0"?>`, windows, "Preis 1\x80", "Preis 1€", "WINDOWS-1252"},
		{"explicit UTF-8", `<?xml version="1.0" encoding="UTF-8"?>`, windows, "Übung", "Übung", "UTF-8"},
		{"UTF-8 BOM", bom, windows, "Lösung", "Lösung", "UTF-8"},
		{"UTF8 alias", `<?xml version="1.0" encoding="UTF8"?>`, "", "Grün", "Grün", "UTF-8"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			raw := tt.prefix + "<rss><channel><title>" + tt.raw + "</title><item><title><![CDATA[" + tt.raw + "]]></title></item></channel></rss>"
			data := []byte(raw)
			var m Measurement
			title, items, err := parseFeed(data, "https://example.org/rss", tt.header, &m)
			if err != nil || title != tt.want || len(items) != 1 || items[0].Title != tt.want || m.Kind != "RSS" || m.Encoding != tt.encoding {
				t.Fatalf("got %q %+v %+v %v", title, items, m, err)
			}
			if !bytes.Equal(data, []byte(raw)) {
				t.Fatal("mutated the discovery document")
			}
		})
	}
}

func TestFeedEncodingBoundaries(t *testing.T) {
	const latin = `<?xml version="1.0" encoding="ISO-8859-1"?>`
	const rss = "<rss><channel/></rss>"
	for _, tt := range []struct {
		raw  string
		want error
	}{
		{`<?xml version="1.0" encoding="unknown"?>` + rss, ErrEncoding},
		{"<rss><channel><title>\xff</title></channel></rss>", ErrEncoding},
		{latin + "<feed><title>" + strings.Repeat("\xe4", Limit/2) + "</title></feed>", ErrFeedTooLarge},
		{strings.Repeat(" ", Limit) + rss, ErrFeedTooLarge},
	} {
		if _, _, err := Parse([]byte(tt.raw), "https://example.org/"); !errors.Is(err, tt.want) {
			t.Errorf("got %v, want %v", err, tt.want)
		}
	}
	for _, invalid := range []string{
		"<!DOCTYPE rss>" + rss, rss + rss, "bad" + rss, "<rss><channel>\x08</channel></rss>",
		strings.Repeat("<a>", 65) + strings.Repeat("</a>", 65),
	} {
		if _, _, err := Parse([]byte(latin+invalid), "https://example.org/"); err == nil {
			t.Errorf("accepted invalid legacy XML %q", invalid)
		}
	}
	if err := Decode([]byte("<opml><body><![CDATA[bad\x08]]></body></opml>"), &struct{}{}); err == nil {
		t.Fatal("feed cleanup applied to OPML")
	}
}
