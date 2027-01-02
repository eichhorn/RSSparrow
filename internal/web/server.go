package web

import (
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/eichhorn/rssparrow/internal/feeds"

	"github.com/eichhorn/rssparrow/internal/release"
)

//go:embed static/*
var assets embed.FS

type Server struct {
	instapaper instapaperRelay
	setup      bool
	favicons   faviconCache
	images     imageRegistry
	discover   func(context.Context, string) (string, feeds.Result, error)
	idp        *identity
	db         *sql.DB
	origin     string
	mount      string
	dummy      []byte
	logins     *loginWindow
}

type loginWindow struct {
	mu       sync.Mutex
	attempts int
	window   time.Time
}
type problem struct {
	status int
	code   string
}

func (p problem) Error() string { return p.code }

var invalid = problem{400, "invalid_input"}

func decode(r *http.Request, target any) error {
	if strings.Split(r.Header.Get("Content-Type"), ";")[0] != "application/json" {
		return invalid
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(target) != nil || dec.Decode(new(any)) != io.EOF {
		return invalid
	}
	return nil
}
func resourceID(r *http.Request) int64 {
	n, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || n < 1 {
		return 0
	}
	return n
}
func jsonOut(w http.ResponseWriter, data any) error {
	w.Header().Set("Content-Type", "application/json")
	return json.NewEncoder(w).Encode(data)
}
func ok(w http.ResponseWriter) error { return jsonOut(w, map[string]bool{"ok": true}) }
func (s *Server) raw(w http.ResponseWriter, r *http.Request, query string, args ...any) error {
	var data []byte
	if err := s.db.QueryRowContext(r.Context(), query, args...).Scan(&data); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json")
	_, err := w.Write(data)
	return err
}

type endpoint func(http.ResponseWriter, *http.Request, actor) error

func (s *Server) handle(fn endpoint) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var err error
		var a actor
		if r.Method != "GET" && r.Method != "HEAD" && (fn == nil || strings.Contains(r.Pattern, "/admin/") || strings.Contains(r.Pattern, "/sessions/") || strings.Contains(r.Pattern, "/verify-email")) {
			defer func() { s.audit(a.ID, r.Pattern, resourceID(r), err == nil) }()
		}
		if fn == nil {
			err = s.login(w, r)
		} else {
			a, err = s.session(r)
			if err == nil {
				err = fn(w, r, a)
			}
		}
		if err == nil {
			return
		}
		var choices *feeds.Choices
		if errors.As(err, &choices) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnprocessableEntity)
			_ = jsonOut(w, map[string]any{"error": "choose_feed", "choices": choices.Items})
			return
		}
		p := problem{500, "internal_error"}
		if errors.Is(err, sql.ErrNoRows) {
			p = problem{404, "not_found"}
		} else if !errors.As(err, &p) {
			log.Printf("request failed %s (%T)", r.Pattern, err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(p.status)
		_ = jsonOut(w, map[string]string{"error": p.code})
	}
}

func New(db *sql.DB, origin string) (http.Handler, error) {
	return newServer(db, origin, feeds.Discover)
}

// Additional browser origins must be explicit HTTPS DNS names, never request headers.
var additionalOrigin = regexp.MustCompile(`^https://[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?([.][a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)+$`)

