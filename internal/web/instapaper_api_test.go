package web

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"testing"
)

func TestInstapaperURLCleanup(t *testing.T) {
	for raw, want := range map[string]string{
		"https://EXAMPLE.org:443/story?utm_medium=rss&b=2&id=123&fbclid=z#part": "https://example.org/story?b=2&id=123",
		"https://example.org/news?utm_source=feed&MC_EID=1&WT_mc=feed&gclid=2":  "https://example.org/news",
		"http://example.org:80/?v=abc-1&lang=de&t=42&v=def":                     "http://example.org/?lang=de&t=42&v=abc-1&v=def",
		"https://example.org/blog?q=hello%20world&page=3":                       "https://example.org/blog?page=3&q=hello+world",
		"https://example.org/blog?author=42":                                    "https://example.org/blog?author=42",
		"https://example.org/blog?":                                             "https://example.org/blog",
	} {
		if got := instapaperURL(raw); got != want || instapaperURL(got) != got {
			t.Errorf("cleanup(%q) = %q, want %q", raw, got, want)
		}
	}
	for _, suffix := range []string{
		"?id=42&x-Amz-Signature=x", "?oauth_token=x", "?%74oken=x", "?tok%2565n=x", "?api_key=x",
		"?a=%2", "?bad=name;access_key=x", "?auth=x", "?id=%0D%0A", "?sig=x&fbclid=1",
		"?redirect=https%3A%2F%2Fexample.org%2Fu%3Ftoken%3Dx", "?id=abc%40example.org",
		"?AWSAccessKeyId=x", "?authKey=x", "?path=%253Ftoken%253Dx", "?sig%5B%5D=1", "?accessToken=x", "?key-pair-id=x", "?X-Goog-Date=x",
		"/reset-password/123", "/unsubscribe/123", ";jsessionid=x",
	} {
		if instapaperURL("https://example.org/news"+suffix) != "" {
			t.Errorf("sensitive URL not rejected for %q", suffix)
		}
	}
}

func instapaperTestResponse(body string) *http.Response {
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}
}

func TestInstapaperAPIPagination(t *testing.T) {
	token := rand.Text()
	n := 0
	relay := instapaperRelay{
		transport: repositoryTransport(func(r *http.Request) (*http.Response, error) {
			n++
			params := r.URL.Query()
			if r.Method != "GET" || r.URL.Host != "www.instapaper.com" || r.URL.Path != "/api/2/bookmarks" ||
				r.Header.Get("Authorization") != "Bearer "+token || r.Header.Get("Accept") != "application/json" ||
				len(params) != 3 || params.Get("limit") != "100" {
				t.Fatal("unexpected list request")
			}
			switch n {
			case 1:
				if params.Get("since") != "78" || params.Get("offset") != "0" {
					t.Fatal("delta must keep its timestamp")
				}
				ids := make([]int64, 99)
				for i := range ids {
					ids[i] = int64(i + 1)
				}
				deletions, _ := json.Marshal(ids)
				return instapaperTestResponse(`{"bookmarks":[{"id":100,"url":"https://example.org/1","title":"One","description":"Story","archived":true,"author":"A","time":1000,"pubtime":990,"folder_id":17}],"deleted_ids":` + string(deletions) + `,"total":101}`), nil
			case 2:
				if params.Get("since") != "78" || params.Get("offset") != "100" {
					t.Fatal("must count deletions in the offset")
				}
				return instapaperTestResponse(`{"bookmarks":[{"id":101,"url":null,"private_source":"reader","archived":false}],"deleted_ids":[],"total":101,"next":"https://example.org/"}`), nil
			case 3:
				if params.Get("since") != "1234" || params.Get("offset") != "0" {
					t.Fatal("incremental sync lost watermark")
				}
				return instapaperTestResponse(`{"bookmarks":[],"deleted_ids":[100],"total":1}`), nil
			}
			t.Fatal("unexpected additional request")
			return nil, nil
		}),
	}
	page, err := relay.listBookmarks(t.Context(), token, 78, "")
	if err != nil || page.Next != "100" || len(page.DeletedIDs) != 99 || len(page.Bookmarks) != 1 || page.Total != 101 {
		t.Fatalf("bad initial page: %v", err)
	}
	b := page.Bookmarks[0]
	if b.ID != 100 || !b.Archived || b.URL != "https://example.org/1" || b.Title != "One" || b.Description != "Story" || b.FolderID != 17 || b.Time != 1000 || b.PubTime != 990 || b.Author != "A" {
		t.Fatal("lost bookmark data")
	}
	page, err = relay.listBookmarks(t.Context(), token, 78, page.Next)
	if err != nil || page.Next != "" || len(page.Bookmarks) != 1 || page.Bookmarks[0].PrivateSource != "reader" || page.Bookmarks[0].URL != "" {
		t.Fatal("bad final page")
	}
	page, err = relay.listBookmarks(t.Context(), token, 1234, "")
	if err != nil || page.Next != "" || len(page.DeletedIDs) != 1 || page.DeletedIDs[0] != 100 {
		t.Fatal("bad tombstone page")
	}
	if _, err = relay.listBookmarks(t.Context(), token, 1234, "-1"); err == nil {
		t.Fatal("invalid offset accepted")
	}
}

