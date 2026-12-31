package store

import (
	"strings"
	"testing"
)

func TestCanonicalLinks(t *testing.T) {
	for raw, want := range map[string]string{
		"https://EXAMPLE.org:443/news?utm_medium=rss&b=2&a=1&fbclid=z#part": "https://example.org/news?a=1&b=2",
		"https://example.org/?utm_source=feed":                              "",
		"https://example.org/?id=41":                                        "https://example.org/?id=41",
		"https://example.org/#/news/4":                                      "https://example.org/#/news/4",
		"https://example.org/x%2Fy":                                         "https://example.org/x%2Fy",
		"/story":                                                            "", "": "", "https://example.org/post?bad=%xx": "",
	} {
		if got := canonicalLink(raw); got != want {
			t.Errorf("%q => %q", raw, got)
		}
	}
	if key("") != nil || bodyKey("Read more…") != nil {
		t.Fatal("empty keys must not match")
	}
}
func TestNearCopies(t *testing.T) {
	a := story{title: "New update for home automation", body: "Today the local team announced a new update for their home automation platform. This release adds support for more devices and improves the stability of existing installations. Administrators can now review configuration changes before a restart and easily roll back to the last working setup without any loss of data or downtime."}
	grams := shingles(words(a.body), 3)
	b := a
	b.body = strings.Replace(a.body, "local", "regional", 1)
	if !similar(a, b, grams) {
		t.Fatal("minor edit")
	}
	b.title = "New update for home automation 2"
	if similar(a, b, grams) {
		t.Fatal("version numbers")
	}
	b.title = "Unrelated news entirely"
	if similar(a, b, grams) {
		t.Fatal("unrelated headline")
	}
	b.title = a.title
	b.body = "This article covers another aspect of the same event."
	if similar(a, b, grams) {
		t.Fatal("headline alone")
	}
}
