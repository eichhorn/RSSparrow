package web

import (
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

func TestPublisherPreferredOverGenericCookies(t *testing.T) {
	cookies := []preference{{Name: "euconsent-v2", Value: "generic"}, {Name: "consentUUID", Value: "generic"}, {Name: "consentDate", Value: "generic"}, {Name: "news_consent20", Value: "fixture"}, {Name: "news_c20date", Value: "fixture"}}
	selected := declaredPreferences(cookies, []string{"news_consent20", "news_c20date"})
	c, _ := browserPreferences("news.example.org", selected, time.Now().Add(time.Hour))
	if len(c.Values) != 2 || c.Values["news_consent20"] == "" || c.Values["news_c20date"] == "" {
		t.Fatal("publisher preferences not selected")
	}
}