func TestInstapaperAPIMove(t *testing.T) {
	token := rand.Text()
	for _, archive := range []bool{true, false} {
		want := "home"
		if archive {
			want = "archive"
		}
		relay := instapaperRelay{transport: repositoryTransport(func(r *http.Request) (*http.Response, error) {
			var body map[string]string
			if r.Method != "POST" || r.URL.String() != "https://www.instapaper.com/api/2/bookmarks/12/move" ||
				r.Header.Get("Authorization") != "Bearer "+token || json.NewDecoder(r.Body).Decode(&body) != nil || len(body) != 1 || body["section"] != want {
				t.Fatal("unexpected move request")
			}
			return instapaperTestResponse(`{"id":12,"archived":` + strconv.FormatBool(archive) + `}`), nil
		})}
		if err := relay.archiveBookmark(t.Context(), token, 12, archive); err != nil {
			t.Fatal(err)
		}
	}
}

func TestInstapaperAPIInvalidResponse(t *testing.T) {
	token := rand.Text()
	var body string
	relay := instapaperRelay{
		lookup: func(context.Context, string, string) ([]netip.Addr, error) {
			return []netip.Addr{netip.MustParseAddr("1.1.1.1")}, nil
		},
		transport: repositoryTransport(func(r *http.Request) (*http.Response, error) {
			return instapaperTestResponse(body), nil
		}),
	}
	for _, body = range []string{"", `{}`, `{"bookmarks":null}`, `{"bookmarks":[{}]}`, `{"bookmarks":[],"deleted_ids":[0]}`, `{"bookmarks":[]} {}`, fmt.Sprintf(`{"bookmarks":[],"title":"%s"}`, strings.Repeat("x", 4<<20))} {
		if _, err := relay.listBookmarks(t.Context(), token, 78, ""); err != errInstapaperFailed {
			t.Fatal("invalid list response advanced synchronization")
		}
	}
	for _, body = range []string{"", `{"id":0}`, `{"id":-5}`, `{"error":{"code":400}}`} {
		if _, err := relay.saveBookmark(t.Context(), token, "https://example.org/item?id=1"); err != errInstapaperFailed {
			t.Fatal("missing or invalid bookmark ID accepted")
		}
	}
	for _, body = range []string{"", `{"id":7}`, `{"id":6,"archived":false}`, `{"id":7,"archived":true}`} {
		if err := relay.archiveBookmark(t.Context(), token, 7, false); err != errInstapaperFailed {
			t.Fatal("move not confirmed")
		}
	}
}

func TestInstapaperSectionSnapshot(t *testing.T) {
	token := rand.Text()
	calls := 0
	relay := instapaperRelay{transport: repositoryTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != "GET" || r.URL.Host != "www.instapaper.com" || r.Header.Get("Authorization") != "Bearer "+token {
			t.Fatal("unexpected request")
		}
		if calls == 1 {
			if r.URL.RequestURI() != "/api/2/folders" {
				t.Fatal("wrong folder endpoint")
			}
			return instapaperTestResponse(`{"folders":[{"id":123,"count":2}]}`), nil
		}
		p := r.URL.Query()
		if r.URL.Path != "/api/2/bookmarks" || p.Has("since") || p.Get("section") != "folder" || p.Get("folder_id") != "123" || p.Get("limit") != "100" {
			t.Fatal("incorrect folder scope")
		}
		if calls == 2 && p.Get("offset") == "0" {
			return instapaperTestResponse(`{"bookmarks":[{"id":1}],"total":2}`), nil
		}
		if calls == 3 && p.Get("offset") == "1" {
			return instapaperTestResponse(`{"bookmarks":[{"id":2}],"total":2}`), nil
		}
		return instapaperTestResponse(`{"bookmarks":[],"total":2}`), nil
	})}
	ctx := t.Context()
	folders, err := relay.folderIDs(ctx, token)
	if err != nil || len(folders) != 1 || folders[0] != 123 {
		t.Fatal("missing folder")
	}
	first, err := relay.sectionPage(ctx, token, "folder", 123, "")
	if err != nil || first.Next != "1" {
		t.Fatal("ignored incomplete snapshot")
	}
	second, err := relay.sectionPage(ctx, token, "folder", 123, first.Next)
	if err != nil || second.Next != "" || len(second.Bookmarks) != 1 || second.Bookmarks[0].ID != 2 {
		t.Fatal("bad last folder page")
	}
	if _, err = relay.sectionPage(ctx, token, "folder", 123, ""); err == nil {
		t.Fatal("accepted stalled page")
	}
	if _, err = relay.listBookmarks(ctx, token, 0, ""); err == nil {
		t.Fatal("change feed cannot bootstrap an account")
	}
}
