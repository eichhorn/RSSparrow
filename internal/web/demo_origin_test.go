package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDemoOrigin(t *testing.T) {
	const primary = "https://primary.example.org"
	const alias = "https://reader.example.org"
	const demo = "https://website.example.org"
	t.Setenv("RSSPARROW_FIRST_RUN", "false")
	t.Setenv("RSSPARROW_OIDC_ISSUER", "")
	t.Setenv("RSSPARROW_DEMO_ORIGIN", demo)
	for _, extra := range []string{"", alias} {
		t.Setenv("RSSPARROW_ADDITIONAL_ORIGIN", extra)
		h, err := New(nil, primary)
		if err != nil {
			t.Fatal(err)
		}
		check := func(method, target, origin string, want int) {
			t.Helper()
			r := httptest.NewRequest(method, target, nil)
			r.Header.Set("Origin", origin)
			r.Header.Set("X-Forwarded-Host", "website.example.org")
			r.Header.Set("X-Forwarded-Prefix", "/demo")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != want || w.Header().Get("Location") != "" {
				t.Errorf("%s %s from %q: got %d Location %q, want %d", method, target, origin, w.Code, w.Header().Get("Location"), want)
			}
		}
		check("GET", primary+"/", "", 200)
		if extra != "" {
			check("GET", alias+"/", "", 200)
		}
		check("GET", "https://unknown.example.org/demo", "", 403)
		for _, p := range []string{"/demo", "/demo/", "/demo?from=website", "/demo/app.js"} {
			check("GET", demo+p, "", 200)
		}
		for _, p := range []string{"/", "/api/v1/me", "/healthz", "/demonstration", "/demo//app.js", "/demo/../app.js", "/demo/%2e%2e/app.js", "/demo%2fapp.js"} {
			check("GET", demo+p, "", 404)
		}
		check("GET", demo+"/demo/api/v1/me", "", 401)
		check("POST", demo+"/demo/api/v1/logout", demo, 401)
		for _, other := range []string{"", primary, alias, demo + "/demo"} {
			check("POST", demo+"/demo/api/v1/logout", other, 403)
		}
		check("POST", primary+"/api/v1/logout", demo, 403)
	}
}

func TestInvalidDemoOrigin(t *testing.T) {
	const primary = "https://primary.example.org"
	const alias = "https://reader.example.org"
	t.Setenv("RSSPARROW_FIRST_RUN", "false")
	t.Setenv("RSSPARROW_OIDC_ISSUER", "")
	t.Setenv("RSSPARROW_ADDITIONAL_ORIGIN", alias)
	for _, v := range []string{primary, alias, "http://example.org", "https://example.org/demo", "https://*.example.org", "https://example.org?x=1", "https://user@example.org", "https://example.org#x"} {
		t.Setenv("RSSPARROW_DEMO_ORIGIN", v)
		if _, err := New(nil, primary); err == nil || !strings.Contains(err.Error(), "RSSPARROW_DEMO_ORIGIN") {
			t.Errorf("unexpected validation for %q: %v", v, err)
		}
	}
}

func TestDemoSessionAndLinks(t *testing.T) {
	const demo = "https://website.example.org"
	s := &Server{origin: demo, mount: "/demo", logins: &loginWindow{}, idp: &identity{client: http.DefaultClient}}
	h, err := s.routes("website.example.org")
	if err != nil {
		t.Fatal(err)
	}
	for _, age := range []int{120, -1} {
		w := httptest.NewRecorder()
		s.cookie(w, "", age)
		c := w.Result().Cookies()[0]
		if c.Path != "/demo" || c.Domain != "" || !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.MaxAge != age {
			t.Error("invalid demo session scope")
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", demo+"/demo/api/v1/oidc/callback?error=access_denied", nil))
	if !expectDemoRestriction(t, w) && (w.Code != 303 || w.Header().Get("Location") != "/demo?login=failed") {
		t.Error("failed OIDC callback left the reader")
	}
	if !strings.HasPrefix(s.images.register(1, 2)("https://example.org/img.png"), "/demo/api/v1/articles/2/images/") {
		t.Error("image URL left the reader")
	}
}
