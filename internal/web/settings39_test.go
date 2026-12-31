package web

import (
	"database/sql"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestArchiveDownload(t *testing.T) {
	dir := t.TempDir()
	name := "rssparrow-20261228-080601-v23-ABCDE.dump.age"
	if err := os.WriteFile(filepath.Join(dir, name), []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	if err := sendArchive(w, r, dir, name, 7); err != nil || w.Body.String() != "fixture" || w.Header().Get("Content-Disposition") == "" {
		t.Fatal(err)
	}
	for _, bad := range []string{"../" + name, "identity", "missing", "archive.age"} {
		if sendArchive(w, r, dir, bad, 7) != sql.ErrNoRows {
			t.Fatal(bad)
		}
	}
	if sendArchive(w, r, dir, name, 1) != sql.ErrNoRows {
		t.Fatal("size mismatch")
	}
	link := "rssparrow-20261228-080602-v23-ABCDE.dump.age"
	if err := os.Symlink(name, filepath.Join(dir, link)); err != nil {
		t.Fatal(err)
	}
	if sendArchive(w, r, dir, link, 7) != sql.ErrNoRows {
		t.Fatal("link")
	}
}
