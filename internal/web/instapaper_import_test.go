package web

import (
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestInstapaperImportedMetadata(t *testing.T) {
	b := instapaperBookmark{ID: 61, URL: "https://example.org/a?id=123&utm_source=rss", Title: "<b>News</b>",
		Description: "One &amp; two\x00<script>bad()</script>", Author: "A", PubTime: 123, Time: 456}
	address, title, description, author, published := instapaperArticle(b)
	if address != "https://example.org/a?id=123" || title != "News" || description != "One & two" || author != "A" || published != 123 {
		t.Fatal("inconsistent imported article fields")
	}
	b.PubTime, b.Title, b.PrivateSource = 0, "", "email"
	address, title, _, _, published = instapaperArticle(b)
	if address != instapaperHost+"/read/61" || title != address || published != 456 {
		t.Fatal("missing or private bookmark should use its provider link")
	}
	b.PrivateSource, b.URL = "", "javascript:void(0)"
	if address, _, _, _, _ := instapaperArticle(b); address != instapaperHost+"/read/61" {
		t.Fatal("unsafe scheme in imported bookmark")
	}
}

// Run only in the disposable integration database. Exercise the exact catalog
// and reader handlers used by the browser, including their implicit joins.
func checkInstapaperImport(t *testing.T, db *sql.DB) {
	t.Helper()
	ctx := t.Context()
	var owner, existing int64
	if err := db.QueryRowContext(ctx, `WITH u AS (
 INSERT INTO users(login,verifier,role) VALUES('import-check',''::bytea,'User') RETURNING id),
 f AS (INSERT INTO feeds(owner,url,title) SELECT id,'https://example.org/feed','News' FROM u RETURNING owner,id)
 INSERT INTO articles(owner,feed,uid,title,url,content,published,starred,wake_at,wake_unread)
 SELECT owner,id,decode(repeat('00',32),'hex'),'Original','https://example.org/a','Full content',11,true,now()+interval '1 month',true FROM f RETURNING owner,id`).Scan(&owner, &existing); err != nil {
		t.Fatal(err)
	}
	defer db.ExecContext(ctx, "DELETE FROM users WHERE id=$1", owner)
	if _, err := db.ExecContext(ctx, `INSERT INTO integrations(owner,name,scope,expires) VALUES($1,'legacy','webhook',now()+interval '1 hour')`, owner); err != nil {
		t.Fatal(err)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	add := func(id int64, path string, archived bool) int64 {
		t.Helper()
		article, err := importInstapaperArticle(ctx, tx, owner, instapaperBookmark{
			ID: id, URL: "https://example.org/" + path, Title: "Remote", Time: 42,
		}, archived)
		if err != nil || article <= 0 {
			t.Fatalf("import %d: %v", id, err)
		}
		return article
	}
	if add(87, "a?utm_source=news", true) != existing {
		t.Fatal("failed to reuse a scheduled article")
	}
	if add(88, "b", false) != add(88, "b", false) {
		t.Fatal("import replay duplicated a bookmark")
	}
	add(89, "c", true)
	// Newer rows can have older publication dates or identical timestamps.
	add(90, "d", false)
	add(91, "e", true)
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	var ok bool
	err = db.QueryRowContext(ctx, `SELECT
 (SELECT count(*)=1 FROM feed_subscriptions WHERE owner=$1)
 AND (SELECT count(*)=1 FROM feeds WHERE owner=$1 AND url=$3 AND paused)
 AND (SELECT count(*)=5 FROM articles WHERE owner=$1)
 AND (SELECT isfinite(wake_at) AND wake_unread AND starred AND NOT archived AND content='Full content' FROM articles WHERE owner=$1 AND id=$2)
 AND NOT EXISTS (SELECT FROM hook_queue q JOIN articles a ON a.id=q.article WHERE a.owner=$1)`,
		owner, existing, instapaperSourceURL).Scan(&ok)
	if err != nil || !ok {
		t.Fatalf("import changed local state, leaked to hooks or created subscriptions: %v", err)
	}
	s := Server{db: db}
	get := func(path string, handler endpoint) string {
		t.Helper()
		rec := httptest.NewRecorder()
		if err := handler(rec, httptest.NewRequest("GET", "/api/v1/"+path, nil), actor{ID: owner}); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		return rec.Body.String()
	}
	catalog := get("catalog", s.catalog)
	if strings.Contains(catalog, instapaperSourceURL) || !strings.Contains(catalog, `"is_virtual":true`) || !strings.Contains(catalog, "Instapaper") {
		t.Fatal("missing virtual source for reader")
	}
	for view, want := range map[string]int{"later": 3, "archive": 2} {
		query := "articles?group=smart&cluster=1&limit=1&view=" + view
		var prevID, prevPublished int64
		path := query
		for i := 0; i < want; i++ {
			var page struct {
				Items []struct {
					ID, Published int64
					Source        string
				}
				Before int64
			}
			if err := json.Unmarshal([]byte(get(path, s.articles)), &page); err != nil || len(page.Items) != 1 {
				t.Fatalf("missing page %d in %s: %v", i, view, err)
			}
			row := page.Items[0]
			if i == 0 && row.Source != "Instapaper" || i > 0 && (prevPublished < row.Published || prevPublished == row.Published && prevID <= row.ID) {
				t.Fatalf("wrong source or publication order in %s", view)
			}
			if (page.Before != 0) != (i+1 < want) {
				t.Fatalf("unexpected cursor in %s", view)
			}
			prevID, prevPublished = row.ID, row.Published
			path = query + "&before=" + strconv.FormatInt(page.Before, 10)
		}
	}
	portable := get("portable", s.portable)
	if strings.Contains(portable, instapaperSourceURL) || !strings.Contains(portable, `"source":"instapaper"`) {
		t.Fatal("invalid portable source")
	}
	var receiver actor
	if err := db.QueryRowContext(ctx, `INSERT INTO users(login,verifier,role) VALUES('import-copy',''::bytea,'User') RETURNING id`).Scan(&receiver.ID); err != nil {
		t.Fatal(err)
	}
	defer db.ExecContext(ctx, "DELETE FROM users WHERE id=$1", receiver.ID)
	r := httptest.NewRequest("POST", "/api/v1/portable", strings.NewReader(portable))
	r.Header.Set("Content-Type", "application/json")
	if err := s.portable(httptest.NewRecorder(), r, receiver); err != nil {
		t.Fatalf("portable restore: %v", err)
	}
	if err := db.QueryRowContext(ctx, `SELECT count(*)=4 FROM articles a JOIN feeds f ON a.feed=f.id WHERE a.owner=$1 AND f.url=$2 AND f.paused`, receiver.ID, instapaperSourceURL).Scan(&ok); err != nil || !ok {
		t.Fatalf("missing imported source after portable restore: %v", err)
	}
	if strings.Contains(get("opml", s.opml), "instapaper.invalid") || strings.Contains(get("articles", s.articles), "Instapaper") {
		t.Fatal("import leaked into OPML or inbox")
	}
}
