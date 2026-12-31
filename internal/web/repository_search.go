package web

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/eichhorn/rssparrow/internal/feeds"
)

// Provider requests are anonymous. Never pass the reader request or trust
// clone/feed URLs supplied by a provider. The client builds the feed URL.
var repositoryClient = &http.Client{
	Transport: feeds.SharingTransport(),
	Timeout:   7 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

var repositoryQuery = regexp.MustCompile(`^[\pL\pN._-][\pL\pN._ -]{0,79}$`)
var repositoryPath = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.-]*(/[a-zA-Z0-9_][a-zA-Z0-9_.-]*)+$`)

type repositoryMatch struct {
	Path  string `json:"path"`
	Stars int    `json:"stars"`
}

func repositorySearchURL(provider, query string) string {
	if !repositoryQuery.MatchString(query) {
		return ""
	}
	switch provider {
	case "github":
		return "https://api.github.com/search/repositories?per_page=10&q=" + url.QueryEscape(query+" in:name")
	case "gitlab":
		return "https://gitlab.com/api/v4/projects?visibility=public&simple=true&per_page=10&search=" + url.QueryEscape(query)
	}
	return ""
}

func (s *Server) searchReleases(w http.ResponseWriter, r *http.Request, a actor) error {
	var input struct{ Provider, Query string }
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	if decode(r, &input) != nil {
		return invalid
	}
	endpoint := repositorySearchURL(input.Provider, strings.TrimSpace(input.Query))
	if endpoint == "" {
		return invalid
	}
	w.Header().Set("Cache-Control", "private, no-store")
	if !s.limit43(r.Context(), "release-search:"+input.Provider+":"+strconv.FormatInt(a.ID, 10), 8) {
		return problem{429, "search_limit"}
	}
	matches, err := findRepositories(r.Context(), repositoryClient, input.Provider, endpoint)
	if err != nil {
		return err
	}
	return jsonOut(w, matches)
}

func findRepositories(ctx context.Context, client *http.Client, provider, endpoint string) ([]repositoryMatch, error) {
	unavailable := problem{502, "search_unavailable"}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, unavailable
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", feeds.UserAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, unavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode == 429 || resp.StatusCode == 403 {
		return nil, problem{429, "search_limit"}
	}
	if resp.StatusCode != 200 {
		return nil, unavailable
	}
	const maximum = 512 << 10
	data, err := io.ReadAll(io.LimitReader(resp.Body, maximum+1))
	if err != nil || len(data) > maximum {
		return nil, unavailable
	}
	out := make([]repositoryMatch, 0, 10)
	seen := make(map[string]bool)
	add := func(path string, stars int) {
		if len(out) >= 10 || len(path) > 250 || stars < 0 || !repositoryPath.MatchString(path) || seen[path] {
			return
		}
		if provider == "github" && strings.Count(path, "/") != 1 {
			return
		}
		out = append(out, repositoryMatch{path, stars})
		seen[path] = true
	}
	if provider == "github" {
		var result struct {
			Items []struct {
				Path    string `json:"full_name"`
				Stars   int    `json:"stargazers_count"`
				Private bool   `json:"private"`
			} `json:"items"`
		}
		if json.Unmarshal(data, &result) != nil || result.Items == nil {
			return nil, unavailable
		}
		for _, repo := range result.Items {
			if !repo.Private {
				add(repo.Path, repo.Stars)
			}
		}
	} else {
		var result []struct {
			Path       string `json:"path_with_namespace"`
			Stars      int    `json:"star_count"`
			Visibility string `json:"visibility"`
		}
		if json.Unmarshal(data, &result) != nil || result == nil {
			return nil, unavailable
		}
		for _, repo := range result {
			if repo.Visibility == "" || repo.Visibility == "public" {
				add(repo.Path, repo.Stars)
			}
		}
	}
	return out, nil
}
