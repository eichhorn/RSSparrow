package web

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/eichhorn/rssparrow/internal/store"
)

// A cross-site navigation does not carry the reader's Strict session cookie.
// The return page must not render OAuth parameters or send them to another site.
func TestInstapaperCallbackPage(t *testing.T) {
	const origin = "https://reader.example.org"
	for _, mount := range []string{"", "/demo"} {
		s := &Server{origin: origin, mount: mount}
		handler, err := s.routes("reader.example.org")
		if err != nil {
			t.Fatal(err)
		}
		code, state := rand.Text(), rand.Text()
		req := httptest.NewRequest("GET", origin+mount+"/api/v1/instapaper/callback?code="+code+"&state="+state, nil)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		h := w.Header()
		if !expectDemoRestriction(t, w) && (w.Code != 200 || !strings.HasPrefix(h.Get("Content-Type"), "text/html") ||
			h.Get("Cache-Control") != "no-store" || h.Get("Referrer-Policy") != "no-referrer" ||
			h.Get("Location") != "" || h.Get("Set-Cookie") != "" ||
			strings.Contains(w.Body.String(), code) || strings.Contains(w.Body.String(), state)) {
			t.Fatalf("unsafe callback page on mount %q (HTTP %d)", mount, w.Code)
		}
		// Completing the exchange, unlike visiting the bridge, requires both
		// a same-origin POST and the original reader session.
		for from, want := range map[string]int{origin: 401, "https://www.instapaper.com": 403} {
			r := httptest.NewRequest("POST", origin+mount+"/api/v1/instapaper/finish", strings.NewReader("{}"))
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set("Origin", from)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, r)
			if from == origin && expectDemoRestriction(t, rec) {
				continue
			}
			if rec.Code != want {
				t.Fatalf("unauthenticated finish from %s: HTTP %d, want %d", from, rec.Code, want)
			}
		}
	}
}

