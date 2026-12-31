package feeds

import (
	"net/url"
	"strings"
	"testing"
)

func TestSiteIcons(t *testing.T) {
	root := siteRoot("https://example.org/news/rss?q=local")
	if root != "https://example.org/" {
		t.Fatal(root)
	}
	base, _ := url.Parse(root)
	links := iconLinks(strings.NewReader(`<link rel="stylesheet" href="ignore.css"><link rel="shortcut ICON" href="/icon.png"><link rel="apple-touch-icon" href="apple.png"><body><link rel="icon" href="ignore.png">`), base)
	if len(links) != 2 || links[0] != root+"icon.png" || links[1] != root+"apple.png" {
		t.Fatal(links)
	}
	if iconType([]byte("<html>")) != "" || iconType([]byte("\x89PNG\r\n\x1a\n")) != "image/png" {
		t.Fatal("wrong image type")
	}
}