func newServer(db *sql.DB, origin string, discover func(context.Context, string) (string, feeds.Result, error)) (http.Handler, error) {
	u, err := url.Parse(origin)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" ||
		(u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1"))) {
		return nil, errors.New("invalid RSSPARROW_ORIGIN")
	}
	aliases := []struct{ key, origin, mount string }{
		{"RSSPARROW_ADDITIONAL_ORIGIN", os.Getenv("RSSPARROW_ADDITIONAL_ORIGIN"), ""},
		{"RSSPARROW_DEMO_ORIGIN", os.Getenv("RSSPARROW_DEMO_ORIGIN"), "/demo"},
	}
	seen := map[string]bool{strings.ToLower(u.Hostname()): true}
	for _, alias := range aliases {
		if alias.origin == "" {
			continue
		}
		host := strings.TrimPrefix(alias.origin, "https://")
		if !additionalOrigin.MatchString(alias.origin) || len(host) > 253 || u.Scheme != "https" || seen[host] {
			return nil, errors.New("invalid " + alias.key)
		}
		seen[host] = true
	}
	dummy, err := hashPassword(nil)
	if err != nil {
		return nil, err
	}
	s := &Server{instapaper: defaultInstapaperRelay(), discover: discover, db: db, origin: origin, dummy: dummy, logins: &loginWindow{}}
	s.idp, err = configure(origin)
	if err != nil {
		return nil, err
	}
	if err = s.initAdmin(context.Background()); err != nil {
		return nil, err
	}
	primary, err := s.routes(u.Host)
	if err != nil || len(seen) == 1 {
		return primary, err
	}

	// Only the primary can bootstrap an admin. All hosts share the login budget.
	handlers := make(map[string]http.Handler)
	for _, alias := range aliases {
		if alias.origin == "" {
			continue
		}
		host := strings.TrimPrefix(alias.origin, "https://")
		other := &Server{instapaper: s.instapaper, discover: discover, db: db, origin: alias.origin, mount: alias.mount, dummy: dummy, logins: s.logins}
		other.idp, err = configure(other.baseURL())
		if err != nil {
			return nil, err
		}
		handlers[host], err = other.routes(host)
		if err != nil {
			return nil, err
		}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if h := handlers[strings.ToLower(r.Host)]; h != nil {
			h.ServeHTTP(w, r)
			return
		}
		primary.ServeHTTP(w, r)
	}), nil
}

// Browser Origin and WebAuthn checks use s.origin without the path.
func (s *Server) baseURL() string { return s.origin + s.mount }

func (s *Server) home() string {
	if s.mount != "" {
		return s.mount
	}
	return "/"
}

// Keep the bare mount in the address bar. Reject ambiguous paths before the
// root mux can redirect them outside the mount. Leave the query untouched.
func (s *Server) insideMount(r *http.Request) *http.Request {
	p := r.URL.Path
	if (p != s.mount && !strings.HasPrefix(p, s.mount+"/")) ||
		path.Clean(p) != strings.TrimSuffix(p, "/") || strings.Contains(p, "\\") ||
		(r.URL.RawPath != "" && !strings.HasPrefix(r.URL.RawPath, s.mount+"/")) {
		return nil
	}
	req := r.Clone(r.Context())
	req.URL.Path = strings.TrimPrefix(p, s.mount)
	req.URL.RawPath = strings.TrimPrefix(r.URL.RawPath, s.mount)
	if req.URL.Path == "" {
		req.URL.Path = "/"
	}
	return req
}