// Use a dedicated fresh database and an in-memory OAuth provider. No live credentials.
func TestInstapaperOAuthPostgreSQL(t *testing.T) {
	if os.Getenv("RSSPARROW_TEST_INSTAPAPER_OAUTH") != "yes" {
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
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	file := t.TempDir() + "/key"
	if err := os.WriteFile(file, key, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("RSSPARROW_MAIL_KEY_FILE", file)

	const origin = "https://reader.example.org"
	const base = origin + "/demo/api/v1/"
	const callback = base + "instapaper/callback"
	const username = "reader@example.org"
	client, secret, token, code := rand.Text(), rand.Text(), rand.Text(), rand.Text()
	var exchanges, lookups int
	tokenStatus, accountStatus := 200, 200
	mock := repositoryTransport(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Cookie") != "" || r.Header.Get("Referer") != "" {
			t.Fatal("reader cookie or referrer forwarded to provider")
		}
		reply := func(status int, content string) (*http.Response, error) {
			return &http.Response{StatusCode: status, Header: http.Header{
				"Content-Type": {"application/json"}, "Location": {"https://example.org/untrusted"},
			}, Body: io.NopCloser(strings.NewReader(content))}, nil
		}
		switch r.URL.String() {
		case "https://www.instapaper.com/oauth2/token":
			exchanges++
			if r.Method != "POST" || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded") ||
				r.ParseForm() != nil || r.PostForm.Get("code") != code || r.PostForm.Get("client_id") != client ||
				r.PostForm.Get("client_secret") != secret || r.PostForm.Get("redirect_uri") != callback {
				t.Fatal("incorrect token exchange")
			}
			return reply(tokenStatus, `{"token_type":"Bearer","access_token":"`+token+`","user":{"id":42,"username":"`+username+`"}}`)
		case "https://www.instapaper.com/api/2/me":
			lookups++
			if r.Method != "GET" || r.Header.Get("Authorization") != "Bearer "+token {
				t.Fatal("incorrect credential verification")
			}
			return reply(accountStatus, `{"id":42,"username":"`+username+`","premium":false}`)
		default:
			t.Fatal("unexpected outbound request or followed redirect")
			return nil, nil
		}
	})
	s := &Server{db: db, origin: origin, mount: "/demo", instapaper: instapaperRelay{transport: mock}}
	handler, err := s.routes("reader.example.org")
	if err != nil {
		t.Fatal(err)
	}
	account := func(login, role string) int64 {
		t.Helper()
		var id int64
		if err := db.QueryRowContext(ctx, "INSERT INTO users(login,verifier,role) VALUES($1,''::bytea,$2) RETURNING id", login, role).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	session := func(id int64) *http.Cookie {
		t.Helper()
		w := httptest.NewRecorder()
		if err := s.issue(w, ctx, id); err != nil {
			t.Fatal(err)
		}
		return w.Result().Cookies()[0]
	}
	admin := session(account("operator", "Admin"))
	user := account("reader", "User")
	reader, second := session(user), session(user)
	request := func(cookie *http.Cookie, method, path string, body any, status int, out any) {
		t.Helper()
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(method, base+path, bytes.NewReader(data))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", origin)
		if cookie != nil {
			req.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != status || (out != nil && json.Unmarshal(w.Body.Bytes(), out) != nil) {
			t.Fatalf("%s %s: HTTP %d, expected %d and valid response", method, path, w.Code, status)
		}
		for _, private := range []string{secret, token, code} {
			if strings.Contains(w.Body.String(), private) {
				t.Fatal("OAuth secret or code returned to browser")
			}
		}
	}
	type info struct {
		Admin, Configured, Storage, Connected bool
		Username, Callback                    string
		Connections, Revision                 int64
	}
	status := func(cookie *http.Cookie) info {
		t.Helper()
		var result info
		request(cookie, "GET", "instapaper", nil, 200, &result)
		return result
	}
	start := func(cookie *http.Cookie) string {
		t.Helper()
		var result struct{ URL string }
		request(cookie, "POST", "instapaper/connect", struct{}{}, 200, &result)
		u, err := url.Parse(result.URL)
		if err != nil || u.Scheme != "https" || u.Host != "www.instapaper.com" || u.Path != "/oauth2/authorize" ||
			u.Query().Get("response_type") != "code" || u.Query().Get("client_id") != client ||
			u.Query().Get("redirect_uri") != callback || len(u.Query().Get("state")) < 24 {
			t.Fatal("invalid authorization URL or missing state")
		}
		return u.Query().Get("state")
	}
	finish := func(cookie *http.Cookie, state, expected string) {
		t.Helper()
		body := map[string]string{"state": state, "code": code}
		if expected == "denied" {
			delete(body, "code")
			body["error"] = "access_denied"
		}
		var result struct{ Result string }
		request(cookie, "POST", "instapaper/finish", body, 200, &result)
		if result.Result != expected {
			t.Fatalf("OAuth finish result %q, want %q", result.Result, expected)
		}
	}
	request(nil, "GET", "instapaper", nil, 401, nil)
	if st := status(admin); !st.Admin || !st.Storage || st.Callback != callback || st.Configured || st.Connected {
		t.Fatal("unexpected initial configuration")
	}
	config := map[string]string{"clientId": client, "clientSecret": secret}
	request(reader, "PUT", "admin/instapaper", config, 403, nil)
	request(admin, "PUT", "admin/instapaper", config, 200, nil)
	request(admin, "PUT", "admin/instapaper", config, 409, nil)
	st := status(admin)
	if !st.Configured || st.Revision <= 0 || st.Connections != 0 {
		t.Fatal("application not configured")
	}
	remove := map[string]int64{"revision": st.Revision}
	request(reader, "DELETE", "admin/instapaper", remove, 403, nil)
	request(admin, "DELETE", "admin/instapaper", map[string]int64{"revision": st.Revision + 1}, 409, nil)
	state := start(reader)
	finish(admin, state, "expired")
	finish(second, state, "expired")
	finish(reader, rand.Text(), "expired")
	finish(reader, state, "denied")
	finish(reader, state, "expired")
	state = start(reader)
	if _, err := db.ExecContext(ctx, "UPDATE sharing_flows SET expires=now()-interval '1 minute' WHERE owner=$1", user); err != nil {
		t.Fatal(err)
	}
	finish(reader, state, "expired")
	state = start(reader)
	request(reader, "DELETE", "instapaper", struct{}{}, 200, nil)
	finish(reader, state, "expired")
	if exchanges != 0 || lookups != 0 || status(reader).Connected {
		t.Fatal("an invalid or cancelled grant reached the provider")
	}

	tokenStatus = 307
	finish(reader, start(reader), "failed")
	tokenStatus, accountStatus = 200, 401
	finish(reader, start(reader), "failed")
	if exchanges != 2 || lookups != 1 || status(reader).Connected {
		t.Fatal("a provider redirect or revoked token established a connection")
	}
	accountStatus = 200
	state = start(reader)
	finish(reader, state, "connected")
	finish(reader, state, "expired")
	if exchanges != 3 || lookups != 2 {
		t.Fatal("a grant was exchanged more than once")
	}
	if got := status(second); !got.Connected || got.Admin || got.Username != username {
		t.Fatal("connection not visible on the same user's other session")
	}
	if got := status(admin); got.Connected || got.Connections != 1 || got.Username != "" {
		t.Fatal("provider account visible to another reader")
	}
	var app, link []byte
	if err := db.QueryRowContext(ctx, `SELECT a.config,l.credential FROM sharing_apps a
 JOIN sharing_links l ON l.app=a.revision WHERE l.owner=$1 AND a.revision=$2`, user, st.Revision).Scan(&app, &link); err != nil {
		t.Fatal(err)
	}
	if len(app) == 0 || len(link) == 0 || bytes.Contains(app, []byte(secret)) || bytes.Contains(link, []byte(token)) || bytes.Contains(link, []byte(username)) {
		t.Fatal("unencrypted account or application credentials")
	}
	request(admin, "DELETE", "instapaper", struct{}{}, 200, nil)
	if !status(reader).Connected {
		t.Fatal("another user disconnected this account")
	}
	// A missing encryption key must not expose the linked identity or trap the user.
	t.Setenv("RSSPARROW_MAIL_KEY_FILE", "")
	if got := status(reader); got.Storage || !got.Connected || got.Username != "" {
		t.Fatal("unexpected linked account state without an encryption key")
	}
	request(reader, "DELETE", "instapaper", struct{}{}, 200, nil)
	t.Setenv("RSSPARROW_MAIL_KEY_FILE", file)
	if status(reader).Connected || status(admin).Connections != 0 {
		t.Fatal("disconnect left a stored link")
	}
	finish(reader, start(reader), "connected")
	request(admin, "DELETE", "admin/instapaper", remove, 200, nil)
	if got := status(reader); got.Configured || got.Connected {
		t.Fatal("application deletion left an active connection")
	}
}
