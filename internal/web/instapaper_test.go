package web

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/eichhorn/rssparrow/internal/store"
)

func TestInstapaperURLPrivacy(t *testing.T) {
	token := rand.Text()
	blocked := instapaperRelay{
		lookup: func(context.Context, string, string) ([]netip.Addr, error) {
			t.Fatal("looked up a rejected URL")
			return nil, nil
		},
		transport: repositoryTransport(func(*http.Request) (*http.Response, error) {
			t.Fatal("attempted to post a private URL")
			return nil, nil
		}),
	}
	for _, invalidToken := range []string{"", token + "\n" + token} {
		if _, err := blocked.saveBookmark(t.Context(), invalidToken, "https://example.org/"); err != errInstapaperFailed {
			t.Fatal("unusable token was not rejected before lookup")
		}
	}
	for _, raw := range []string{
		"", "file:///local", "javascript:void(0)", "http://localhost/a", "https://test.local/", "https://app.internal/",
		"http://127.0.0.1/", "http://[::1]/", "https://192.168.1.1/", "http://2130706433/", "https://home.arpa/",
		"https://person@example.org/post", "https://example.org:8080/", "https://example.org/news?token=redacted",
	} {
		if _, err := blocked.saveBookmark(t.Context(), token, raw); err != errInstapaperSkipped {
			t.Error("unsafe address not skipped")
		}
	}
	for _, ip := range []string{"127.0.0.1", "192.168.1.2", "100.64.1.2", "fd00::1", "169.254.169.254", "::ffff:10.1.1.1"} {
		blocked.lookup = func(context.Context, string, string) ([]netip.Addr, error) {
			return []netip.Addr{netip.MustParseAddr("1.1.1.1"), netip.MustParseAddr(ip)}, nil
		}
		if _, err := blocked.saveBookmark(t.Context(), token, "https://example.org/"); err != errInstapaperSkipped {
			t.Error("non-public DNS result not skipped")
		}
	}
}

func TestInstapaperRelay(t *testing.T) {
	token := rand.Text()
	const article = "https://example.org/story"
	resolve := func(_ context.Context, network, host string) ([]netip.Addr, error) {
		if network != "ip" || host != "example.org" {
			t.Fatal("wrong publisher lookup")
		}
		return []netip.Addr{netip.MustParseAddr("1.1.1.1")}, nil
	}
	for _, tc := range []struct {
		code int
		want error
	}{{200, nil}, {201, nil}, {307, errInstapaperFailed}, {400, errInstapaperRejected}, {401, errInstapaperExpired}, {403, errInstapaperFailed}, {404, errInstapaperMissing}, {429, errInstapaperLimited}, {500, errInstapaperFailed}, {0, errInstapaperFailed}} {
		calls := 0
		tr := repositoryTransport(func(r *http.Request) (*http.Response, error) {
			calls++
			if calls != 1 || r.Method != "POST" || r.URL.String() != "https://www.instapaper.com/api/2/bookmarks" ||
				r.Header.Get("Authorization") != "Bearer "+token || r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Cookie") != "" {
				t.Fatal("unexpected request or followed redirect")
			}
			var posted map[string]string
			if json.NewDecoder(r.Body).Decode(&posted) != nil || len(posted) != 1 || posted["url"] != article {
				t.Fatal("must send only the public URL")
			}
			if tc.code == 0 {
				return nil, errors.New("offline")
			}
			return &http.Response{StatusCode: tc.code, Header: http.Header{"Location": {"https://example.org/redirect"}}, Body: io.NopCloser(strings.NewReader(`{"id":123,"archived":false}`))}, nil
		})
		if b, got := (instapaperRelay{resolve, tr}).saveBookmark(t.Context(), token, article+"?utm_source=feed#private"); got != tc.want || calls != 1 || got == nil && b.ID != 123 {
			t.Errorf("HTTP %d: got %v with %d attempts, want %v once", tc.code, got, calls, tc.want)
		}
	}
}

