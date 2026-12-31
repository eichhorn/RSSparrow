package web

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type repositoryTransport func(*http.Request) (*http.Response, error)

func (f repositoryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestRepositorySearch(t *testing.T) {
	for _, tt := range []struct {
		provider, host, body, path string
	}{
		{"github", "api.github.com", `{"items":[{"full_name":"studio/reader","stargazers_count":3},{"full_name":"studio/reader"},{"full_name":"../reader"},{"full_name":"https://other.invalid"},{"full_name":"a/b/c"},{"full_name":"a/private","private":true}]}`, "studio/reader"},
		{"gitlab", "gitlab.com", `[{"path_with_namespace":"studio/subgroup/reader","star_count":3},{"path_with_namespace":"a/b","visibility":"internal"},{"path_with_namespace":"a/../b"}]`, "studio/subgroup/reader"},
	} {
		client := *repositoryClient
		client.Transport = repositoryTransport(func(r *http.Request) (*http.Response, error) {
			if r.URL.Host != tt.host || r.URL.Scheme != "https" || r.Method != "GET" || r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
				t.Fatal("unexpected outbound request")
			}
			if !strings.Contains(r.URL.RawQuery, "my+reader") {
				t.Fatal("missing encoded query")
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(tt.body))}, nil
		})
		rows, err := findRepositories(context.Background(), &client, tt.provider, repositorySearchURL(tt.provider, "my reader"))
		if err != nil || len(rows) != 1 || rows[0] != (repositoryMatch{tt.path, 3}) {
			t.Fatalf("unexpected %s results: %v, %v", tt.provider, rows, err)
		}
	}
	for _, q := range []string{"", "org/name", "https://example.org", "test&extra=yes", "a\nb", strings.Repeat("x", 81)} {
		if repositorySearchURL("github", q) != "" {
			t.Fatal("invalid search string accepted")
		}
	}
	if repositorySearchURL("example.org", "reader") != "" {
		t.Fatal("unrecognized search provider")
	}
}

func TestRepositorySearchErrors(t *testing.T) {
	for _, tc := range []struct {
		status int
		data   string
		want   int
	}{{429, "", 429}, {403, "", 429}, {302, "", 502}, {200, "{}", 502}, {200, strings.Repeat("x", 512<<10+1), 502}} {
		client := *repositoryClient
		n := 0
		client.Transport = repositoryTransport(func(r *http.Request) (*http.Response, error) {
			n++
			return &http.Response{StatusCode: tc.status, Header: http.Header{"Location": {"https://elsewhere.example/"}}, Body: io.NopCloser(strings.NewReader(tc.data))}, nil
		})
		_, err := findRepositories(context.Background(), &client, "github", repositorySearchURL("github", "demo"))
		if p, ok := err.(problem); n != 1 || !ok || p.status != tc.want {
			t.Fatalf("unexpected rejected request handling: %d %v", n, err)
		}
	}
}

func TestRepositorySearchSessionRequired(t *testing.T) {
	const origin = "https://reader.example"
	for _, mount := range []string{"", "/demo"} {
		s := Server{origin: origin, mount: mount}
		h, err := s.routes("reader.example")
		if err != nil {
			t.Fatal(err)
		}
		for from, want := range map[string]int{origin: 401, "https://other.example": 403} {
			req := httptest.NewRequest("POST", origin+mount+"/api/v1/releases/search", strings.NewReader(`{"provider":"github","query":"reader"}`))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Origin", from)
			res := httptest.NewRecorder()
			h.ServeHTTP(res, req)
			if from == origin && expectDemoRestriction(t, res) {
				continue
			}
			if res.Code != want {
				t.Errorf("%s from %s got %d, want %d", mount, from, res.Code, want)
			}
		}
	}
}
