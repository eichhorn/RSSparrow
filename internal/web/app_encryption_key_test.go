package web

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

func TestAppEncryptionKeyCompatibility(t *testing.T) {
	dir := t.TempDir()
	legacy := filepath.Join(dir, "mail_key")
	current := filepath.Join(dir, "app_encryption_key")
	if err := os.WriteFile(legacy, append(make([]byte, 30), 13, 10), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("RSSPARROW_MAIL_KEY_FILE", legacy)
	t.Setenv("RSSPARROW_APP_ENCRYPTION_KEY_FILE", "")
	data, err := sealShare("migration", "example")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("RSSPARROW_APP_ENCRYPTION_KEY_FILE", current)
	if _, err := appEncryptionKey(); err == nil {
		t.Fatal("missing explicit key must fail")
	}
	if err := os.Rename(legacy, current); err != nil {
		t.Fatal(err)
	}
	var result string
	if err := readShare("migration", data, &result); err != nil || result != "example" {
		t.Fatal("cannot read legacy data", err)
	}

	raw, err := os.ReadFile(current)
	if err != nil {
		t.Fatal(err)
	}
	encoded := base64.StdEncoding.EncodeToString(raw)
	for _, suffix := range []string{"", "\n", "\r\n"} {
		if err := os.WriteFile(current, []byte(encoded+suffix), 0600); err != nil {
			t.Fatal(err)
		}
		if err := readShare("migration", data, &result); err != nil || result != "example" {
			t.Fatal("base64 migration", err)
		}
	}
	for _, bad := range []string{"", encoded[:43], encoded + "\n\n", encoded[:43] + "!", encoded[:42] + "p=", encoded + " ", base64.StdEncoding.EncodeToString(make([]byte, 33))} {
		if err := os.WriteFile(current, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := appEncryptionKey(); err == nil {
			t.Fatal("accepted malformed key")
		}
	}
}