func (s *Server) routes(host string) (http.Handler, error) {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/setup", s.handle(nil))
	mux.HandleFunc("GET /api/v1/filtering", s.handle(s.filtering))
	mux.HandleFunc("PATCH /api/v1/filtering", s.handle(s.filtering))
	mux.HandleFunc("DELETE /api/v1/library-options/cache", s.handle(s.clearExtracts))
	mux.HandleFunc("GET /api/v1/library-options", s.handle(s.libraryOptions))
	mux.HandleFunc("PATCH /api/v1/library-options", s.handle(s.libraryOptions))
	mux.HandleFunc("GET "+readerBase+"/", s.googleReader)
	mux.HandleFunc("POST "+readerBase+"/", s.googleReader)
	mux.HandleFunc("POST /api/v1/auth/step", s.handle(nil))
	mux.HandleFunc("POST /api/v1/recovery", s.handle(nil))
	mux.HandleFunc("POST /api/v1/register", s.handle(nil))
	mux.HandleFunc("POST /api/v1/login", s.handle(nil))
	mux.HandleFunc("GET /api/v1/oidc/start", s.federation)
	mux.HandleFunc("GET /api/v1/oidc/callback", s.federation)
	mux.HandleFunc("GET /api/v1/public", s.publicConfig)
	mux.HandleFunc("GET /api/v1/instapaper/callback", s.instapaperCallback)
	mux.HandleFunc("GET /api/v1/icon/{kind}", s.icon)
	for pattern, fn := range map[string]endpoint{
		"POST /instapaper/sync": s.requestInstapaperSync,
		"GET /instapaper":       s.instapaperStatus, "DELETE /instapaper": s.disconnectInstapaper,
		"POST /instapaper/connect": s.startInstapaper, "POST /instapaper/finish": s.finishInstapaper,
		"PUT /admin/instapaper": s.configureInstapaper, "DELETE /admin/instapaper": s.configureInstapaper,
		"GET /notifications/schedule": s.schedule, "PUT /notifications/schedule": s.schedule, "GET /notifications/digests": s.digests,
		"GET /notifications": s.inbox, "GET /notifications/count": s.notices, "POST /notifications": s.notices, "POST /push/test": s.testPush, "GET /push": s.push, "PUT /push": s.push, "DELETE /push": s.push,
		"GET /offline":       s.offlineLibrary,
		"POST /offline/{id}": s.offlineSync, "GET /sessions": s.sessionList, "DELETE /sessions/{id}": s.sessionList, "GET /admin/access": s.accessAdmin, "POST /admin/access": s.accessAdmin, "POST /verify-email": s.linkExisting,
		"GET /admin/backups/{id}": s.downloadBackup, "GET /admin/backups": s.backups, "PUT /admin/backups": s.backups, "POST /admin/backups": s.backups, "GET /portable": s.portable, "POST /portable": s.portable,
		"GET /admin/inboxes/{id}": s.newsletterInbox, "PATCH /admin/inboxes/{id}": s.newsletterInbox, "POST /admin/inboxes/{id}/test": s.newsletterInbox, "POST /admin/inboxes/{id}/sync": s.newsletterInbox,
		"GET /newsletter-inbox": s.newsletterInbox, "PATCH /mail": s.mailProfile, "GET /sharing/history/{id}/retry": s.retryMail,
		"POST /newsletters": s.newsletter,
		"GET /releases":     s.releases, "POST /releases/search": s.searchReleases,
		"GET /semantic": s.semantic, "PUT /semantic": s.semantic, "DELETE /semantic": s.semantic, "POST /semantic": s.semantic,
		"GET /admin/ai": s.aiConfig, "PUT /admin/ai": s.aiConfig, "POST /admin/ai/models": s.aiConfig, "GET /ai": s.aiConfig, "PUT /ai": s.aiConfig, "POST /ai/models": s.aiConfig, "DELETE /ai": s.aiConfig, "POST /articles/{id}/ai": s.aiArticle,
		"GET /security": s.securityInfo, "GET /admin/security": s.policy, "PUT /admin/security": s.policy,
		"GET /devices": s.devices, "POST /devices": s.devices, "PATCH /devices/{id}": s.devices, "DELETE /devices/{id}": s.devices,
		"GET /sharing/history": s.history, "DELETE /sharing/history": s.history,
		"GET /admin/mail": s.configureMail, "PATCH /admin/mail": s.configureMail, "POST /admin/mail/test": s.configureMail, "GET /mail": s.shareMail, "POST /articles/{id}/mail": s.shareMail,
		"GET /admin/provider-brand": s.providerBrand, "PATCH /admin/provider-brand": s.providerBrand, "GET /admin/oidc": s.identityConfig, "POST /admin/users": s.createAccount, "PATCH /admin/branding": s.brand,
		"GET /insights": s.insights, "POST /articles/{id}/activity": s.insights,
		"POST /articles/{id}/organize": s.fileArticle, "POST /articles/organize": s.fileGroup,
		"POST /articles/visit":        s.feedVisit,
		"PUT /articles/{id}/separate": s.separate,
		"GET /articles/{id}/versions": s.versions, "POST /articles/{id}/opened": s.versions,
		"GET /versions": s.versionSettings, "PUT /versions": s.versionSettings, "PUT /feeds/{id}/versions": s.versionSettings,
		"POST /rules/run": s.runRule, "GET /rules/tasks": s.tasks, "POST /rules/tasks/{id}": s.tasks, "GET /rules": s.rules, "PUT /rules": s.rules, "POST /rules/preview": s.previewRule,
		"GET /rules/alerts": s.alerts, "POST /rules/alerts": s.alerts,
		"GET /searches": s.searches, "PUT /searches": s.searches,
		"POST /link-card": s.linkCard,
		"GET /priorities": s.priorities, "PUT /priorities": s.priorities, "GET /catalog": s.catalog, "PATCH /catalog": s.catalog, "POST /articles/undo": s.undoReader, "PATCH /articles/{id}/position": s.savePosition, "POST /articles/read": s.articles,
		"GET /me": s.me, "PATCH /me": s.me, "PATCH /me/profile": s.updateProfile, "POST /logout": s.me,
		"GET /admin/users": s.admin, "PATCH /admin/users/{id}": s.admin, "PATCH /admin/instance": s.admin,
		"GET /health/feeds":      s.healthOverview,
		"GET /feeds/{id}/health": s.feedHealth, "PUT /feeds/{id}/health": s.feedHealth, "POST /feeds/{id}/health": s.feedHealth,
		"GET /feeds/{id}/access": s.access, "PUT /feeds/{id}/access": s.access,
		"POST /feeds/{id}/consent/browser": s.browser,
		"GET /feeds/{id}/consent":          s.consent, "POST /feeds/{id}/consent": s.consent, "DELETE /feeds/{id}/consent": s.consent,
		"GET /feeds": s.subscriptions, "POST /feeds": s.subscriptions, "DELETE /feeds/{id}": s.subscriptions,
		"POST /feeds/{id}/move": s.moveFeed, "PATCH /feeds/{id}": s.subscriptions, "POST /feeds/{id}/refresh": s.subscriptions,
		"GET /feeds/{id}/favicon": s.favicon, "GET /feeds/{id}/artwork": s.artwork, "GET /activity": s.activity, "GET /starred.atom": s.starFeed, "GET /articles/{id}/preview": s.preview, "GET /articles/{id}/images/{token}": s.articleImage, "POST /articles/{id}/fulltext": s.fulltext, "GET /articles": s.articles, "GET /articles/{id}": s.articles, "PATCH /articles/{id}": s.articles,
		"GET /opml": s.opml, "POST /opml": s.opml,
	} {
		mux.HandleFunc(strings.Replace(pattern, " /", " /api/v1/", 1), s.handle(fn))
	}
	files, err := fs.Sub(assets, "static")
	if err != nil {
		return nil, err
	}
	if s.mount != "" {
		s.images.mount = s.mount
		files, err = mountedAssets(files, s.mount)
		if err != nil {
			return nil, err
		}
	}
	files, err = releaseAssets(files)
	if err != nil {
		return nil, err
	}
	mux.Handle("GET /", http.FileServer(http.FS(files)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' blob: https:; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
		if s.mount != "" {
			req := s.insideMount(r)
			if req == nil {
				http.NotFound(w, r)
				return
			}
			r = req
		}
		if r.URL.Path == "/healthz/backups" && r.Method == "GET" {
			var healthy bool
			if s.db.QueryRowContext(r.Context(), `SELECT coalesce(heartbeat>now()-interval '2 minutes' AND hours>0 AND EXISTS(SELECT 1 FROM backup_runs WHERE status='verified' AND finished>now()-make_interval(hours=>hours+1)),false) FROM backup_plan`).Scan(&healthy) != nil || !healthy {
				http.Error(w, "unavailable", 503)
				return
			}
			_ = ok(w)
			return
		}
		if r.URL.Path == "/healthz" && r.Method == "GET" {
			var id int
			if s.db.QueryRowContext(r.Context(), "SELECT id FROM settings WHERE id=1").Scan(&id) != nil {
				http.Error(w, "unavailable", 503)
				return
			}
			_ = ok(w)
			return
		}
		nativeReader := strings.HasPrefix(r.URL.EscapedPath(), readerBase+"/") && r.Header.Get("Origin") == "" && r.Method == "POST"
		if !strings.EqualFold(r.Host, host) || (!nativeReader && (r.Method != "GET" && r.Method != "HEAD") && r.Header.Get("Origin") != s.origin) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(403)
			_ = jsonOut(w, map[string]string{"error": "invalid_origin"})
			return
		}
		limit := int64(feeds.Limit)
		if strings.HasPrefix(r.URL.Path, "/api/v1/instapaper") || r.URL.Path == "/api/v1/admin/instapaper" {
			limit = 16 << 10
		}
		if r.URL.Path == "/api/v1/notifications/schedule" {
			limit = 4096
		}
		if r.URL.Path == "/api/v1/portable" {
			limit = 128 << 20
		}
		r.Body = http.MaxBytesReader(w, r.Body, limit)
		if release.Channel() == "demo" {
			_, pattern := mux.Handler(r)
			if !demoAllowed(pattern) {
				demoDenied(w)
				return
			}
		}
		mux.ServeHTTP(w, r)
	}), nil
}

