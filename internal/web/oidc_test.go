package web

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

func testFederation(t *testing.T, db *sql.DB) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	enc := base64.RawURLEncoding.EncodeToString
	encode := func(v any) string { b, _ := json.Marshal(v); return enc(b) }
	const client = "reader"
	var issuer string
	type flow struct{ nonce, challenge string }
	attempts := map[string]flow{}
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		_ = jsonOut(w, map[string]string{"issuer": issuer, "authorization_endpoint": issuer + "/auth", "token_endpoint": issuer + "/token", "jwks_uri": issuer + "/keys"})
	})
	mux.HandleFunc("/keys", func(w http.ResponseWriter, r *http.Request) {
		_ = jsonOut(w, map[string]any{"keys": []any{map[string]string{"kty": "RSA", "alg": "RS256", "kid": "one", "n": enc(key.N.Bytes()), "e": enc(big.NewInt(int64(key.E)).Bytes())}}})
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		name := r.FormValue("code")
		f := attempts[name]
		if oauth2.S256ChallengeFromVerifier(r.FormValue("code_verifier")) != f.challenge || f.nonce == "" {
			http.Error(w, "bad challenge", 400)
			return
		}
		if name == "invalid" {
			f.nonce = "mismatch"
		}
		data := encode(map[string]string{"alg": "RS256", "kid": "one"}) + "." + encode(map[string]any{"iss": issuer, "aud": client, "sub": "identity", "iat": time.Now().Unix(), "exp": time.Now().Add(time.Minute).Unix(), "nonce": f.nonce, "groups": []string{name}, "preferred_username": "first"})
		hash := sha256.Sum256([]byte(data))
		signature, e := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, hash[:])
		if e != nil {
			t.Error(e)
			return
		}
		_ = jsonOut(w, map[string]string{"access_token": oauth2.GenerateVerifier(), "token_type": "Bearer", "id_token": data + "." + enc(signature)})
	})
	provider := httptest.NewTLSServer(mux)
	defer provider.Close()
	issuer = provider.URL
	origin := "https://reader.example.org"
	s := &Server{db: db, origin: origin, logins: &loginWindow{}, idp: &identity{Issuer: issuer, ClientID: client, Callback: origin + "/api/v1/oidc/callback", AdminGroup: "admins", UserGroup: "readers", Provision: true, client: provider.Client(), secret: oauth2.GenerateVerifier()}}
	run := func(code string) *http.Cookie {
		start := httptest.NewRecorder()
		s.federation(start, httptest.NewRequest("GET", origin+"/api/v1/oidc/start", nil))
		u, e := url.Parse(start.Header().Get("Location"))
		if e != nil || u.Path != "/auth" {
			t.Fatal("discovery")
		}
		q := u.Query()
		attempts[code] = flow{q.Get("nonce"), q.Get("code_challenge")}
		callback := httptest.NewRequest("GET", s.idp.Callback+"?code="+code+"&state="+q.Get("state"), nil)
		callback.AddCookie(start.Result().Cookies()[0])
		finish := httptest.NewRecorder()
		s.federation(finish, callback)
		replay := httptest.NewRecorder()
		s.federation(replay, callback)
		if replay.Header().Get("Location") != "/?login=failed" {
			t.Fatal("flow replay")
		}
		for _, c := range finish.Result().Cookies() {
			if c.Name == "rssparrow_session" {
				if finish.Code != http.StatusSeeOther || finish.Header().Get("Location") != "/" {
					t.Fatal("missing reader redirect")
				}
				return c
			}
		}
		return nil
	}
	if run("invalid") != nil || run("outsider") != nil {
		t.Fatal("invalid identity accepted")
	}
	s.idp.Provision = false
	if run("admins") != nil {
		t.Fatal("provisioning switch")
	}
	s.idp.Provision = true
	check := func(c *http.Cookie) (actor, error) {
		if c == nil {
			t.Fatal("session missing")
		}
		r := httptest.NewRequest("GET", origin, nil)
		r.AddCookie(c)
		return s.session(r)
	}
	first := run("admins")
	a, e := check(first)
	if e != nil || a.Role != "Admin" || a.ID == 1 {
		t.Fatal("identity collision", e)
	}
	profile := httptest.NewRecorder()
	var account struct{ Preferences preferences }
	if err := s.me(profile, httptest.NewRequest("GET", origin+"/api/v1/me", nil), a); err != nil || json.Unmarshal(profile.Body.Bytes(), &account) != nil || account.Preferences.Lang != "en" {
		t.Fatal("new OIDC account must start in English", err)
	}
	for _, local := range []bool{false, true} {
		raw, _ := json.Marshal(loginPolicy{Local: local, Mode: "optional"})
		req := httptest.NewRequest("PUT", origin+"/api/v1/admin/security", strings.NewReader(string(raw)))
		req.Header.Set("Content-Type", "application/json")
		if err := s.policy(httptest.NewRecorder(), req, a); err != nil {
			t.Fatal("OIDC admin policy", err)
		}
		if _, err := check(first); err != nil {
			t.Fatal("lost OIDC session")
		}
	}
	second := run("readers")
	b, e := check(second)
	if e != nil || b.Role != "User" || b.ID != a.ID {
		t.Fatal("role sync", e)
	}
	if _, e = check(first); e == nil {
		t.Fatal("stale session")
	}
	if run("outsider") != nil {
		t.Fatal("group removal")
	}
	if _, e = check(second); e == nil {
		t.Fatal("access retained")
	}
	if _, err = db.ExecContext(context.Background(), "UPDATE users SET enabled=false WHERE id=$1", b.ID); err != nil {
		t.Fatal(err)
	}
	if run("admins") != nil {
		t.Fatal("disabled user")
	}
}
