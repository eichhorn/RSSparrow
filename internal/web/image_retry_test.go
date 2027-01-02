package web

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestImageRetry(t *testing.T) {
	var s Server
	reg := &s.images
	ref := imageRef{1, 2, "https://example.org/image"}
	calls := 0
	fetch := func(context.Context, string) ([]byte, string, error) {
		calls++
		return nil, "", errors.New("unavailable")
	}
	for i := 0; i < 11; i++ {
		w := httptest.NewRecorder()
		if err := reg.serveAuthorized(t.Context(), w, ref, fetch); err != nil || w.Code != 204 || w.Body.Len() != 0 {
			t.Fatalf("unexpected missing image response: %d %v", w.Code, err)
		}
	}
	if calls != 1 {
		t.Fatalf("publisher requests: %d", calls)
	}
	other := ref
	other.owner++
	if err := reg.serveAuthorized(t.Context(), httptest.NewRecorder(), other, fetch); err != nil || calls != 2 {
		t.Fatal("retry delay shared between owners")
	}
	reg.retry[ref] = time.Now().Add(-time.Second)
	w := httptest.NewRecorder()
	err := reg.serveAuthorized(t.Context(), w, ref, func(context.Context, string) ([]byte, string, error) {
		return []byte("ok"), "image/png", nil
	})
	if err != nil || w.Code != 200 || w.Body.String() != "ok" {
		t.Fatal("image did not recover")
	}
	path := reg.register(1, 2)(ref.address)
	token := path[strings.LastIndex(path, "/")+1:]
	for _, tc := range []struct {
		owner int64
		id    string
		token string
	}{{1, "2", "unknown"}, {2, "2", token}, {1, "3", token}} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.SetPathValue("id", tc.id)
		req.SetPathValue("token", tc.token)
		if err := s.articleImage(httptest.NewRecorder(), req, actor{ID: tc.owner}); err != (problem{404, "image_missing"}) {
			t.Fatalf("unexpected token result: %v", err)
		}
	}
}
