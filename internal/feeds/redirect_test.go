package feeds

import (
	"errors"
	"net/http"
	"testing"
)

type legacyRedirect string

func (location legacyRedirect) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Scheme != "https" {
		return nil, errors.New("insecure request")
	}
	if req.URL.Host == "example.org" {
		return &http.Response{Request: req, StatusCode: 302, Header: http.Header{"Location": {string(location)}}, Body: http.NoBody}, nil
	}
	if req.Header.Get("If-None-Match") != "" || req.Header.Get("If-Modified-Since") != "" {
		return nil, errors.New("validator forwarded to feed host")
	}
	return (feedResponse{"https://feeds.example.org/main?a=1", "application/rss+xml", "<rss><channel><item><title>News</title></item></channel></rss>"}).RoundTrip(req)
}

func TestLegacyFeedRedirect(t *testing.T) {
	old := client
	defer func() { client = old }()
	const home = "https://example.org/feed/"
	const destination = "http://feeds.example.org/main?a=1"
	client = &http.Client{Transport: legacyRedirect(destination), CheckRedirect: checkRedirect}
	got, err := Fetch(t.Context(), home, "old", "yesterday")
	if err != nil || len(got.Articles) != 1 || got.resolved != "https://feeds.example.org/main?a=1" {
		t.Fatal(got, err)
	}
	if _, err := client.Get(home); !errors.Is(err, denied) {
		t.Fatalf("non-feed redirect changed: %v", err)
	}
	for _, location := range []string{"http://example.org/feed/", "http://feeds.example.org:8080/main", "http://user@feeds.example.org/main", "http://feeds.example.org:443/main", "ftp://feeds.example.org/main"} {
		client.Transport = legacyRedirect(location)
		if _, err := Fetch(t.Context(), home, "", ""); !errors.Is(err, denied) {
			t.Fatalf("expected rejection for %s, got %v", location, err)
		}
	}
}
