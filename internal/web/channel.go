package web

import (
	"io/fs"
	"net/http"
	"strings"

	"github.com/eichhorn/rssparrow/internal/release"
)

// Evaluate the actual ServeMux pattern after mount stripping and routing.
func demoAllowed(pattern string) bool {
	switch pattern {
	case "GET /", "GET /api/v1/public", "GET /api/v1/icon/{kind}":
		return true
	case "GET /api/v1/instapaper/callback", "GET /api/v1/oidc/start", "GET /api/v1/oidc/callback":
		return false
	case "PATCH /api/v1/articles/{id}", "POST /api/v1/articles/{id}/organize", "POST /api/v1/login", "POST /api/v1/logout", "POST /api/v1/auth/step",
		"POST /api/v1/articles/read", "POST /api/v1/articles/undo", "POST /api/v1/articles/organize", "POST /api/v1/articles/visit",
		"POST /api/v1/articles/{id}/activity", "PATCH /api/v1/articles/{id}/position",
		"POST /api/v1/articles/{id}/opened", "POST /api/v1/notifications", "PATCH /api/v1/me":
		return true
	}
	return strings.HasPrefix(pattern, "GET /api/v1/") && !strings.Contains(pattern, "/admin/") &&
		!strings.Contains(pattern, "/backups") && !strings.Contains(pattern, "/portable")
}

func releaseAssets(files fs.FS) (fs.FS, error) {
	out := mountedFS{files, make(map[string]mountedInfo)}
	for _, name := range []string{"index.html", "settings.js"} {
		info, err := fs.Stat(files, name)
		if err != nil {
			return nil, err
		}
		data, err := fs.ReadFile(files, name)
		if err != nil {
			return nil, err
		}
		badge := ""
		if release.Channel() != "stable" {
			title := "Release channel"
			if release.Channel() == "demo" {
				title = "Shared demo. Data and settings reset daily. Do not enter personal information."
			}
			badge = `<small class="releaseBadge" title="` + title + `">` + release.Channel() + `</small>`
		}
		content := strings.NewReplacer("<!--releaseBadge-->", badge, "__RELEASE_VERSION__", release.Version, "__RELEASE_CHANNEL__", release.Channel()).Replace(string(data))
		out.changed[name] = mountedInfo{info, []byte(content)}
	}
	return out, nil
}

func demoDenied(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusForbidden)
	_ = jsonOut(w, map[string]string{"error": "demo_restricted"})
}
