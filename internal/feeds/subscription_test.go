package feeds

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

// Exercise the actual subscription and polling paths without contacting
// publishers or storing their content.
type feedResponse struct {
	address, contentType, body string
}

func (f feedResponse) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.String() != f.address || req.Method != "GET" || !strings.Contains(req.Header.Get("Accept"), "application/rss+xml") {
		return nil, errors.New("unexpected feed request")
	}
	return &http.Response{
		Request: req, StatusCode: 200, Body: io.NopCloser(strings.NewReader(f.body)),
		Header: http.Header{"Content-Type": {f.contentType}, "Etag": {"v1"}},
	}, nil
}

func TestSubscribeAndRefresh(t *testing.T) {
	old := client
	defer func() { client = old }()
	const all = "https://rss.golem.de/rss.php?feed=RSS2.0"
	const topic = "https://rss.golem.de/rss.php?feed=RSS2.0&topic=tech"
	const query = "https://rss.golem.de/?feed=atom"
	const mit = "https://www.technologyreview.com/feed/"
	const rss = "application/rss+xml"
	const latin = `<?xml version="1.0" encoding="ISO-8859-1"?>` + "<rss><channel><item><title>Gr\xfc\xdfe</title></item></channel></rss>"
	const win = "<rss><channel><item><title>1\x80</title></item></channel></rss>"
	for _, tt := range []struct {
		raw, address, contentType, body, encoding, title string
		count                                            int
	}{
		{"https://rss.golem.de/", all, rss, latin, "ISO-8859-1", "Grüße", 1},
		{all, all, rss, latin, "ISO-8859-1", "Grüße", 1},
		{topic, topic, rss, latin, "ISO-8859-1", "Grüße", 1},
		{query, query, rss + "; charset=windows-1252", win, "WINDOWS-1252", "1€", 1},
		{mit, mit, rss, wordpressFeed, "UTF-8", "B", 2},
	} {
		t.Run(tt.raw, func(t *testing.T) {
			client = &http.Client{Transport: feedResponse{tt.address, tt.contentType, tt.body}}
			address, result, err := Discover(context.Background(), tt.raw)
			if err != nil || address != tt.address || len(result.Articles) != tt.count || result.Articles[0].Title != tt.title {
				t.Fatalf("unexpected subscription: %s, %+v, %v", address, result, err)
			}
			updated, err := Fetch(context.Background(), address, result.ETag, "")
			if err != nil || updated.Measure.Issue != "" || updated.Measure.Encoding != tt.encoding || updated.Measure.Kind != "RSS" ||
				updated.ETag != "v1" || len(updated.Articles) != tt.count || updated.Articles[0].UID != result.Articles[0].UID {
				t.Fatalf("unexpected refresh: %+v, %v", updated, err)
			}
		})
	}
}

func TestInvalidFeedDiagnostics(t *testing.T) {
	old := client
	defer func() { client = old }()
	const raw = "https://example.org/feed/"
	for _, tt := range []struct {
		body  string
		want  error
		issue string
	}{
		{`<rss><channel><item><a href="/rss.xml">bad</item></channel></rss>`, ErrInvalidFeed, "parse"},
		{`<?xml version="1.0" encoding="made-up"?><rss/>`, ErrEncoding, "parse"},
		{strings.Repeat("x", Limit+1), ErrFeedTooLarge, "size"},
	} {
		client = &http.Client{Transport: feedResponse{raw, "application/rss+xml", tt.body}}
		_, out, err := Discover(context.Background(), raw)
		if !errors.Is(err, tt.want) || out.Measure.Issue != tt.issue || out.Measure.Status != 200 {
			t.Errorf("got %v, %+v, want %v (%s)", err, out.Measure, tt.want, tt.issue)
		}
	}
}

func TestImportedGolemRoot(t *testing.T) {
	old := client
	defer func() { client = old }()
	client = &http.Client{Transport: feedResponse{
		"https://rss.golem.de/rss.php?feed=RSS2.0", "application/rss+xml",
		"<rss><channel><item><title>News</title></item></channel></rss>",
	}}
	out, err := Fetch(context.Background(), "https://rss.golem.de/", "", "")
	if err != nil || len(out.Articles) != 1 {
		t.Fatalf("direct poll of imported feed: %+v, %v", out, err)
	}
}

func TestDirectoryWithUnknownCharset(t *testing.T) {
	const home = "https://example.org/news/"
	const feed = "https://example.org/updates.xml"
	old := client
	defer func() { client = old }()
	client = &http.Client{Transport: feedResponse{
		home, "text/html; charset=unknown",
		`<!DOCTYPE html><html><head><link rel="alternate" type="application/rss+xml" href="/updates.xml"></head></html>`,
	}}
	fetch := func(ctx context.Context, address, etag, modified string) (Result, error) {
		if address == feed {
			return Result{Articles: []Article{{Title: "News"}}}, nil
		}
		return Fetch(ctx, address, etag, modified)
	}
	address, _, err := discoverWith(context.Background(), home, fetch)
	if err != nil || address != feed {
		t.Fatalf("discovered %s, %v", address, err)
	}
}
