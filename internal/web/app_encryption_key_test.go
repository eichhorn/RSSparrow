package web

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAppEncryptionKeyCompatibility(t *testing.T) {
	dir := t.TempDir()
	legacy := filepath.Join(dir, "mail_key")
	current := filepath.Join(dir, "app_encryption_key")
	if err := os.WriteFile(legacy, make([]byte, 32), 0600); err != nil {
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
}
