package web

import (
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func TestBrowserPreferences(t *testing.T) {
	expiry := time.Now().Add(time.Hour).Unix()
	c, until := browserPreferences("news.example.org", []preference{{"login_consent", "fixture", 0}, {"session", "fixture", 0}, {"cookie_consent", "fixture", float64(expiry)}, {"analytics", "fixture", 0}}, time.Now().Add(24*time.Hour))
	if len(c.Values) != 1 || !c.Valid() || c.Values["cookie_consent"] == "" || until.Unix() != expiry {
		t.Fatal("cookie scope or lifetime")
	}
}

func TestBrowserPreferenceLifetime(t *testing.T) {
	first := time.Now().Add(120 * 24 * time.Hour).Unix()
	last := first + 86400
	publisher := []preference{
		{"news_consent20", "choice", float64(last)},
		{"news_c20date", "date", float64(first)},
		{"tracking_consent", "ignored", 1},
	}
	c, until := browserPreferences("news.example.org", publisher, consentDeadline(0))
	if len(c.Values) != 2 || until.Unix() != first {
		t.Fatal("unlimited retention must respect the first publisher expiry")
	}
	finite := consentDeadline(7)
	if _, until := browserPreferences("news.example.org", publisher, finite); !until.Equal(finite) || finite.IsZero() {
		t.Fatal("an earlier user deadline must take precedence")
	}
	c, until = browserPreferences("news.example.org", []preference{
		{"news_consent20", "choice", -1}, {"login_consent", "ignored", -1},
	}, consentDeadline(0))
	if !until.IsZero() || len(c.Values) != 1 || c.Values["news_consent20"] == "" {
		t.Fatal("a preference without a publisher deadline should have no reader limit")
	}
}

func TestPublisherPreferredOverGenericCookies(t *testing.T) {
	cookies := []preference{{Name: "euconsent-v2", Value: "generic"}, {Name: "consentUUID", Value: "generic"}, {Name: "consentDate", Value: "generic"}, {Name: "news_consent20", Value: "fixture"}, {Name: "news_c20date", Value: "fixture"}}
	selected := declaredPreferences(cookies, []string{"news_consent20", "news_c20date"})
	c, _ := browserPreferences("news.example.org", selected, time.Now().Add(time.Hour))
	if len(c.Values) != 2 || c.Values["news_consent20"] == "" || c.Values["news_c20date"] == "" {
		t.Fatal("publisher preferences not selected")
	}
}

// Exercise the real owner/host checks on the disposable database. No socket,
// publisher, browser, or actual cookies are needed for the preview fixture.
type previewFixture struct{}

func (previewFixture) RoundTrip(req *http.Request) (*http.Response, error) {
	defer req.Body.Close()
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"status":"ready","image":"fixture"}`))}, nil
}

func checkConsentPreview(t *testing.T, call func(string, string, string, int) string) {
	t.Helper()
	old := browserHTTP
	browserHTTP = &http.Client{Transport: previewFixture{}}
	defer func() { browserHTTP = old }()
	defer t.Setenv("RSSPARROW_BROWSER", os.Getenv("RSSPARROW_BROWSER"))
	t.Setenv("RSSPARROW_BROWSER", "1")
	const path = "feeds/1/consent/browser"
	const body = `{"article":1,"host":"news.example.org","session":"12345678-1234-1234-1234-123456789012","op":"open"`
	for _, field := range []string{"", `,"days":0`, `,"days":90`} {
		if !strings.Contains(call("POST", path, body+field+"}", 200), `"status":"ready"`) {
			t.Fatal("preview not available")
		}
	}
	call("POST", path, body+`,"days":91}`, 400)
	call("POST", path, body+`,"days":-1}`, 400)
	call("POST", path, strings.Replace(body, "news.example.org", "other.invalid", 1)+"}", 400)
}
