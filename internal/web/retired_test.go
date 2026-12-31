package web

import (
	"net/http/httptest"
	"testing"
)

// Exercise the actual router. Authentication errors would indicate that a
// previously retired service is still mounted and reachable by a signed-in user.
func TestRetiredSurfaces(t *testing.T) {
	s := Server{origin: "https://reader.example.org"}
	h, err := s.routes("reader.example.org")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"integrations", "external/articles", "external/feeds", "radar", "briefings", "digest-mail", "sharing", "sharing/github/connect", "articles/1/share", "articles/1/handoff"} {
		for _, method := range []string{"GET", "POST"} {
			r := httptest.NewRequest(method, s.origin+"/api/v1/"+path, nil)
			r.Header.Set("Origin", s.origin)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if method == "POST" && expectDemoRestriction(t, w) {
				continue
			}
			if w.Code != 404 && w.Code != 405 {
				t.Errorf("%s %s status %d", method, path, w.Code)
			}
		}
	}
}
