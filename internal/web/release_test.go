package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"sync"
	"testing"
	"time"
)

func TestProfileBoundaries(t *testing.T) {
	p := aiSettings{Audience: "simple", Focus: "security"}
	if !validProfile(p) || profilePrompt(p, "translate") != "" || profilePrompt(p, "short") == "" {
		t.Fatal("profile")
	}
	p.Focus = "unrecognized"
	if validProfile(p) {
		t.Fatal("unknown focus")
	}
}
func checkConcurrent65(t *testing.T, app http.Handler, origin string, cookie *http.Cookie) {
	t.Helper()
	var wg sync.WaitGroup
	const workers = 8
	paths := []string{"notifications/digests", "articles", "catalog", "offline?owner=1&days=7&limit=50"}
	times := make([]time.Duration, workers*len(paths))
	start := time.Now()
	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j, path := range paths {
				req := httptest.NewRequest("GET", origin+"/api/v1/"+path, nil)
				req.AddCookie(cookie)
				rec := httptest.NewRecorder()
				before := time.Now()
				app.ServeHTTP(rec, req)
				times[i*len(paths)+j] = time.Since(before)
				if rec.Code != 200 || !json.Valid(rec.Body.Bytes()) {
					t.Errorf("%s status %d", path, rec.Code)
				}
			}
		}()
	}
	wg.Wait()
	sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
	t.Logf("concurrent read smoke: %d requests, %d clients, elapsed %s, p95 %s", len(times), workers, time.Since(start), times[(len(times)*95-1)/100])
}
