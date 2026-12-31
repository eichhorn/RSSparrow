package web

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/eichhorn/rssparrow/internal/release"
)

// Only use for requests that must hit the demo policy before normal routing.
func expectDemoRestriction(t *testing.T, w *httptest.ResponseRecorder) bool {
	t.Helper()
	if release.Channel() != "demo" {
		return false
	}
	var result map[string]string
	if w.Code != 403 || json.Unmarshal(w.Body.Bytes(), &result) != nil || result["error"] != "demo_restricted" || w.Header().Get("Location") != "" || w.Header().Get("Set-Cookie") != "" {
		t.Fatalf("expected explicit demo restriction without cookie or redirect, got HTTP %d", w.Code)
	}
	return true
}
