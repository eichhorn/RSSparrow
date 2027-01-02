package web

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"golang.org/x/crypto/bcrypt"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/eichhorn/rssparrow/internal/feeds"
	"github.com/eichhorn/rssparrow/internal/store"
)

func TestPostgreSQL(t *testing.T) {
	if os.Getenv("RSSPARROW_TEST_DB") != "yes" {
		t.Skip("requires disposable PostgreSQL")
	}
	ctx := context.Background()
	db, err := store.Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for range 2 {
		if err := store.Migrate(ctx, db); err != nil {
			t.Fatal(err)
		}
	}
	defer checkReadingPolicies(t, db)
	origin := "https://reader.example.org"
	app, err := newServer(db, origin, func(_ context.Context, raw string) (string, feeds.Result, error) {
		if raw == "https://example.org/multiple" {
			return "", feeds.Result{}, &feeds.Choices{Items: []feeds.Choice{{URL: "https://example.org/news", Count: 2}, {URL: "https://example.org/feed", Count: 1}}}
		}
		if raw != "https://example.org/news" {
			return "", feeds.Result{}, feeds.ErrNoFeed
		}
		title, items, e := feeds.Parse([]byte("<rss><channel><title>News</title><item><guid>a</guid><title>Alpine</title><description>Mountains</description></item></channel></rss>"), raw)
		return raw, feeds.Result{Title: title, Articles: items}, e
	})
	if err != nil {
		t.Fatal(err)
	}
	var password [24]byte
	if _, err = rand.Read(password[:]); err != nil {
		t.Fatal(err)
	}
	secret := hex.EncodeToString(password[:])
	var cookie *http.Cookie
	call := func(method, path, data string, status int) string {
		t.Helper()
		req := httptest.NewRequest(method, origin+"/api/v1/"+path, strings.NewReader(data))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", origin)
		if cookie != nil {
			req.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		if rec.Code != status {
			t.Fatalf("%s %s: %d %s", method, path, rec.Code, rec.Body.String())
		}
		if cookies := rec.Result().Cookies(); len(cookies) > 0 {
			cookie = cookies[0]
		}
		return rec.Body.String()
	}
	login := func(name, role string) {
		t.Helper()
		if err := AddUser(ctx, db, name, role, []byte(secret)); err != nil {
			t.Fatal(err)
		}
		getHash := func() string {
			var h []byte
			if e := db.QueryRow("SELECT verifier FROM users WHERE login=$1", name).Scan(&h); e != nil {
				t.Fatal(e)
			}
			return string(h)
		}
		before := getHash()
		if !strings.HasPrefix(before, passwordProfile) {
			t.Fatal("new account hash")
		}
		pw := secret
		if name == "first" {
			pw = secret[:14]
			old, e := bcrypt.GenerateFromPassword([]byte(pw), 12)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = db.Exec("UPDATE users SET verifier=$1 WHERE login=$2", old, name); e != nil {
				t.Fatal(e)
			}
			wrong, _ := json.Marshal(map[string]string{"login": name, "password": secret})
			call("POST", "login", string(wrong), 401)
			if getHash() != string(old) {
				t.Fatal("failed login changed verifier")
			}
		}
		body, _ := json.Marshal(map[string]string{"login": name, "password": pw})
		call("POST", "login", string(body), 200)
		after := getHash()
		if !strings.HasPrefix(after, passwordProfile) || !matchesPassword([]byte(after), pw) || (name != "first" && before != after) {
			t.Fatal("login migration")
		}
		if name == "first" {
			call("POST", "login", string(body), 200)
			if getHash() != after {
				t.Fatal("repeat migration")
			}
		}

	}
	call("GET", "me", "", 401)
	login("first", "Admin")
	call("GET", "admin/users", "", 200)
	t.Setenv("RSSPARROW_SMTP_HOST", "")
	keyPath := t.TempDir() + "/app_encryption_key"
	if err := os.WriteFile(keyPath, []byte(secret[:32]), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("RSSPARROW_APP_ENCRYPTION_KEY_FILE", keyPath)
	call("GET", "admin/mail", "", 200)
	conf, _ := json.Marshal(mailConfig{Host: "relay.invalid", Mode: "tls", Port: 465, User: "sender", Password: secret, From: "test@example.invalid"})
	call("PATCH", "admin/mail", string(conf), 200)
	if strings.Contains(call("GET", "admin/mail", "", 200), secret) {
		t.Fatal("smtp password exposed")
	}
	call("POST", "articles/1/mail", `{}`, 503)
	if !strings.Contains(call("GET", "mail", "", 200), "mail_disabled") {
		t.Fatal("disabled status")
	}
	call("PATCH", "mail", `{"personal":true,"signature":"Example"}`, 200)
	if !strings.Contains(call("GET", "mail", "", 200), "Example") {
		t.Fatal("mail preferences")
	}
	call("GET", "newsletter-inbox", "", 200)
	box, _ := json.Marshal(inboxConfig{Host: "mail.invalid", User: "reader", Password: secret, Folder: "News", Port: 993})
	call("PATCH", "admin/inboxes/1", string(box), 200)
	if strings.Contains(call("GET", "admin/inboxes/1", "", 200), secret) {
		t.Fatal("mailbox secret exposed")
	}
	call("POST", "admin/inboxes/1/sync", "{}", 409)
	if _, err := db.Exec("DELETE FROM inboxes WHERE owner=1"); err != nil {
		t.Fatal(err)
	}
	// The browser suite reuses this disposable database with its own Docker key.
	if _, err := db.ExecContext(ctx, "UPDATE settings SET mail_config=NULL WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	before := call("GET", "catalog", "", 200)
	choices := call("PATCH", "catalog", `{"revision":0,"items":[{"url":"https://example.org/multiple"}]}`, 422)
	if !strings.Contains(choices, "choose_feed") || !strings.Contains(choices, "https://example.org/feed") || before != call("GET", "catalog", "", 200) {
		t.Fatal(choices)
	}
	call("POST", "feeds", `{"url":"https://example.org/bad"}`, 422)
	call("PATCH", "catalog", `{"revision":0,"items":[{"url":"https://example.org/bad"}]}`, 422)
	if strings.Contains(call("GET", "catalog", "", 200), "bad") {
		t.Fatal("invalid subscription persisted")
	}
	call("POST", "feeds", `{"url":"https://example.org/news","folders":["A","B"]}`, 200)
	for _, path := range []string{"classifiers", "timeline"} {
		call("GET", path, "", 404)
	}
	call("GET", "articles?view=label&label=old", "", 400)
	call("GET", "articles?q=label:old", "", 422)
	call("GET", "sessions", "", 200)
	call("GET", "admin/access", "", 200)
	if !strings.Contains(call("POST", "offline/1", `{"owner":1,"before":[true,true],"after":[true,false]}`, 200), "false") {
		t.Fatal("offline conflict")
	}
	call("POST", "offline/1", `{"owner":2,"before":[false,false],"after":[true,true]}`, 400)
	call("GET", "offline?owner=2&days=7&limit=1", "", 400)
	call("GET", "offline?owner=1&days=7&limit=1001", "", 400)
	call("GET", "offline?owner=1&days=7&limit=500&full=1&stars=1", "", 200)
	call("GET", "offline?owner=1&ids=1,bad", "", 400)
	if !strings.Contains(call("GET", "offline?owner=1&ids=1", "", 200), `"1":`) {
		t.Fatal("missing offline article")
	}
	checkMailHistory(t, db, call)
	checkPush55(t, db, call)
	checkAI38(t, db, call)
	checkConcurrent65(t, app, origin, cookie)
	call("PUT", "feeds/1/access", `{"mode":"subscriber","url":"https://other.invalid/rss"}`, 422)
	call("PUT", "feeds/1/access", `{"mode":"hide"}`, 200)
	if _, err = db.Exec("UPDATE articles SET access_state='premium' WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(call("GET", "articles", "", 200), "Alpine") {
		t.Fatal("paid item visible")
	}
	call("POST", "articles/read?through=1", "", 200)
	call("PUT", "feeds/1/access", `{"mode":"all"}`, 200)
	var wasRead bool
	if err = db.QueryRow("UPDATE articles SET access_state='unknown' WHERE id=1 RETURNING is_read").Scan(&wasRead); err != nil || wasRead {
		t.Fatal("hidden item changed", err)
	}
	checkReader(t, db, app, call, true)
	if !strings.Contains(call("GET", "articles", "", 200), "Alpine") {
		t.Fatal("missing initial articles")
	}
	if _, err = db.Exec("UPDATE feeds SET due=now()"); err != nil {
		t.Fatal(err)
	}
	job, err := store.Claim(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.Claim(ctx, db); err == nil {
		t.Fatal("lease claimed twice")
	}
	title, items, err := feeds.Parse([]byte(`<rss><channel><title>News</title><item><guid>a</guid><title>Alpine</title><description>Mountains</description></item></channel></rss>`), job.URL)
	if err != nil || len(items) != 1 {
		t.Fatal("parse", err)
	}
	result := feeds.Result{Title: title, Articles: items}
	call("PUT", "feeds/1/health", `{"paused":true}`, 200)
	if err = store.Complete(ctx, db, job, feeds.Result{Measure: feeds.Measurement{Status: 410, Millis: 12, Issue: "http"}}, true); err != nil {
		t.Fatal(err)
	}
	if _, e := store.Claim(ctx, db); e == nil {
		t.Fatal("paused job claimed")
	}
	if !strings.Contains(call("GET", "feeds/1/health?days=90", "", 200), "paused") {
		t.Fatal("missing pause")
	}
	call("PUT", "feeds/1/health", `{"paused":false,"adaptive":true,"alerts":true}`, 200)
	job, err = store.Claim(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if err = store.Complete(ctx, db, job, feeds.Result{Measure: feeds.Measurement{Status: 410, Millis: 12, Issue: "http"}}, true); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(call("GET", "health/feeds", "", 200), "gone") {
		t.Fatal("HTTP 410 not detected")
	}
	if !strings.Contains(call("GET", "feeds/1/health?days=1", "", 200), "http 410") {
		t.Fatal("missing failure")
	}
	call("GET", "feeds/1/health?days=15", "", 400)
	if _, err = db.Exec("UPDATE feeds SET due=now()"); err != nil {
		t.Fatal(err)
	}
	job, err = store.Claim(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	result.Measure = feeds.Measurement{Status: 200, Millis: 80, Kind: "RSS", Encoding: "UTF-8"}
	if err = store.Complete(ctx, db, job, result, false); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(call("GET", "feeds", "", 200), "News") {
		t.Fatal("catalog")
	}
	if !strings.Contains(call("GET", "articles?folder=A&q=Mountains", "", 200), "Alpine") {
		t.Fatal("search")
	}
	advanced := `folder:A (title:Alpine OR body:sea) -beta is:unread reading-time:<5 after:1970-01-01`
	if !strings.Contains(call("GET", "articles?q="+url.QueryEscape(advanced), "", 200), "Alpine") {
		t.Fatal("advanced search")
	}
	call("GET", "articles?q=is:unknown", "", 422)
	draft := `{"revision":0,"items":[{"name":"Travel","query":"` + advanced + `","icon":"search"},{"name":"Other","query":"-Alpine","icon":"star"},{"name":"Smart","query":"Docker last week","mode":"hybrid","minimum":0.43,"natural":true}]}`
	call("PUT", "searches", draft, 200)
	call("PUT", "searches", draft, 409)
	if got := call("GET", "searches", "", 200); !strings.Contains(got, `"unread":[1,0,0]`) || !strings.Contains(got, `"mode":"hybrid"`) {
		t.Fatal(got)
	}
	if _, err = db.Exec("UPDATE articles SET url='https://news.example.org/story' WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("UPDATE users SET cache_all=NULL; UPDATE feeds SET precache=false; UPDATE articles SET is_read=false,archived=false WHERE id=1; UPDATE feeds SET precache=true WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	loader := func(_ context.Context, feed, address, mode string) (feeds.Extract, string) {
		if address != "https://news.example.org/story" || mode != "off" {
			t.Fatal("unexpected preload source")
		}
		return feeds.Extract{HTML: "<p>Cached body</p>"}, ""
	}
	if err = store.CacheOne(ctx, db, loader); err != nil {
		t.Fatal(err)
	}
	if got := call("POST", "articles/1/fulltext", "", 200); !strings.Contains(got, "Cached body") || !strings.Contains(got, "cached") {
		t.Fatal(got)
	}
	if !strings.Contains(call("GET", "feeds/1/health", "", 200), "ready") {
		t.Fatal("no cache diagnostics")
	}
	if _, _, ok := store.Cached(ctx, db, 99999, 1, "off"); ok {
		t.Fatal("cache crossed owner boundary")
	}
	if _, err = db.Exec("UPDATE feeds SET precache=false WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	var cacheRows int
	if err = db.QueryRow("SELECT count(*) FROM article_extracts").Scan(&cacheRows); err != nil || cacheRows != 0 {
		t.Fatal("cache not cleared", err)
	}
	call("POST", "articles/1/fulltext?probe=1", `{"host":"foreign.invalid","values":{"cookie_consent":"test"}}`, 400)
	call("POST", "articles/1/fulltext?probe=1", `{"host":"news.example.org","values":{"session":"test"}}`, 422)
	checkConsentPreview(t, call)
	call("POST", "feeds/1/consent", `{"host":"elsewhere.invalid","days":7,"values":{"cookie_consent":"test"}}`, 400)
	call("POST", "feeds/1/consent", `{"host":"news.example.org","days":7,"values":{"session":"test"}}`, 422)
	call("POST", "feeds/1/consent", `{"host":"news.example.org","days":-1,"values":{"cookie_consent":"test"}}`, 400)
	call("POST", "feeds/1/consent", `{"host":"news.example.org","days":91,"values":{"cookie_consent":"test"}}`, 400)
	var consentState struct {
		Active, Configured bool
		Until              int64
	}
	for _, body := range []string{
		`{"host":"news.example.org","values":{"cookie_consent":"choice"}}`,
		`{"host":"news.example.org","days":0,"values":{"cookie_consent":"choice"}}`,
	} {
		call("POST", "feeds/1/consent", body, 200)
		consentState.Until = -1
		status := call("GET", "feeds/1/consent", "", 200)
		if json.Unmarshal([]byte(status), &consentState) != nil || !consentState.Active || !consentState.Configured || consentState.Until != 0 {
			t.Fatal("missing unlimited preference status")
		}
	}
	// Polling must preserve an encrypted preference with a NULL deadline.
	if _, err = db.Exec("UPDATE feeds SET due=now() WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	job, err = store.Claim(ctx, db)
	if err != nil || job.ID != 1 {
		t.Fatal("claim for unlimited preference", err)
	}
	if err = store.Complete(ctx, db, job, feeds.Result{Title: result.Title, Measure: result.Measure}, false); err != nil {
		t.Fatal(err)
	}
	if json.Unmarshal([]byte(call("GET", "feeds/1/consent", "", 200)), &consentState) != nil || !consentState.Active || consentState.Until != 0 {
		t.Fatal("worker removed an unlimited preference")
	}
	savePreference := func() {
		call("POST", "feeds/1/consent", `{"host":"news.example.org","days":7,"values":{"cookie_consent":"test-preference"}}`, 200)
	}
	savePreference()
	status := call("GET", "feeds/1/consent", "", 200)
	if json.Unmarshal([]byte(status), &consentState) != nil || !consentState.Active || consentState.Until <= 0 || strings.Contains(status, "test-preference") {
		t.Fatal("consent status")
	}
	var encrypted []byte
	if e := db.QueryRow("SELECT consent_data FROM feeds WHERE id=1").Scan(&encrypted); e != nil || len(encrypted) == 0 || bytes.Contains(encrypted, []byte("test-preference")) {
		t.Fatal("missing encryption")
	}
	call("DELETE", "feeds/1/consent", "", 200)
	if json.Unmarshal([]byte(call("GET", "feeds/1/consent", "", 200)), &consentState) != nil || consentState.Active || consentState.Configured {
		t.Fatal("consent removal")
	}
	savePreference()
	call("POST", "articles/1/activity", `{"seconds":31}`, 400)
	call("POST", "articles/1/activity", `{"seconds":10}`, 200)
	call("POST", "articles/1/activity", `{"seconds":5}`, 200)
	call("GET", "insights?zone=invalid-zone", "", 400)
	var stats struct {
		Days []struct {
			Seconds int
			Reads   int
		}
		Sources []struct{ N int }
	}
	if err := json.Unmarshal([]byte(call("GET", "insights?zone=Europe%2FBerlin", "", 200)), &stats); err != nil {
		t.Fatal(err)
	}
	seconds := 0
	for _, day := range stats.Days {
		seconds += day.Seconds
	}
	if seconds != 15 || len(stats.Sources) != 1 || stats.Sources[0].N != 1 {
		t.Fatalf("unexpected activity: %+v", stats)
	}
	operation := func(raw string) string {
		t.Helper()
		var x struct{ Undo string }
		if json.Unmarshal([]byte(raw), &x) != nil || x.Undo == "" {
			t.Fatal("missing undo handle")
		}
		b, _ := json.Marshal(map[string]string{"operation": x.Undo})
		return string(b)
	}
	restore := func(op string, want int) {
		t.Helper()
		var x struct{ Count int }
		if json.Unmarshal([]byte(call("POST", "articles/undo", op, 200)), &x) != nil || x.Count != want {
			t.Fatal("wrong restore count", x.Count)
		}
	}
	call("PATCH", "articles/1/position", `{"Fraction":4200}`, 200)
	call("PATCH", "articles/1/position", `{"Fraction":9600}`, 409)
	call("PATCH", "articles/1/position", `{"Fraction":10001,"Revision":1}`, 400)
	call("PATCH", "articles/1/position", `{"Full":true,"Fraction":1200}`, 200)
	detail := call("GET", "articles/1", "", 200)
	if !strings.Contains(detail, "4200") || !strings.Contains(detail, "1200") {
		t.Fatal("independent positions")
	}
	call("PATCH", "articles/1", `{"is_read":false,"starred":false}`, 200)
	batch := operation(call("POST", "articles/read?through=1", "", 200))
	restore(batch, 1)
	restore(batch, 0)
	firstRead := operation(call("PATCH", "articles/1", `{"is_read":true}`, 200))
	firstStar := operation(call("PATCH", "articles/1", `{"starred":true}`, 200))
	restore(firstStar, 1)
	call("PATCH", "articles/1", `{"is_read":false}`, 200)
	restore(firstRead, 0)
	privateUndo := operation(call("PATCH", "articles/1", `{"is_read":true,"starred":true}`, 200))
	call("GET", "articles/1", "", 200)
	if _, err = db.Exec("UPDATE feeds SET consent_until=now()-interval '1 minute' WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	if json.Unmarshal([]byte(call("GET", "feeds/1/consent", "", 200)), &consentState) != nil || consentState.Active {
		t.Fatal("expired preference")
	}
	if _, err = db.Exec("UPDATE articles SET url='' WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	call("POST", "articles/1/fulltext", "", 422)
	if _, err = db.Exec("UPDATE feeds SET due=now()"); err != nil {
		t.Fatal(err)
	}
	job, err = store.Claim(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if err = store.Complete(ctx, db, job, result, false); err != nil {
		t.Fatal(err)
	}
	if json.Unmarshal([]byte(call("GET", "feeds/1/consent", "", 200)), &consentState) != nil || consentState.Configured {
		t.Fatal("worker retained an expired preference")
	}
	if !strings.Contains(call("GET", "articles?view=starred", "", 200), "Alpine") {
		t.Fatal("state lost")
	}
	data := call("GET", "opml", "", 200)
	if strings.Count(data, "xmlUrl=") != 2 {
		t.Fatal("missing membership")
	}
	call("POST", "opml", data, 200)
	call("PATCH", "me", `{"theme":"black","lang":"en"}`, 200)
	// New instances must agree on the radio selection, app mark and browser icon.
	defaultArt, err := assets.ReadFile("static/singing-color.svg")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(call("GET", "me", "", 200), `"singing-color"`) ||
		call("GET", "icon/app", "", 200) != string(defaultArt) ||
		call("GET", "icon/tab", "", 200) != string(defaultArt) {
		t.Fatal("Classic Sparrow must be the default for a fresh installation")
	}
	var dataImage bytes.Buffer
	if err = png.Encode(&dataImage, image.NewRGBA(image.Rect(0, 0, 32, 32))); err != nil {
		t.Fatal(err)
	}
	call("PATCH", "admin/branding", `{"title":"Test","interval":900,"app":"`+base64.StdEncoding.EncodeToString(dataImage.Bytes())+`"}`, 200)
	call("PATCH", "admin/branding", `{"title":"Test","interval":900,"preset":"other"}`, 400)
	for _, name := range []string{"singing", "pane", "rss", "classic"} {
		call("PATCH", "admin/branding", `{"title":"Test","interval":900,"preset":"`+name+`"}`, 200)
		want, err := assets.ReadFile("static/" + name + ".svg")
		if err != nil {
			t.Fatal(err)
		}
		if got := call("GET", "icon/app", "", 200); got != string(want) || call("GET", "icon/tab", "", 200) != got || call("GET", "icon/app?theme=black", "", 200) == got {
			t.Fatal("wrong preset", name)
		}
	}
	call("PATCH", "admin/branding", `{"title":"Test","interval":900,"fav":"`+base64.StdEncoding.EncodeToString(dataImage.Bytes())+`"}`, 200)
	if call("GET", "icon/tab", "", 200) == call("GET", "icon/app", "", 200) {
		t.Fatal("favicon override lost")
	}
	call("PATCH", "admin/branding", `{"title":"Test","interval":900,"preset":"custom"}`, 200)
	if call("GET", "icon/app", "", 200) != call("GET", "icon/tab", "", 200) {
		t.Fatal("custom image lost")
	}
	call("PATCH", "admin/branding", `{"title":"Test","interval":900,"app":"not-png"}`, 400)
	call("GET", "articles?view=unread&sort=oldest&before=1", "", 200)
	call("GET", "articles?view=updated", "", 200)
	call("GET", "articles?view=recent", "", 200)
	call("GET", "activity", "", 200)
	call("GET", "starred.atom", "", 404)
	call("PATCH", "me", `{"theme":"black","lang":"en","starFeed":true,"oldest":true,"keys":{"next":"n"}}`, 200)
	atom := call("GET", "starred.atom", "", 200)
	if !strings.Contains(atom, "Alpine") || !strings.Contains(atom, "Mountains") {
		t.Fatal("missing favorite")
	}
	call("POST", "articles/read?through=1&folder=A", "", 200)
	var catalog struct{ Revision int64 }
	if err = json.Unmarshal([]byte(call("GET", "catalog", "", 200)), &catalog); err != nil {
		t.Fatal(err)
	}
	patch, _ := json.Marshal(map[string]any{"revision": catalog.Revision, "groups": []string{"Empty"}, "items": []any{map[string]any{"id": 1, "name": "Edited", "cleanup": "labels", "icon": base64.StdEncoding.EncodeToString(dataImage.Bytes()), "url": "https://example.org/news", "groups": []string{"C"}}}})
	call("PATCH", "catalog", strings.Replace(string(patch), `"cleanup":"labels"`, `"cleanup":"invalid"`, 1), 400)
	call("PATCH", "catalog", string(patch), 200)
	if !strings.Contains(call("GET", "catalog", "", 200), `"cleanup":"labels"`) {
		t.Fatal("cleanup not persisted")
	}
	call("PATCH", "catalog", string(patch), 409)
	call("GET", "feeds/1/artwork", "", 200)
	if !strings.Contains(call("GET", "catalog", "", 200), "Empty") {
		t.Fatal("lost empty folder")
	}
	// A preview never changes old entries. New imports run once and in order.
	call("PUT", "rules", `{"revision":0,"items":[{"name":"Empty","star":true}]}`, 422)
	call("POST", "rules/preview", `{"query":"is:bad"}`, 422)
	if !strings.Contains(call("POST", "rules/preview", `{"folder":"C","query":"title:Alpine"}`, 200), `"Alpine"`) {
		t.Fatal("missing preview")
	}
	rules := `{"revision":0,"items":[
 {"name":"Paused","enabled":false,"feed":1,"archive":true},
 {"name":"Mountain","enabled":true,"folder":"C","query":"title:Alpine","star":true},
 {"name":"Important","enabled":true,"query":"is:starred title:Alpine","read":true,"alert":true,"stop":true},
 {"name":"Catch","enabled":true,"feed":1,"archive":true}]}`
	call("PUT", "rules", rules, 200)
	call("PUT", "rules", rules, 409)
	if strings.Contains(call("GET", "articles?q=title:Alpine+is:starred+is:read", "", 200), "Alpine test") {
		t.Fatal("retroactive rule")
	}
	next := result
	next.Articles = append([]feeds.Article(nil), result.Articles...)
	next.Articles[0].UID[0] ^= 1
	next.Articles[0].Title = "Alpine test"
	for range 2 {
		if err = store.Complete(ctx, db, job, next, false); err != nil {
			t.Fatal(err)
		}
	}
	if !strings.Contains(call("GET", "articles?q=title:Alpine+is:starred+is:read", "", 200), "Alpine test") || strings.Contains(call("GET", "articles?view=archive&q=title:Alpine", "", 200), "Alpine test") {
		t.Fatal("ordered rule chain")
	}
	var events struct{ History []struct{ ID int64 } }
	if err = json.Unmarshal([]byte(call("GET", "rules", "", 200)), &events); err != nil || len(events.History) != 2 {
		t.Fatal("replayed events", err)
	}
	alert := func(n int) {
		var status struct{ Count int }
		if json.Unmarshal([]byte(call("GET", "rules/alerts", "", 200)), &status) != nil || status.Count != n {
			t.Fatal("alerts", status)
		}
	}
	alert(1)
	if !strings.Contains(call("GET", "notifications?kind=rule&unread=1", "", 200), "Important") {
		t.Fatal("missing rule notification")
	}
	body, _ := json.Marshal(map[string]int64{"through": events.History[0].ID})
	call("POST", "rules/alerts", string(body), 200)
	alert(0)
	if call("GET", "notifications?kind=rule&unread=1", "", 200) != "[]" {
		t.Fatal("stale rule notification")
	}
	next.Articles[0].Title = "Alpine change"
	if err = store.Complete(ctx, db, job, next, false); err != nil {
		t.Fatal(err)
	}
	alert(0)
	if call("GET", "notifications?kind=rule&unread=1", "", 200) != "[]" {
		t.Fatal("stale rule notification")
	}
	call("PUT", "rules", `{"revision":1,"items":[{"name":"Mountain updates","query":"is:updated","updates":true,"enabled":true,"alert":true}]}`, 200)
	next.Articles[0].Title = "Alpine change 2"
	for range 2 {
		if err = store.Complete(ctx, db, job, next, false); err != nil {
			t.Fatal(err)
		}
	}
	alert(1)
	if !strings.Contains(call("GET", "notifications?kind=rule&unread=1", "", 200), "Mountain updates") {
		t.Fatal("missing rule notification")
	}
	call("GET", "versions", "", 200)
	call("PUT", "versions", `{"enabled":true,"days":0,"limit":1,"spacing":true,"reopen":true}`, 400)
	call("PUT", "versions", `{"enabled":true,"days":7,"limit":2,"spacing":true,"reopen":true}`, 200)
	call("POST", "articles/1/opened", `{"edition":1}`, 200)
	call("PATCH", "articles/1", `{"is_read":true}`, 200)
	call("PUT", "rules", `{"revision":2,"items":[{"name":"Changes","enabled":true,"updates":true,"change":"Fix","alert":true}]}`, 200)
	revise := func(title string, n int) {
		result.Articles[0].Title = title
		if err := store.Complete(ctx, db, job, result, false); err != nil {
			t.Fatal(err)
		}
		var versions struct {
			Items []struct {
				Title   string
				Edition int
			}
		}
		raw := call("GET", "articles/1/versions", "", 200)
		if json.Unmarshal([]byte(raw), &versions) != nil || len(versions.Items) != n {
			t.Fatal(raw)
		}
	}
	revise("Alpine  ", 1)
	revise("Alpine fix", 2)
	alert(2)
	var changed struct {
		Read     bool `json:"is_read"`
		Open     int  `json:"opened_edition"`
		Versions bool `json:"has_versions"`
	}
	if json.Unmarshal([]byte(call("GET", "articles/1", "", 200)), &changed) != nil || changed.Read || changed.Open != 1 || !changed.Versions {
		t.Fatal(changed)
	}
	revise("Alpine fix 2", 3)
	alert(2)
	revise("Alpine correction", 3)
	alert(3)
	call("PUT", "feeds/1/versions", `{"mode":"off"}`, 200)
	revise("Alpine done", 2)
	if _, err = db.Exec("UPDATE article_versions SET replaced=now()-interval '10 days' WHERE article=1"); err != nil {
		t.Fatal(err)
	}
	revise("Alpine done", 1)
	// Verify the same group through a cursor, narrower scope, independent flags and undo.
	var otherFeed, leader, copyID int64
	if err = db.QueryRow("INSERT INTO feeds(owner,url,title) VALUES(1,'https://copy.invalid/rss','Syndication') RETURNING id").Scan(&otherFeed); err != nil {
		t.Fatal(err)
	}
	addCopy := func(feed int64, title, link string, stamp int64) int64 {
		var id int64
		if err = db.QueryRow("INSERT INTO articles(owner,feed,uid,title,url,content,published) VALUES(1,$1,$2,$3,$4,'short',$5) RETURNING id", feed, deviceHash(title), title, link, stamp).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	leader = addCopy(1, "First duplicatefixture", "https://example.org/post?id=3", 100)
	copyID = addCopy(otherFeed, "Second duplicatefixture", "https://EXAMPLE.org/post?utm_source=feed&id=3", 102)
	addCopy(otherFeed, "Older duplicatefixture", "https://example.org/post?id=3", 800000)
	index := func() {
		if _, err = store.IndexCopies(ctx, db); err != nil {
			t.Fatal(err)
		}
	}
	index()
	const list19 = "articles?group=smart&q=duplicatefixture"
	var page19 struct {
		Items []struct {
			ID, Copies int64
			Later      bool
			Wake       json.RawMessage
		}
		Before int64
	}
	read19 := func(path string, n int) {
		page19.Items = nil
		if err = json.Unmarshal([]byte(call("GET", path, "", 200)), &page19); err != nil || len(page19.Items) != n {
			t.Fatal(path, err, page19)
		}
	}
	read19(list19+"&sort=oldest&limit=1", 1)
	if page19.Items[0].ID != leader {
		t.Fatal("all articles must start with the oldest publication")
	}
	read19(list19+"&sort=oldest&before="+strconv.FormatInt(page19.Before, 10), 1)
	if page19.Items[0].ID == leader {
		t.Fatal("publication cursor repeated the first group")
	}
	read19(list19+"&feed="+strconv.FormatInt(otherFeed, 10)+"&sort=newest", 2)
	if page19.Items[0].ID == copyID {
		t.Fatal("feed must start with the newest publication")
	}
	read19(list19+"&limit=1", 1)
	read19(list19+"&before="+strconv.FormatInt(page19.Before, 10), 1)
	if page19.Items[0].ID != copyID || page19.Items[0].Copies != 2 {
		t.Fatal(page19)
	}
	read19(list19+"&feed=1", 1)
	if page19.Items[0].ID != leader || page19.Items[0].Copies != 1 {
		t.Fatal(page19)
	}
	group19 := "&copies=" + strconv.FormatInt(leader, 10)
	read19(list19+group19, 2)
	action19 := "articles/" + strconv.FormatInt(copyID, 10) + "/separate"
	call("PUT", action19, `{"separate":true}`, 200)
	read19(list19, 3)
	call("PUT", action19, `{"separate":false}`, 200)
	read19(list19, 2)
	op19 := operation(call("POST", "articles/read?group=exact&through="+strconv.FormatInt(copyID, 10)+group19, "", 200))
	read19(list19+"&view=unread", 1)
	// Both copies have been read. Only a displayed copy from this feed may
	// reappear during this visit, including when a cursor splits the results.
	visit := "?feed=" + strconv.FormatInt(otherFeed, 10) + "&view=unread&sort=newest&group=smart"
	keep := `{"keep":[` + strconv.FormatInt(copyID, 10) + "," + strconv.FormatInt(leader, 10) + "]}"
	read19("articles"+visit, 1)
	checkVisit := func(extra string, count int) {
		t.Helper()
		data := call("POST", "articles/visit"+visit+extra, keep, 200)
		if err := json.Unmarshal([]byte(data), &page19); err != nil || len(page19.Items) != count || page19.Items[count-1].ID != copyID {
			t.Fatal("wrong feed visit", err, data)
		}
	}
	checkVisit("", 2)
	checkVisit("&before="+strconv.FormatInt(page19.Items[0].ID, 10), 1)
	read19("articles"+visit, 1)
	call("POST", "articles/visit?view=unread", keep, 400)
	call("POST", "articles/visit"+visit+"&through=1", keep, 400)
	call("POST", "articles/visit"+visit+"&q=fixture", keep, 400)
	call("POST", "articles/visit"+visit, `{"keep":[-1]}`, 400)
	call("POST", "articles/visit"+visit, `{"keep":[]}`, 400)
	archiveVisit := "articles/organize" + visit + group19 + "&through=" + strconv.FormatInt(copyID, 10)
	archivedVisit := operation(call("POST", archiveVisit, `{"action":"archive",`+keep[1:], 200))
	read19("articles?view=archive&q=duplicatefixture", 1)
	if page19.Items[0].ID != copyID {
		t.Fatal("group archive must stay within the feed")
	}
	restore(archivedVisit, 1)
	restore(op19, 2)
	read19(list19+"&view=unread&sort=oldest", 2)
	if page19.Items[0].ID != leader {
		t.Fatal("wrong oldest")
	}
	if _, err = db.Exec("UPDATE articles SET url='https://example.org/another' WHERE id=$1", leader); err != nil {
		t.Fatal(err)
	}
	index()
	read19(list19, 3)
	if _, err = db.Exec("DELETE FROM articles WHERE id=$1", leader); err != nil {
		t.Fatal(err)
	}
	index()
	read19(list19, 2)
	longText := "Today the local team announced a new update for their home automation platform. This release adds support for more devices and improves the stability of existing installations. Administrators can now review configuration changes before a restart and easily roll back to the last working setup without any loss of data or downtime."
	for k, title := range []string{"Nearfixture local home automation release 1", "Nearfixture home automation release 1", "Nearfixture home automation release 2"} {
		id := addCopy(otherFeed, title, "", 900000)
		if _, err = db.Exec("UPDATE articles SET content=$1 WHERE id=$2", strings.Replace(longText, "local", []string{"local", "regional", "national"}[k], 1), id); err != nil {
			t.Fatal(err)
		}
	}
	index()
	read19("articles?group=exact&q=nearfixture", 3)
	read19("articles?group=smart&q=nearfixture", 2)
	read19("articles?q=nearfixture", 3)
	// Independent reports, one syndicated copy, and a later unrelated report.
	storyA := addCopy(1, "Orbitfixture: Mozilla schließt Sicherheitslücke in Firefox", "https://example.org/a", 1000000)
	storyB := addCopy(otherFeed, "Firefox: Mozilla behebt kritische Schwachstelle Orbitfixture", "https://example.org/b", 1001234)
	addCopy(otherFeed, "Orbitfixture Firefox security bulletin", "https://example.org/b?utm_source=news", 1001250)
	addCopy(otherFeed, "Orbitfixture: Mozilla behebt Sicherheitslücke in Firefox", "https://example.org/c", 1300000)
	indexEvents := func() {
		index()
		if _, err = store.IndexEvents(ctx, db); err != nil {
			t.Fatal(err)
		}
	}
	indexEvents()
	const scope = "articles?group=smart&cluster=1&q=orbitfixture"
	eventQuery := "&event=" + strconv.FormatInt(storyA, 10)
	read19(scope, 2)
	if page19.Items[1].Copies != 3 {
		t.Fatal(page19)
	}
	if !strings.Contains(call("GET", scope, "", 200), `"sources":[1,`) {
		t.Fatal("missing source list")
	}
	read19(scope+eventQuery, 3)
	read19(scope+"&limit=1", 1)
	read19(scope+"&before="+strconv.FormatInt(page19.Before, 10), 1)
	read19(scope+"&feed="+strconv.FormatInt(otherFeed, 10), 2)
	read19("articles?cluster=1&q=orbitfixture", 3)
	read19("articles?group=smart&q=orbitfixture", 3)
	read19("articles?group=smart&cluster=1&q=orbitfixture+kritische", 1)
	call("GET", scope+eventQuery+"&copies=1", "", 400)
	read19(scope+"&view=unread&sort=oldest", 2)
	op20 := operation(call("POST", "articles/read?group=smart&cluster=1&through="+strconv.FormatInt(storyB, 10)+eventQuery, "", 200))
	read19(scope+"&view=unread", 2)
	restore(op20, 2)
	op21 := operation(call("POST", "articles/organize?group=smart&cluster=1&through="+strconv.FormatInt(storyB, 10)+eventQuery, `{"action":"archive"}`, 200))
	read19("articles?view=archive&q=orbitfixture", 2)
	restore(op21, 2)
	read19("articles?q=is:archived+orbitfixture", 0)
	// A save without a date belongs to Read Later until explicitly restored.
	keepID := addCopy(1, "Keepfixture", "https://example.org/kept", 1010000)
	keepPath := "articles/" + strconv.FormatInt(keepID, 10)
	keepAction := keepPath + "/organize"
	call("POST", keepAction, `{"action":"later","unread":true}`, 400)
	keepUndo := operation(call("POST", keepAction, `{"action":"later"}`, 200))
	read19("articles?view=later&q=keepfixture", 1)
	if !page19.Items[0].Later || string(page19.Items[0].Wake) != "null" {
		t.Fatal("undated save must expose a null return time")
	}
	var savedDetail struct {
		Later bool
		Wake  json.RawMessage
	}
	if json.Unmarshal([]byte(call("GET", keepPath, "", 200)), &savedDetail) != nil || !savedDetail.Later || string(savedDetail.Wake) != "null" {
		t.Fatal("inconsistent Read Later detail")
	}
	read19("articles?q=keepfixture&active=1", 0)
	read19("articles?view=snoozed&q=is:snoozed+keepfixture", 1)
	restore(keepUndo, 1)
	read19("articles?q=keepfixture&active=1", 1)
	call("POST", keepAction, `{"action":"later"}`, 200)
	timedUndo := operation(call("POST", keepAction, `{"action":"snooze","local":"2099-01-03T09:00","zone":"Europe/Berlin"}`, 200))
	read19("articles?q=is:later+keepfixture", 1)
	if !page19.Items[0].Later || string(page19.Items[0].Wake) == "null" {
		t.Fatal("scheduled save missing return time")
	}
	restore(timedUndo, 1)
	path21 := "articles/" + strconv.FormatInt(storyA, 10)
	first21 := operation(call("POST", path21+"/organize", `{"action":"archive"}`, 200))
	call("PATCH", path21, `{"is_read":true}`, 200)
	call("POST", path21+"/organize", `{"action":"snooze","local":"2099-01-03T09:00","zone":"Europe/Berlin","unread":true}`, 200)
	restore(first21, 0)
	read19("articles?view=snoozed&q=is:snoozed+orbitfixture", 1)
	if _, err = db.Exec("UPDATE articles SET wake_at=now() WHERE id=$1", storyA); err != nil {
		t.Fatal(err)
	}
	if err = store.Wake(ctx, db); err != nil {
		t.Fatal(err)
	}
	read19("articles?q=is:snoozed+orbitfixture", 0)
	read19("articles?q=is:later+keepfixture", 1)
	if string(page19.Items[0].Wake) != "null" {
		t.Fatal("undo did not restore the undated save")
	}
	removed := operation(call("POST", keepAction, `{"action":"restore"}`, 200))
	read19("articles?q=is:later+keepfixture", 0)
	restore(removed, 1)
	read19("articles?q=article_id:"+strconv.FormatInt(storyA, 10)+"+is:unread", 1)
	split20 := "articles/" + strconv.FormatInt(storyA, 10) + "/separate"
	call("PUT", split20, `{"separate":true}`, 200)
	read19(scope, 3)
	call("PUT", split20, `{"separate":false}`, 200)
	read19(scope, 2)
	if _, err = db.Exec("UPDATE articles SET title='Orbitfixture new separate topic' WHERE id=$1", storyA); err != nil {
		t.Fatal(err)
	}
	indexEvents()
	read19(scope, 3)
	call("PUT", "rules", `{"revision":3,"items":[{"name":"Conflict","feed":1,"archive":true,"snooze":24}]}`, 422)
	call("PUT", "rules", `{"revision":3,"items":[{"name":"Later","enabled":true,"query":"title:LaterFixture","snooze":24},{"name":"Filed","enabled":true,"query":"title:FileFixture","archive":true}]}`, 200)
	for k, title := range []string{"LaterFixture", "FileFixture"} {
		next.Articles[0].UID[0] = byte(180 + k)
		next.Articles[0].Title = title
		if err = store.Complete(ctx, db, job, next, false); err != nil {
			t.Fatal(err)
		}
	}
	read19("articles?view=archive&q=FileFixture", 1)
	read19("articles?view=snoozed&q=LaterFixture", 1)
	// Source weighting, stable pagination in the same scope.
	const priorityView = "articles?view=unread&q=PriorityFixture"
	var stamp22 int64
	if err = db.QueryRow("SELECT extract(epoch from now())::bigint-60").Scan(&stamp22); err != nil {
		t.Fatal(err)
	}
	long22 := addCopy(1, "PriorityFixture Long", "https://example.org/long22", stamp22)
	short22 := addCopy(1, "PriorityFixture Short", "https://example.org/short22", stamp22-1)
	quiet22 := addCopy(otherFeed, "PriorityFixture Quiet", "https://example.org/quiet22", stamp22-2)
	if _, err = db.Exec("UPDATE articles SET content=repeat('word ',441) WHERE id=$1", long22); err != nil {
		t.Fatal(err)
	}
	indexEvents()
	read19(priorityView+"&noise=1&limit=1", 1)
	if page19.Items[0].ID != quiet22 {
		t.Fatal("automatic priority", page19)
	}
	read19(priorityView+"&noise=1&before="+strconv.FormatInt(quiet22, 10), 2)
	if page19.Items[0].ID != long22 {
		t.Fatal("unexpected ordering")
	}
	read19(priorityView+"&noise=1&sort=oldest&before="+strconv.FormatInt(quiet22, 10), 2)
	if page19.Items[0].ID != short22 {
		t.Fatal("oldest order")
	}
	if err = json.Unmarshal([]byte(call("GET", "catalog", "", 200)), &catalog); err != nil {
		t.Fatal(err)
	}
	patch, _ = json.Marshal(map[string]any{"revision": catalog.Revision, "groups": []string{"C"}, "items": []any{map[string]any{"id": 1, "name": "Edited", "url": "https://example.org/news", "groups": []string{"C"}, "priority": "high"}}})
	call("PATCH", "catalog", string(patch), 200)
	if !strings.Contains(call("GET", "catalog", "", 200), `"cleanup":"labels"`) {
		t.Fatal("cleanup not persisted")
	}
	read19(priorityView+"&noise=1&group=smart&cluster=1", 3)
	if page19.Items[0].ID != long22 {
		t.Fatal("priority override")
	}
	read19(priorityView, 3)
	call("POST", "articles/read?view=unread&budget=5&through=1", "", 400)
	call("GET", priorityView+"&budget=15", "", 400)
	call("GET", priorityView+"&noise=-1", "", 400)
	call("GET", priorityView+"&budget=10&before=1", "", 400)
	call("POST", "articles/"+strconv.FormatInt(short22, 10)+"/organize", `{"action":"archive"}`, 200)
	var priorities struct{ Revision int64 }
	if err = json.Unmarshal([]byte(call("GET", "priorities", "", 200)), &priorities); err != nil {
		t.Fatal(err)
	}
	priorityEdit := func(rev int64, id int64, key string, status int) {
		body, _ := json.Marshal(map[string]any{"revision": rev, "items": []any{map[string]any{"id": id, "priority": key}}})
		call("PUT", "priorities", string(body), status)
	}
	priorityEdit(priorities.Revision, 1, "bad", 400)
	priorityEdit(priorities.Revision, 1, "low", 200)
	priorityEdit(priorities.Revision, 1, "normal", 409)
	read19(priorityView+"&noise=0", 3)
	read19(priorityView+"&noise=0&active=1", 2)
	if page19.Items[0].ID != quiet22 {
		t.Fatal("manual priority ignored")
	}
	var current56 struct{ Revision int }
	if err = json.Unmarshal([]byte(call("GET", "rules", "", 200)), &current56); err != nil {
		t.Fatal(err)
	}
	rev56 := strconv.Itoa(current56.Revision)
	call("PUT", "rules", `{"revision":`+rev56+`,"items":[{"name":"Queue56","enabled":true,"query":"article_id:1","summary":true,"offline":true}]}`, 200)
	run56 := `{"name":"Queue56","revision":` + strconv.Itoa(current56.Revision+1) + `}`
	call("POST", "rules/run", `{"name":"Queue56","revision":0}`, 409)
	for _, want := range []string{"1", "0"} {
		if got := call("POST", "rules/run", run56, 200); !strings.Contains(got, `"count":`+want) {
			t.Fatal(got)
		}
	}
	if !strings.Contains(call("GET", "rules/tasks", "", 200), "queued") {
		t.Fatal("missing workflow")
	}
	// Cancel queued work before dispatch, with no external provider.
	call("PUT", "rules", `{"revision":`+strconv.Itoa(current56.Revision+1)+`,"items":[]}`, 200)
	if err = (&Server{db: db}).workOne(ctx); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(call("GET", "rules/tasks", "", 200), "cancelled") {
		t.Fatal("stale dispatch")
	}
	call("POST", keepAction, `{"action":"restore"}`, 200)
	privateLater := operation(call("POST", keepAction, `{"action":"later"}`, 200))
	admin := cookie
	login("second", "User")
	read19("articles?view=later", 0)
	var isolation struct{ Count int }
	if json.Unmarshal([]byte(call("POST", keepAction, `{"action":"restore"}`, 200)), &isolation) != nil || isolation.Count != 0 {
		t.Fatal("another user altered a saved item")
	}
	restore(privateLater, 0)
	var otherPlan struct{ Revision int64 }
	if e := json.Unmarshal([]byte(call("GET", "notifications/schedule", "", 200)), &otherPlan); e != nil || otherPlan.Revision != 0 {
		t.Fatal("cross-account schedule")
	}
	if call("GET", "rules/tasks", "", 200) != "[]" {
		t.Fatal("workflow isolation")
	}
	call("POST", "rules/tasks/1", "{}", 409)
	call("GET", "admin/ai", "", 403)
	call("POST", "admin/ai/models", "{}", 403)
	priorityEdit(0, 1, "normal", 409)
	read19(scope+eventQuery, 0)
	read19(scope, 0)
	call("PUT", action19, `{"separate":true}`, 404)
	read19(list19+group19, 0)
	if strings.Contains(call("GET", "rules", "", 200), "Mountain") || strings.Contains(call("POST", "rules/preview", `{"feed":1}`, 200), "Alpine") {
		t.Fatal("rule isolation")
	}
	alert(0)
	if call("GET", "notifications?kind=rule&unread=1", "", 200) != "[]" {
		t.Fatal("stale rule notification")
	}
	if strings.Contains(call("GET", "searches", "", 200), "Travel") {
		t.Fatal("saved search leaked")
	}
	user := cookie
	call("GET", "admin/mail", "", 403)
	call("GET", "admin/inboxes/1", "", 403)
	call("POST", "admin/inboxes/1/test", "{}", 403)
	call("POST", "admin/mail/test", `{}`, 403)
	call("PATCH", "admin/mail", `{}`, 403)
	call("GET", "admin/users", "", 403)
	call("GET", "admin/oidc", "", 403)
	call("PATCH", "admin/branding", "{}", 403)
	call("PATCH", "catalog", `{"revision":0,"items":[{"id":1,"removed":true}]}`, 404)
	// Exercise catalog mutations after the pristine revision-zero isolation check.
	checkReader(t, db, app, call, false)
	call("GET", "articles/1/versions", "", 404)
	call("PUT", "feeds/1/versions", `{"mode":"on"}`, 404)
	call("GET", "articles/1", "", 404)
	restore(privateUndo, 0)
	call("GET", "feeds/1/consent", "", 404)
	call("DELETE", "feeds/1/consent", "", 404)
	call("POST", "articles/1/activity", `{"seconds":10}`, 404)
	if err := json.Unmarshal([]byte(call("GET", "insights", "", 200)), &stats); err != nil || len(stats.Sources) > 0 {
		t.Fatal("activity isolation")
	}
	call("PATCH", "articles/1/position", `{"Fraction":0}`, 409)
	call("DELETE", "sharing/history", "", 200)
	call("POST", "articles/1/fulltext", "", 404)
	call("GET", "articles/1/images/unknown", "", 404)
	call("GET", "articles/1/preview", "", 404)
	call("GET", "feeds/1/favicon", "", 404)
	call("GET", "feeds/1/artwork", "", 404)
	call("GET", "starred.atom", "", 404)
	call("DELETE", "feeds/1", "", 404)
	if strings.Contains(call("GET", "opml", "", 200), "news") {
		t.Fatal("cross-account leak")
	}
	cookie = admin
	call("PATCH", "admin/users/2", `{"role":"User","enabled":false}`, 200)
	cookie = user
	call("GET", "me", "", 401)
	cookie = admin
	library := call("GET", "portable", "", 200)
	if strings.Contains(library, `"infinity"`) {
		t.Fatal("storage-only timestamp leaked into portable library")
	}
	login("migrate30", "User")
	call("GET", "admin/access", "", 403)
	call("POST", "portable?preview=1", library, 200)
	call("POST", "portable", library, 200)
	call("POST", "portable", library, 409)
	read19("articles?view=later&q=is:later+keepfixture", 1)
	if !page19.Items[0].Later || string(page19.Items[0].Wake) != "null" {
		t.Fatal("undated save lost on import")
	}
	read19("articles?view=later&q=LaterFixture", 1)
	if !page19.Items[0].Later || string(page19.Items[0].Wake) == "null" {
		t.Fatal("scheduled save lost on import")
	}
	for range 2 {
		call("POST", "newsletters", `{"subject":"News","text":"Weekly report"}`, 200)
	}
	var count32 int
	if db.QueryRow("SELECT count(*) FROM articles WHERE content='Weekly report'").Scan(&count32) != nil || count32 != 1 {
		t.Fatal("newsletter deduplication")
	}
	cookie = admin
	checkSecurity(t, db, call)
	testFederation(t, db)
	checkRecovery53(t, db)
	checkCodes312(t, db)
	checkInsightsSources(t, db)
}
