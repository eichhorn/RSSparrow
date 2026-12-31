package web

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestMountedAssets(t *testing.T) {
	files, err := fs.Sub(assets, "static")
	if err != nil {
		t.Fatal(err)
	}
	mounted, err := mountedAssets(files, "/demo")
	if err != nil {
		t.Fatal(err)
	}
	read := func(name string) string {
		t.Helper()
		data, err := fs.ReadFile(mounted, name)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	for _, page := range []string{"index.html", "offline.html"} {
		links := regexp.MustCompile(`(?:src|href)="([^"]+)"`).FindAllStringSubmatch(read(page), -1)
		if len(links) == 0 {
			t.Fatalf("no links in %s", page)
		}
		for _, match := range links {
			link := match[1]
			if link == "/demo" || strings.HasPrefix(link, "/demo/api/v1/") || strings.HasPrefix(link, "https://") {
				continue
			}
			name, ok := strings.CutPrefix(link, "/demo/")
			if !ok {
				t.Fatalf("unexpected link in %s: %s", page, link)
			}
			read(name)
		}
	}
	for file, required := range map[string][]string{
		"index.html":  {`src="/demo/app.js"`, `src="/demo/add-feed.js"`, `href="/demo/settings-refresh.css"`, `href="/demo/style.css"`, `href="/demo/api/v1/oidc/start"`},
		"app.js":      {`fetch('/demo/api/v1/'`, `history.replaceState(null,'','/demo')`},
		"commands.js": {`search:'/'`, `href="/demo/api/v1/starred.atom"`},
		"mobile.js":   {`link.startsWith('/demo/api/v1/articles/'`, `register('/demo/sw.js')`, `getRegistration('/demo/')`},
		"notices.js":  {`const reg=await mountedReaderWorker()`},
		"sw.js":       {`u.pathname==='/demo/'`, `'/demo/offline.html'`, `'/demo#notifications'`},
		"settings.js": {`src="/demo/'+id+'.svg"`, `'/demo/notices.txt'`, `'/demo/lucide.txt'`},
		"symbols.js":  {`fetch('/demo/glyphs.json')`},
	} {
		src := read(file)
		for _, value := range required {
			if !strings.Contains(src, value) {
				t.Errorf("%s missing %s", file, value)
			}
		}
	}
	var manifest struct {
		Start string `json:"start_url"`
		Scope string
		Icons []struct{ Src string }
	}
	if err := json.Unmarshal([]byte(read("manifest.webmanifest")), &manifest); err != nil ||
		manifest.Start != "/demo/" || manifest.Scope != "/demo/" ||
		len(manifest.Icons) == 0 || manifest.Icons[0].Src != "/demo/api/v1/icon/app" {
		t.Fatalf("mounted manifest: %+v, %v", manifest, err)
	}
	// FileServer needs a seekable index with its transformed size.
	handler := http.FileServer(http.FS(mounted))
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 200 || w.Body.String() != read("index.html") {
		t.Fatalf("index response mismatch: %d", w.Code)
	}
	original, err := fs.ReadFile(files, "index.html")
	if err != nil || !strings.Contains(string(original), `src="app.js"`) {
		t.Fatal("original origin changed")
	}
}

func TestMountedAssetIsolation(t *testing.T) {
	for _, mount := range []string{"/", "/demo/", "/../demo", "//site", "/a?b", "/a'b"} {
		if _, err := mountedAssets(assets, mount); err == nil {
			t.Errorf("accepted mount %q", mount)
		}
	}
}