func (s *Server) me(w http.ResponseWriter, r *http.Request, a actor) error {
	switch r.Method {
	case "GET", "HEAD":
		return s.raw(w, r, `SELECT json_build_object('id',u.id,'login',login,'name',display_name,'role',role,'federated',u.issuer IS NOT NULL,
   'ai',EXISTS(SELECT 1 FROM ai_policy g JOIN ai_preferences p ON p.owner=u.id WHERE g.config->>'enabled'='true' AND p.config->>'enabled'='true' AND (p.config->>'own'='false' OR (g.config->>'byok'='true' AND g.config->>'localOnly'='false'))),
 'deviceOffline',$3::boolean,'preferences','{"lang":"en"}'::jsonb || (preferences-'instapaper'),'instance',json_build_object('title',title,'interval',poll_seconds,
   'preset',coalesce(icon_preset,CASE WHEN app_icon IS NULL THEN $2::text ELSE 'custom' END),
   'hasApp',app_icon IS NOT NULL,'hasFav',favicon IS NOT NULL))
   FROM users u CROSS JOIN settings WHERE u.id=$1`, a.ID, defaultIconPreset, defaultOn("RSSPARROW_OFFLINE_DEFAULT"))
	case "PATCH":
		var p preferences
		if decode(r, &p) != nil || !p.valid() {
			return invalid
		}
		p.LegacyInstapaper = false
		data, err := json.Marshal(p)
		if err != nil {
			return err
		}
		if _, err := s.db.ExecContext(r.Context(), "UPDATE users SET preferences=$1::jsonb WHERE id=$2", string(data), a.ID); err != nil {
			return err
		}
	default:
		if _, err := s.db.ExecContext(r.Context(), "DELETE FROM sessions WHERE digest=$1", a.Key[:]); err != nil {
			return err
		}
		s.cookie(w, "", -1)
	}
	return ok(w)
}

func (s *Server) updateProfile(w http.ResponseWriter, r *http.Request, a actor) error {
	var body struct{ Name string }
	if decode(r, &body) != nil {
		return invalid
	}
	name := strings.TrimSpace(body.Name)
	if !validDisplayName(name) {
		return invalid
	}
	if _, err := s.db.ExecContext(r.Context(), "UPDATE users SET display_name=$1 WHERE id=$2", name, a.ID); err != nil {
		return err
	}
	return jsonOut(w, map[string]string{"name": name})
}
