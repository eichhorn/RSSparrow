package web

import (
	"net/http/httptest"
	"testing"
)

func TestAdditionalOrigin(t *testing.T) {
	t.Setenv("RSSPARROW_FIRST_RUN", "false")
	t.Setenv("RSSPARROW_OIDC_ISSUER", "")
	const primary = "https://primary.example.org"
	const alias = "https://other.example.org"
	const unknown = "https://unknown.example.org"
	for _, extra := range []string{"", alias} {
		t.Setenv("RSSPARROW_ADDITIONAL_ORIGIN", extra)
		h, err := New(nil, primary)
		if err != nil {
			t.Fatal(err)
		}
		for _, host := range []string{primary, alias, unknown} {
			enabled := host == primary || host == extra
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", host+"/", nil))
			if (enabled && w.Code != 200) || (!enabled && w.Code != 403) {
				t.Errorf("extra=%q GET %s: got %d", extra, host, w.Code)
			}
			for _, origin := range []string{primary, alias, unknown, ""} {
				r := httptest.NewRequest("POST", host+"/__origin_probe", nil)
				r.Header.Set("Origin", origin)
				r.Header.Set("X-Forwarded-Host", "other.example.org")
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				if enabled && origin == host {
					if expectDemoRestriction(t, w) {
						continue
					}
					if w.Code != 404 && w.Code != 405 {
						t.Errorf("extra=%q POST %s: expected routing, got %d", extra, host, w.Code)
					}
				} else if w.Code != 403 {
					t.Errorf("extra=%q POST %s from %q: expected 403, got %d", extra, host, origin, w.Code)
				}
			}
		}
	}
}

func TestInvalidAdditionalOrigin(t *testing.T) {
	t.Setenv("RSSPARROW_FIRST_RUN", "false")
	t.Setenv("RSSPARROW_OIDC_ISSUER", "")
	const primary = "https://primary.example.org"
	for _, extra := range []string{
		"http://other.example.org", primary, "https://other.example.org/path",
		"https://*.example.org", "https://other.example.org?q=1",
		"https://user@other.example.org", "https://other.example.org#fragment",
	} {
		t.Setenv("RSSPARROW_ADDITIONAL_ORIGIN", extra)
		if _, err := New(nil, primary); err == nil {
			t.Errorf("accepted invalid additional origin %q", extra)
		}
	}
}
