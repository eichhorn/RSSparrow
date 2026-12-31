//go:build demo

package web

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/eichhorn/rssparrow/internal/store"
)

func TestDisposableDemo(t *testing.T) {
	if os.Getenv("RSSPARROW_TEST_DEMO") != "yes" || os.Getenv("PGDATABASE") != "rssparrow_demo" {
		t.Skip("requires disposable demo database")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	db, err := store.Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// Never attach this test to an installed demo or any existing application schema.
	var empty bool
	if err = db.QueryRow("SELECT to_regclass('public.users') IS NULL AND to_regclass('public.demo_scope') IS NULL").Scan(&empty); err != nil || !empty {
		t.Fatal("empty database required")
	}
	if err = store.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err = resetDemo(ctx, db, nil); err == nil {
		t.Fatal("missing guard")
	}
	if _, err = db.Exec(`CREATE TABLE demo_scope(singleton boolean primary key, guest_id bigint, next_reset timestamptz not null default now()); INSERT INTO demo_scope(singleton) VALUES(true)`); err != nil {
		t.Fatal(err)
	}
	secret := make([]byte, 24)
	if _, err = rand.Read(secret); err != nil {
		t.Fatal(err)
	}
	password := hex.EncodeToString(secret)
	t.Setenv("RSSPARROW_GUEST_PASSWORD_FILE", "")
	t.Setenv("RSSPARROW_GUEST_PASSWORD", password)
	t.Setenv("RSSPARROW_FIRST_RUN", "false")
	if err = StartDemo(ctx, db); err != nil {
		t.Fatal(err)
	}
	const origin = "http://localhost:8080"
	handler, err := New(db, origin)
	if err != nil {
		t.Fatal(err)
	}
	var session *http.Cookie
	call := func(method, path, data string, status int) {
		req := httptest.NewRequest(method, origin+"/api/v1/"+path, strings.NewReader(data))
		req.Header.Set("Origin", origin)
		req.Header.Set("Content-Type", "application/json")
		if session != nil {
			req.AddCookie(session)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != status {
			t.Fatalf("%s: %d", path, rec.Code)
		}
		if path == "login" {
			session = rec.Result().Cookies()[0]
		}
	}
	body, _ := json.Marshal(map[string]string{"login": "guest", "password": password})
	call("POST", "login", string(body), 200)
	call("GET", "me", "", 200)
	call("POST", "register", "{}", 403)
	call("POST", "admin/users", "{}", 403)
	call("POST", "feeds", "{}", 403)
	call("GET", "instapaper/callback", "", 403)
	call("GET", "articles", "", 200)
	hash, err := hashPassword([]byte(password))
	if err != nil {
		t.Fatal(err)
	}
	if err = resetDemo(ctx, db, hash); err != nil {
		t.Fatal(err)
	}
	call("GET", "me", "", 200)
	if _, err = db.Exec("UPDATE users SET preferences='{\"theme\":\"dark\"}';UPDATE articles SET is_read=true; UPDATE demo_scope SET next_reset=now()"); err != nil {
		t.Fatal(err)
	}
	if err = resetDemo(ctx, db, hash); err != nil {
		t.Fatal(err)
	}
	call("GET", "me", "", 401)
	var fresh bool
	if err = db.QueryRow(`SELECT count(*)=3 AND bool_and(NOT is_read AND preferences='{}') FROM articles a JOIN users u ON a.owner=u.id`).Scan(&fresh); err != nil || !fresh {
		t.Fatal("reset failed", err)
	}
	call("POST", "login", string(body), 200)
}
