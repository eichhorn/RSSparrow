package web

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/eichhorn/rssparrow/internal/release"
)

func TestReleaseUI(t *testing.T) {
	f, err := fs.Sub(assets, "static")
	if err != nil {
		t.Fatal(err)
	}
	for _, mount := range []string{"", "/demo"} {
		m, e := mountedAssets(f, mount)
		if e != nil {
			t.Fatal(e)
		}
		m, e = releaseAssets(m)
		if e != nil {
			t.Fatal(e)
		}
		ui, e := fs.ReadFile(m, "settings.js")
		if e != nil {
			t.Fatal(e)
		}
		for _, s := range []string{release.Version, release.Channel(), mount + "/agpl.txt", "info@rssparrow.app", "simulated emotional resilience. ❤️", "https://docs.rssparrow.app/", "AGPL-3.0-only"} {
			if !strings.Contains(string(ui), s) {
				t.Error("missing", s)
			}
		}
		if strings.Contains(string(ui), "ko-fi.com") || strings.Contains(string(ui), "__RELEASE_") {
			t.Error("stale About")
		}
		page, e := fs.ReadFile(m, "index.html")
		if e != nil || strings.Contains(string(page), "releaseBadge") != (release.Channel() != "stable") {
			t.Fatal("channel badge")
		}
	}
}
func TestDemoPolicy(t *testing.T) {
	for _, s := range []string{"POST /api/v1/setup", "POST /api/v1/register", "POST /api/v1/feeds", "POST /api/v1/instapaper/connect", "GET /api/v1/instapaper/callback", "GET /api/v1/admin/users", "PATCH /api/v1/admin/instance", "POST /api/v1/devices", "DELETE /api/v1/feeds/{id}", "POST /future", ""} {
		if demoAllowed(s) {
			t.Error("allowed", s)
		}
	}
	for _, s := range []string{"GET /", "GET /api/v1/catalog", "POST /api/v1/login", "PATCH /api/v1/articles/{id}", "POST /api/v1/articles/visit"} {
		if !demoAllowed(s) {
			t.Error("denied", s)
		}
	}
}
