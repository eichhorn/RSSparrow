package web

import (
	"crypto/rand"
	"encoding/hex"
	"net/mail"
	"os"
	"path/filepath"
	"testing"
)

func TestFirstRunSource(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "value")
	t.Setenv("RSSPARROW_ADMIN_USER", "admin")
	t.Setenv("RSSPARROW_ADMIN_USER_FILE", f)
	if v, e := initialValue("RSSPARROW_ADMIN_USER"); v != "" || e != nil {
		t.Fatal("missing file must lead to setup")
	}
	var buf [24]byte
	if _, e := rand.Read(buf[:]); e != nil {
		t.Fatal(e)
	}
	v := hex.EncodeToString(buf[:])
	if e := os.WriteFile(f, []byte(v+"\n"), 0600); e != nil {
		t.Fatal(e)
	}
	if s, e := initialValue("RSSPARROW_ADMIN_USER"); s != v || e != nil {
		t.Fatal("file precedence")
	}
	t.Setenv("RSSPARROW_SETUP_LOOPBACK", "127.0.0.1")
	if !(&Server{origin: "https://reader.example.org"}).setupCodeRequired() {
		t.Fatal("remote initial claim")
	}
}
func TestNewsletterRecipient(t *testing.T) {
	h := mail.Header{"To": {"Reader <feeds@example.org>, other@example.org"}, "Delivered-To": {"alias@example.org"}, "From": {"outside@example.org"}}
	if !newsletterRecipient(h, "FEEDS@example.org") || !newsletterRecipient(h, "alias@example.org") || newsletterRecipient(h, "outside@example.org") || newsletterRecipient(h, "eds@example.org") {
		t.Fatal("recipient selection")
	}
}
