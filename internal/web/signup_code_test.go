package web

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"image/png"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"strings"
	"testing"
)

func TestVerificationMail312(t *testing.T) {
	t.Setenv("RSSPARROW_SIGNUP_OPERATOR", "Test & Co <test>")
	t.Setenv("RSSPARROW_SIGNUP_LEGAL", "https://example.invalid/legal")
	t.Setenv("RSSPARROW_SIGNUP_PRIVACY", "https://example.invalid/privacy")
	t.Setenv("RSSPARROW_SIGNUP_CONTACT", "contact@example.invalid")
	t.Setenv("RSSPARROW_SIGNUP_NOTICE", "Form only")
	code := "012345"
	link := "https://example.invalid/demo#account=verify." + rand.Text()
	msg := verificationMessage("test@example.invalid", code, link)
	var raw bytes.Buffer
	if e := writeAlternative(&raw, msg, true); e != nil {
		t.Fatal(e)
	}
	m, e := mail.ReadMessage(&raw)
	if e != nil {
		t.Fatal(e)
	}
	_, params, e := mime.ParseMediaType(m.Header.Get("Content-Type"))
	if e != nil {
		t.Fatal(e)
	}
	reader := multipart.NewReader(m.Body, params["boundary"])
	for _, kind := range []string{"plain", "html"} {
		part, e := reader.NextPart()
		if e != nil {
			t.Fatal(e)
		}
		if kind == "html" {
			typ, params, err := mime.ParseMediaType(part.Header.Get("Content-Type"))
			if err != nil || typ != "multipart/related" {
				t.Fatal("missing related part")
			}
			reader = multipart.NewReader(part, params["boundary"])
			part, e = reader.NextPart()
			if e != nil {
				t.Fatal(e)
			}
		}
		b, e := io.ReadAll(part)
		for _, forbidden := range []string{"Test &", "contact@example.invalid", "Form only", "example.invalid/legal", "example.invalid/privacy", "Legal notice", "Privacy policy", "mailto:"} {
			if bytes.Contains(b, []byte(forbidden)) {
				t.Fatalf("%s contains signup-only details: %s", kind, forbidden)
			}
		}
		if !bytes.Contains(b, []byte("Your RSSparrow verification code is")) {
			t.Fatal("missing verification label")
		}
		if kind == "html" && (!bytes.Contains(b, []byte("cid:classic@rssparrow.app")) || bytes.Contains(b, []byte(`src="http`))) {
			t.Fatal("branding")
		}
		if e != nil || !strings.HasPrefix(part.Header.Get("Content-Type"), "text/"+kind) || bytes.Count(b, []byte(code)) != 1 || !bytes.Contains(b, []byte(link)) || !bytes.Contains(b, []byte("10 minutes")) {
			t.Fatal(kind)
		}
	}
	pic, err := reader.NextPart()
	if err != nil || pic.Header.Get("Content-ID") != "<classic@rssparrow.app>" {
		t.Fatal("missing logo")
	}
	cfg, err := png.DecodeConfig(base64.NewDecoder(base64.StdEncoding, pic))
	if err != nil || cfg.Width != 144 || cfg.Height != 144 {
		t.Fatal("invalid logo")
	}
}
func checkCodes312(t *testing.T, db *sql.DB) {
	ctx := context.Background()
	s := Server{db: db, origin: "https://reader.example.org"}
	exec := func(q string, args ...any) {
		if _, e := db.Exec(q, args...); e != nil {
			t.Fatal(e)
		}
	}
	exec("UPDATE settings SET signup=true,local_login=true")
	defer db.Exec("UPDATE settings SET signup=false")
	email := "verification312@example.invalid"
	defer db.Exec("DELETE FROM access_links WHERE address=$1", email)
	challenge := rand.Text()
	code := "012345"
	seed := func() {
		exec("INSERT INTO access_links(kind,address,digest,expires) VALUES('signup-code',$1,$2,now()+interval '10 minutes') ON CONFLICT(kind,address) DO UPDATE SET digest=excluded.digest,expires=excluded.expires", email, signupDigest(challenge, code))
	}
	seed()
	for range 5 {
		if _, e := s.redeemSignupCode(ctx, challenge, "123456"); e == nil {
			t.Fatal("wrong code")
		}
	}
	if _, e := s.redeemSignupCode(ctx, challenge, code); e == nil {
		t.Fatal("attempt limit")
	}
	challenge = rand.Text()
	seed()
	exec("UPDATE access_links SET expires=now()-interval '1 minute' WHERE address=$1", email)
	if _, e := s.redeemSignupCode(ctx, challenge, code); e == nil {
		t.Fatal("expired code")
	}
	challenge = rand.Text()
	seed()
	token, e := s.redeemSignupCode(ctx, challenge, code)
	if e != nil || token == "" {
		t.Fatal("missing ticket", e)
	}
	if _, e = s.redeemSignupCode(ctx, challenge, code); e == nil {
		t.Fatal("replay")
	}
	var found string
	if e = db.QueryRow("SELECT address FROM access_links WHERE kind='signup' AND digest=$1", deviceHash(token)).Scan(&found); e != nil || found != email {
		t.Fatal("wrong address binding", e)
	}
}