// This test uses its own empty database. Both DNS and HTTP are in-memory fakes.
func TestInstapaperPostgreSQL(t *testing.T) {
	if os.Getenv("RSSPARROW_TEST_INSTAPAPER") != "yes" {
		t.Skip("requires a fresh disposable PostgreSQL database")
	}
	ctx := t.Context()
	db, err := store.Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var fresh bool
	if err := db.QueryRowContext(ctx, "SELECT to_regclass('users') IS NULL AND to_regclass('schema_versions') IS NULL").Scan(&fresh); err != nil || !fresh {
		t.Fatalf("requires a fresh database: %v", err)
	}
	if err := store.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}

	add := func(login string) (actor, int64) {
		t.Helper()
		var a actor
		var story int64
		err := db.QueryRowContext(ctx, `WITH u AS (
 INSERT INTO users(login,verifier,role) VALUES($1,''::bytea,'User') RETURNING id),
 f AS (INSERT INTO feeds(owner,url,title) SELECT id,'https://example.org/feed','News' FROM u RETURNING owner,id),
 a AS (INSERT INTO articles(owner,feed,uid,title,url,content,published)
 SELECT owner,id,uuid_send(gen_random_uuid()),'Title','https://example.org/post','Body',0 FROM f RETURNING id)
 SELECT u.id,a.id FROM u,a`, login).Scan(&a.ID, &story)
		if err != nil {
			t.Fatal(err)
		}
		return a, story
	}
	owner, story := add("selected")
	other, otherStory := add("other")
	key := make([]byte, 32)
	rand.Read(key)
	file := t.TempDir() + "/key"
	if err := os.WriteFile(file, key, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("RSSPARROW_APP_ENCRYPTION_KEY_FILE", file)

	checkInstapaperImport(t, db)
	tokens := map[int64]string{owner.ID: rand.Text(), other.ID: rand.Text()}
	expectedOwner := owner.ID
	gets, posts, moves := 0, 0, 0
	status := 200
	var onSend func()
	// The provider's change log can be empty even with an existing library.
	// Only explicit section requests expose these three initial bookmarks.
	snapshot := map[string]instapaperBookmark{
		"home":    {ID: 7, URL: "https://example.org/from-instapaper", Title: "An imported story", Time: 1720000000},
		"archive": {ID: 8, URL: "https://example.org/in-archive", Title: "In archive", Archived: true},
		"folder":  {ID: 9, URL: "https://example.org/in-folder", Title: "In a folder", FolderID: 11},
	}
	sections := map[string]int{}
	deltaOnly := false
	results := []instapaperBookmark{}
	deletes := []int64{}
	s := &Server{db: db, instapaper: instapaperRelay{
		lookup: func(context.Context, string, string) ([]netip.Addr, error) {
			return []netip.Addr{netip.MustParseAddr("1.1.1.1")}, nil
		},
		transport: repositoryTransport(func(r *http.Request) (*http.Response, error) {
			if r.Header.Get("Authorization") != "Bearer "+tokens[expectedOwner] {
				t.Fatal("wrong personal grant")
			}
			response := func(data any) *http.Response {
				body, _ := json.Marshal(data)
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(string(body)))}
			}
			if r.Method == "GET" {
				q := r.URL.Query()
				if r.URL.Path == "/api/2/folders" {
					if deltaOnly {
						t.Fatal("folder list reloaded on a delta poll")
					}
					sections["folders"]++
					return response(map[string]any{"folders": []map[string]int{{"id": 11}}}), nil
				}
				if r.URL.Path != "/api/2/bookmarks" {
					t.Fatal("unexpected provider endpoint")
				}
				if section := q.Get("section"); section != "" {
					if deltaOnly || q.Has("since") {
						t.Fatal("section request during a delta poll")
					}
					item, known := snapshot[section]
					if !known || section == "folder" && q.Get("folder_id") != "11" {
						t.Fatal("unexpected bookmark section or folder")
					}
					sections[section]++
					if expectedOwner != owner.ID {
						return response(instapaperPage{Bookmarks: []instapaperBookmark{}}), nil
					}
					return response(instapaperPage{Bookmarks: []instapaperBookmark{item}, Total: 1}), nil
				}
				gets++
				if since, err := strconv.ParseInt(q.Get("since"), 10, 64); err != nil || since <= 1 || q.Has("section") || q.Has("folder_id") {
					t.Fatal("expected a timestamp-based change request")
				}
				return response(instapaperPage{Bookmarks: results, DeletedIDs: deletes}), nil
			}
			var p map[string]string
			if e := json.NewDecoder(r.Body).Decode(&p); e != nil {
				t.Fatal(e)
			}
			if strings.HasSuffix(r.URL.Path, "/move") {
				moves++
				if p["section"] != "archive" && p["section"] != "home" {
					t.Fatal("unexpected target")
				}
				return response(instapaperBookmark{ID: 91, Archived: p["section"] == "archive"}), nil
			}
			if p["url"] != "https://example.org/post?id=123" || len(p) != 1 {
				t.Fatal("wrong URL or excess data sent")
			}
			posts++
			if onSend != nil {
				f := onSend
				onSend = nil
				f()
			}
			return response(instapaperBookmark{ID: 91, URL: p["url"]}), nil
		}),
	}}
	exec := func(q string, args ...any) {
		t.Helper()
		if _, e := db.ExecContext(ctx, q, args...); e != nil {
			t.Fatal(e)
		}
	}
	nrows := func(q string, n int, args ...any) {
		t.Helper()
		var got int
		if err := db.QueryRowContext(ctx, q, args...).Scan(&got); err != nil || got != n {
			t.Fatalf("%v: got %d expected %d: %s", err, got, n, q)
		}
	}
	exec("UPDATE articles SET url='https://example.org/post?id=123&utm_source=rss' WHERE id IN ($1,$2)", story, otherStory)
	fileStory := func(a actor, id int64, action, expected string, wantCount int) string {
		t.Helper()
		req := httptest.NewRequest("POST", "/api/v1/articles/1/organize", strings.NewReader(action))
		req.SetPathValue("id", strconv.FormatInt(id, 10))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		if err := s.fileArticle(rec, req, a); err != nil {
			t.Fatal(err)
		}
		var res struct {
			Instapaper, Undo string
			Count            int
		}
		if json.Unmarshal(rec.Body.Bytes(), &res) != nil || res.Instapaper != expected || res.Count != wantCount || (res.Undo != "") != (wantCount == 1) {
			t.Fatalf("filing: %s expected %s count %d", rec.Body.String(), expected, wantCount)
		}
		return res.Undo
	}
	run := func(want error) {
		t.Helper()
		ok, e := s.syncNextInstapaper(ctx)
		if !ok || !errors.Is(e, want) {
			t.Fatalf("expected run %v, got %v, %v", want, ok, e)
		}
	}
	manual := func(include bool) error {
		req := httptest.NewRequest("POST", "/api/v1/instapaper/sync", strings.NewReader(`{"includeLocal":`+strconv.FormatBool(include)+`}`))
		req.Header.Set("Content-Type", "application/json")
		return s.requestInstapaperSync(httptest.NewRecorder(), req, actor{ID: expectedOwner})
	}
	const save = `{"action":"later"}`
	const restore = `{"action":"restore"}`
	const reminder = `{"action":"snooze","local":"2099-01-03T09:00","zone":"UTC"}`
	fileStory(owner, story, `{"action":"later","instapaper":true}`, "", 1)
	fileStory(owner, story, restore, "", 1)
	if err := s.setInstapaperApp(ctx, rand.Text(), rand.Text()); err != nil {
		t.Fatal(err)
	}
	app, err := s.instapaperApp(ctx)
	if err != nil {
		t.Fatal(err)
	}
	link := func(a actor) {
		t.Helper()
		tx, e := db.BeginTx(ctx, nil)
		if e != nil {
			t.Fatal(e)
		}
		defer tx.Rollback()
		if err = writeInstapaperLink(ctx, tx, a.ID, instapaperLink{ID: a.ID + 100, Username: "user" + strconv.FormatInt(a.ID, 10), Token: tokens[a.ID], Revision: app.Revision}); err != nil {
			t.Fatal(err)
		}
		if err = tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	link(owner)
	fileStory(other, otherStory, save, "", 1)
	fileStory(other, story, save, "", 0)
	run(nil)
	if gets != 1 || sections["home"] != 1 || sections["archive"] != 1 || sections["folder"] != 1 || sections["folders"] != 1 {
		t.Fatalf("incomplete initial snapshot: %v, deltas: %d", sections, gets)
	}
	deltaOnly = true
	nrows("SELECT count(*) FROM instapaper_items WHERE owner=$1 AND bookmark IN (7,8,9)", 3, owner.ID)
	nrows("SELECT count(*) FROM articles WHERE owner=$1 AND wake_at IS NOT NULL", 2, owner.ID)
	nrows("SELECT count(*) FROM articles WHERE owner=$1 AND archived", 1, owner.ID)
	nrows("SELECT count(*) FROM articles WHERE owner=$1", 1, other.ID)
	if ok, e := s.syncNextInstapaper(ctx); ok || e != nil {
		t.Fatalf("early poll: %v", e)
	}
	fileStory(owner, story, save, "queued", 1)
	fileStory(owner, story, save, "", 0)
	fileStory(owner, story, reminder, "", 1)
	if posts != 0 {
		t.Fatal("synchronous export")
	}
	run(nil)
	if posts != 1 || moves != 0 || gets != 2 {
		t.Fatal("outbound save not sent once")
	}
	nrows("SELECT count(*) FROM articles WHERE owner=$1", 4, owner.ID)
	nrows("SELECT count(*) FROM instapaper_items WHERE owner=$1 AND bookmark=91 AND command=''", 1, owner.ID)
	fileStory(owner, story, restore, "", 1)
	run(nil)
	if moves != 1 {
		t.Fatal("missing remote archive")
	}
	undo := fileStory(owner, story, save, "queued", 1)
	run(nil)
	if moves != 2 {
		t.Fatal("missing remote restore")
	}
	req := httptest.NewRequest("POST", "/api/v1/articles/undo", strings.NewReader(`{"operation":"`+undo+`"}`))
	req.Header.Set("Content-Type", "application/json")
	if err := s.undoReader(httptest.NewRecorder(), req, owner); err != nil {
		t.Fatal(err)
	}
	run(nil)
	if moves != 3 {
		t.Fatal("undo not reconciled")
	}
	results = []instapaperBookmark{snapshot["home"]}
	results[0].Archived = true
	if err := manual(false); err != nil {
		t.Fatal(err)
	}
	run(nil)
	nrows("SELECT count(*) FROM articles WHERE owner=$1 AND archived", 2, owner.ID)
	results[0].Archived = false
	deletes = []int64{8}
	if err := manual(false); err != nil {
		t.Fatal(err)
	}
	run(nil)
	nrows("SELECT count(*) FROM instapaper_items WHERE owner=$1 AND bookmark=8", 0, owner.ID)
	nrows("SELECT count(*) FROM articles WHERE owner=$1 AND wake_at IS NOT NULL", 2, owner.ID)
	results = []instapaperBookmark{}
	deletes = nil
	fileStory(owner, story, save, "queued", 1)
	status = 503
	run(errInstapaperFailed)
	nrows("SELECT count(*) FROM articles WHERE id=$1 AND wake_at IS NOT NULL", 1, story)
	if ok, e := s.syncNextInstapaper(ctx); ok || e != nil {
		t.Fatalf("hammered failed API: %v", e)
	}
	status = 429
	if err := manual(false); err != nil {
		t.Fatal(err)
	}
	run(errInstapaperLimited)
	if err := manual(false); err == nil {
		t.Fatal("rate limit bypass")
	}
	exec("UPDATE instapaper_sync SET retry_after=now()")
	status = 200
	run(nil)
	if posts != 1 || moves != 4 {
		t.Fatal("retry lost user intent")
	}
	progress, e := s.instapaperProgress(ctx, owner.ID)
	if e != nil || !strings.Contains(string(progress), "lastSuccess") || strings.Contains(string(progress), tokens[owner.ID]) {
		t.Fatalf("bad progress: %v", e)
	}
	previous, e := s.instapaperLink(ctx, owner.ID)
	if e != nil {
		t.Fatal(e)
	}
	status = 401
	if err := manual(false); err != nil {
		t.Fatal(err)
	}
	run(nil)
	if _, e := s.instapaperLink(ctx, owner.ID); !errors.Is(e, sql.ErrNoRows) {
		t.Fatal("expired link retained")
	}
	deltaOnly = false // Each fresh grant can start with another snapshot.
	tokens[owner.ID] = rand.Text()
	link(owner)
	if e = s.expireInstapaper(ctx, owner.ID, previous); e != nil {
		t.Fatal(e)
	}
	if current, e := s.instapaperLink(ctx, owner.ID); e != nil || current.Token != tokens[owner.ID] {
		t.Fatal("stale 401 disconnected replacement")
	}
	status = 200
	run(nil)
	expectedOwner = other.ID
	link(other)
	run(nil)
	if posts != 1 {
		t.Fatal("implicit local backfill")
	}
	if err := manual(true); err != nil {
		t.Fatal(err)
	}
	onSend = func() { fileStory(other, otherStory, restore, "", 1) }
	run(nil)
	if posts != 2 || moves != 5 {
		t.Fatal("save racing removal not reconciled")
	}
	exec("DELETE FROM instapaper_items WHERE owner=$1", other.ID)
	exec("UPDATE articles SET url='https://example.org/story?token=redacted' WHERE id=$1", otherStory)
	fileStory(other, otherStory, save, "queued", 1)
	run(nil)
	nrows("SELECT count(*) FROM instapaper_items WHERE owner=$1 AND command='skipped'", 1, other.ID)
	if posts != 2 || gets < 10 {
		t.Fatal("sensitive URL forwarded or missing sync")
	}
	checkMoveFeed(t, db, owner, other, story)
	exec("UPDATE articles SET archived=true,wake_at=NULL WHERE owner=$1 AND id=$2", other.ID, otherStory)
	exec("UPDATE instapaper_items SET bookmark=91,remote_archived=true,command='' WHERE owner=$1 AND article=$2", other.ID, otherStory)
	fileStory(other, otherStory, restore, "queued", 1)
	run(nil)
	if moves != 6 {
		t.Fatal("restore from the archive should restore a linked bookmark")
	}
	nrows("SELECT count(*) FROM articles WHERE owner=$1 AND NOT archived AND wake_at IS NOT NULL", 1, other.ID)
	// Unlink while a request is outstanding. A stale page may not write to the new account.
	stale, _ := s.instapaperLink(ctx, other.ID)
	exec("UPDATE instapaper_sync SET lease='expired' WHERE owner=$1", other.ID)
	link(other)
	if err := s.applyInstapaperPage(ctx, instapaperRun{owner: other.ID, lease: "expired", link: stale}, instapaperPage{Bookmarks: []instapaperBookmark{{ID: 55, URL: "https://example.org/stale"}}}); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("stale sync was not stopped")
	}
	nrows("SELECT count(*) FROM instapaper_items WHERE owner=$1", 0, other.ID)
}
