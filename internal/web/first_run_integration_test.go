package web

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/eichhorn/rssparrow/internal/store"
)

// Use a dedicated fresh database. TestPostgreSQL needs its own first two user IDs.
func TestPostgreSQLFirstRun(t *testing.T) {
	if os.Getenv("RSSPARROW_TEST_FIRST_RUN") != "yes" {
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
		t.Fatalf("first-run tests require an empty database: %v", err)
	}
	if err := store.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"ADMIN_USER", "ADMIN_USER_FILE", "ADMIN_PASSWORD", "ADMIN_PASSWORD_FILE", "SETUP_CODE_FILE", "SETUP_LOOPBACK", "OIDC_ISSUER", "ADDITIONAL_ORIGIN", "DEMO_ORIGIN"} {
		t.Setenv("RSSPARROW_"+key, "")
	}
	code, password := rand.Text(), rand.Text()
	t.Setenv("RSSPARROW_SETUP_CODE", code)
	const origin = "https://reader.example.org"
	start := func() http.Handler {
		t.Helper()
		app, err := New(db, origin)
		if err != nil {
			t.Fatal(err)
		}
		return app
	}
	exec := func(query string) {
		t.Helper()
		if _, err := db.ExecContext(ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	public := func(app http.Handler, setup, oidcSetup bool) {
		t.Helper()
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, httptest.NewRequest("GET", origin+"/api/v1/public", nil))
		var cfg struct{ Setup, SetupOIDC, CodeRequired, Signup bool }
		if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &cfg) != nil || cfg.Setup != setup || cfg.SetupOIDC != oidcSetup || cfg.CodeRequired != setup || (setup || oidcSetup) && cfg.Signup || bytes.Contains(rec.Body.Bytes(), []byte(code)) {
			t.Fatalf("public config: HTTP %d, flags %+v, want setup=%t setupOIDC=%t codeRequired=%t", rec.Code, cfg, setup, oidcSetup, setup)
		}
	}
	post := func(app http.Handler, route, login, claim string, status int, reason string) {
		t.Helper()
		body := map[string]string{"login": login, "name": "Test Reader", "password": password}
		if claim != "" {
			body["code"] = claim
		}
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest("POST", origin+"/api/v1/"+route, bytes.NewReader(data))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", origin)
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		var result struct{ Error string }
		if rec.Code != status || json.Unmarshal(rec.Body.Bytes(), &result) != nil || result.Error != reason {
			t.Fatalf("POST %s: got HTTP %d %q, want %d %q", route, rec.Code, result.Error, status, reason)
		}
	}

	t.Setenv("RSSPARROW_FIRST_RUN", "false")
	off := start()
	public(off, false, false)
	post(off, "setup", "owner", code, 403, "registration_closed")
	t.Setenv("RSSPARROW_FIRST_RUN", "")
	public(start(), true, false)
	if err := AddUser(ctx, db, "ordinary", "User", []byte(password)); err != nil {
		t.Fatal(err)
	}
	// Promotion must seal setup even if that administrator is later demoted.
	// Roll back the fixture so we can exercise the HTTP claim on the same DB.
	func() {
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		for _, role := range []string{"Admin", "User"} {
			if _, err := tx.ExecContext(ctx, "UPDATE users SET role=$1 WHERE login='ordinary'", role); err != nil {
				t.Fatal(err)
			}
			var closed bool
			if err := tx.QueryRowContext(ctx, "SELECT setup_closed FROM settings WHERE id=1").Scan(&closed); err != nil || !closed {
				t.Fatalf("setup not sealed after role change to %s: %v", role, err)
			}
		}
	}()

	exec("UPDATE settings SET signup=true WHERE id=1")
	app := start()
	public(app, true, false)
	post(app, "register", "member", "", 403, "registration_closed")
	post(app, "setup", "owner", "", 403, "setup_code")
	post(app, "setup", "owner", rand.Text(), 403, "setup_code")
	post(app, "setup", "ordinary", code, 409, "registration_unavailable")
	public(app, true, false)
	// Competing requests must never produce two first administrators.
	results := make(chan *httptest.ResponseRecorder, 2)
	ready := make(chan struct{})
	for _, name := range []string{"owner", "other-owner"} {
		body, err := json.Marshal(map[string]string{"login": name, "name": "Test Owner", "password": password, "code": code})
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest("POST", origin+"/api/v1/setup", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", origin)
		go func() {
			rec := httptest.NewRecorder()
			<-ready
			app.ServeHTTP(rec, req)
			results <- rec
		}()
	}
	close(ready)
	statuses := map[int]int{}
	for range 2 {
		res := <-results
		statuses[res.Code]++
		if res.Code == 200 && len(res.Result().Cookies()) == 0 {
			t.Fatal("administrator was created without a session")
		}
	}
	if statuses[200] != 1 || statuses[403] != 1 {
		t.Fatalf("competing claims: %v", statuses)
	}
	public(app, false, false)
	post(app, "setup", "second", code, 403, "registration_closed")
	var admins int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM users WHERE role='Admin'").Scan(&admins); err != nil || admins != 1 {
		t.Fatalf("administrator count: got %d, want one: %v", admins, err)
	}
	if err := store.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	public(start(), false, false)
	exec("UPDATE users SET enabled=false WHERE role='Admin'")
	public(app, false, false)
	exec("DELETE FROM users WHERE role='Admin'")
	public(app, false, false)
	restarted := start()
	public(restarted, false, false)
	post(restarted, "setup", "second", code, 403, "registration_closed")

	// Simulate verified identity claims without contacting a real provider.
	// A sealed installation must never offer a local takeover, even here.
	exec("UPDATE settings SET local_login=false, signup=false WHERE id=1")
	s := &Server{db: db, origin: origin, idp: &identity{Issuer: "https://id.example.org", UserGroup: "members", AdminGroup: "owners"}}
	config := http.HandlerFunc(s.publicConfig)
	public(config, false, false)
	s.idp.Provision = true
	public(config, false, true)
	if _, err := s.provision(ctx, "member-id", "member", []string{"members"}); err == nil {
		t.Fatal("ordinary OIDC user provisioned before an administrator")
	}
	if _, err := s.provision(ctx, "owner-id", "owner", []string{"members", "owners"}); err != nil {
		t.Fatal(err)
	}
	public(config, false, false)
	if _, err := s.provision(ctx, "member-id", "member", []string{"members"}); err != nil {
		t.Fatal(err)
	}
}
