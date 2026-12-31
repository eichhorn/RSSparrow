package feeds

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestConsentScope(t *testing.T) {
	c := Consent{Host: "news.example.org", Values: map[string]string{"cookie_consent": "choice"}}
	for _, target := range []string{"https://news.example.org/story", "https://img.news.example.org/story", "http://news.example.org/story", "https://news.example.org.evil.invalid/"} {
		req, _ := http.NewRequest("GET", target, nil)
		req.Header.Set("Cookie", "stale")
		c.apply(req)
		if (len(req.Cookies()) == 1) != (target == "https://news.example.org/story") {
			t.Fatal("wrong scope")
		}
	}
	for _, name := range []string{"session", "login", "authConsent", "password", "foo"} {
		if (Consent{c.Host, map[string]string{name: "test"}}).Valid() {
			t.Fatal("unapproved name")
		}
	}
	for _, value := range []string{"", "x; y=z", "header\r\nvalue"} {
		if (Consent{c.Host, map[string]string{"cookie_consent": value}}).Valid() {
			t.Fatal("invalid value")
		}
	}
	u, _ := url.Parse("https://news.example.org/consent/start")
	if !consentPage(u) {
		t.Fatal("missed consent redirect")
	}
	if !consentCopy("Accept cookies. Advertising and tracking. Privacy policy") || !consentCopy("Cookies akzeptieren. Werbung. Datenschutz.") || consentCopy("A story about privacy policy. Accept cookies") {
		t.Fatal("consent copy")
	}
	page := "<html><body><main><h1>Publisher</h1><h2>Accept cookies</h2><p>" + strings.Repeat("Advertising and tracking are optional. Read our privacy policy. ", 10) + "</p></main></body></html>"
	_, err := extract(strings.NewReader(page), u)
	if err != ErrConsent {
		t.Fatalf("consent returned as article: %v", err)
	}
}

func TestPreferenceHints(t *testing.T) {
	got := preferenceHints([]byte(`{"cookieName":"news_consent20","cookieDateName":"news_c20date","cookieName":"news_consent20","cookieName":"login_consent","cookieName":"session","value":"unknown_consent"}`))
	if len(got) != 2 || got[0] != "news_consent20" || got[1] != "news_c20date" {
		t.Fatal("wrong hints")
	}
}
