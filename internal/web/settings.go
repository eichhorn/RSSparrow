package web

import (
	"bytes"
	"encoding/base64"
	"image/png"
	"net/http"
	"strings"
	"time"
	_ "time/tzdata"
)

type preferences struct {
	FeedOrder   map[string][]int64 `json:"feedOrder,omitempty"`
	FolderOrder []string           `json:"folderOrder,omitempty"`

	LegacyInstapaper bool `json:"instapaper,omitempty"` // Accept older clients without granting consent.
	LinkCards        bool `json:"linkCards"`
	NoQuick          bool `json:"noQuick"`
	NoProgress       bool `json:"noProgress"`
	HideTools        bool `json:"hideTools"`
	NoTop            bool `json:"noTop"`
	NoSelection      bool `json:"noSelection"`
	NoMotion         bool `json:"noMotion"`
	NoSparrow        bool `json:"noSparrow"`

	HideStarred       bool `json:"hideStarred,omitempty"`
	HideReadLater     bool `json:"hideReadLater,omitempty"`
	HideArchive       bool `json:"hideArchive,omitempty"`
	HideNotifications bool `json:"hideNotifications,omitempty"`

	HiddenSites   []string          `json:"hiddenSites"`
	Interests     string            `json:"interests"`
	Noise         bool              `json:"noise"`
	DailyLimit    int               `json:"dailyLimit"`
	Morning       string            `json:"morning"`
	Evening       string            `json:"evening"`
	WakeUnread    bool              `json:"wakeUnread"`
	AIGroups      bool              `json:"aiGroups"`
	NoClusters    bool              `json:"noClusters"`
	Copies        string            `json:"copies"`
	WordStarts    bool              `json:"wordStarts"`
	HighContrast  bool              `json:"highContrast"`
	PlainLinks    bool              `json:"plainLinks"`
	PauseActivity bool              `json:"pauseActivity"`
	Tracking      float64           `json:"tracking"`
	Accent        string            `json:"accent"`
	Formats       map[string]string `json:"formats"`
	RecentIcons   []string          `json:"recentIcons"`
	DateStyle     string            `json:"dateStyle"`
	Clock         string            `json:"clock"`
	Zone          string            `json:"zone"`
	Stamp         string            `json:"stamp"`
	SenderIcons   bool              `json:"senderIcons"`
	HideIcons     bool              `json:"hideIcons"`
	Oldest        bool              `json:"oldest"`
	Recent        bool              `json:"recent"`
	Updates       bool              `json:"updates"`
	SkipConfirm   bool              `json:"skipConfirm"`
	CountTitle    bool              `json:"countTitle"`
	NoSticky      bool              `json:"noSticky"`
	StarFeed      bool              `json:"starFeed"`
	Keys          map[string]string `json:"keys"`
	FolderIcons   map[string]string `json:"folderIcons"`
	Theme         string            `json:"theme"`
	Lang          string            `json:"lang"`
	Sidebar       bool              `json:"sidebar"`
	Compact       bool              `json:"compact"`
	Thumbs        bool              `json:"thumbs"`
	AutoRead      bool              `json:"autoRead"`
	OnlineIcons   bool              `json:"onlineIcons"`
	Measure       int               `json:"measure"`
	Spacing       float64           `json:"spacing"`
	Left          float64           `json:"left"`
	Middle        float64           `json:"middle"`
	Size          int               `json:"size"`
	Font          string            `json:"font"`
	FullText      []int64           `json:"fullText"`
	Excerpts      []int64           `json:"excerpts"`
	Closed        []string          `json:"closed"`
}

func (p *preferences) valid() bool {
	if p.DailyLimit < 0 || p.DailyLimit > 1000 {
		return false
	}
	for _, v := range []string{p.Morning, p.Evening} {
		if v != "" {
			if _, err := time.Parse("15:04", v); err != nil {
				return false
			}
		}
	}
	if p.Copies != "" && p.Copies != "smart" && p.Copies != "off" && p.Copies != "exact" {
		return false
	}
	switch p.DateStyle {
	case "", "auto", "dmy", "mdy", "iso", "short", "long":
	default:
		return false
	}
	switch p.Clock {
	case "", "auto", "h12", "h23":
	default:
		return false
	}
	switch p.Stamp {
	case "", "absolute", "relative", "smart":
	default:
		return false
	}
	if len(p.HiddenSites) > 100 || len(p.Interests) > 512 {
		return false
	}
	for _, site := range p.HiddenSites {
		if len(site) > 128 {
			return false
		}
	}
	if len(p.Zone) > 80 || strings.Contains(p.Zone, "..") || strings.HasPrefix(p.Zone, "/") {
		return false
	}
	if p.Zone != "" {
		if _, err := time.LoadLocation(p.Zone); err != nil {
			return false
		}
	}
	if len(p.Accent) > 16 || len(p.Formats) > 24 || len(p.RecentIcons) > 24 {
		return false
	}
	for _, k := range p.RecentIcons {
		if len(k) > 64 {
			return false
		}
	}
	for k, v := range p.Formats {
		if len(k) > 32 || len(v) > 16 {
			return false
		}
	}
	if len(p.Keys) > 40 || len(p.FolderIcons) > 5000 {
		return false
	}
	for _, v := range p.Keys {
		if len(v) > 48 {
			return false
		}
	}
	for k, v := range p.FolderIcons {
		if len(k) > 2048 || len(v) > 64 {
			return false
		}
	}
	// Folder IDs are derived from names, so they also survive portable imports.
	if len(p.FolderOrder) > 5001 || len(p.FeedOrder) > 5001 {
		return false
	}
	folders := make(map[string]bool, len(p.FolderOrder))
	for _, id := range p.FolderOrder {
		if id == "" || len(id) > 2048 || folders[id] {
			return false
		}
		folders[id] = true
	}
	// Each folder (including Unfiled) may independently rank a subscription.
	for folder, order := range p.FeedOrder {
		if folder == "" || len(folder) > 2048 || len(order) == 0 || len(order) > 5000 {
			return false
		}
		seen := make(map[int64]bool, len(order))
		for _, id := range order {
			if id <= 0 || seen[id] {
				return false
			}
			seen[id] = true
		}
	}
	if p.Font == "" {
		p.Font = "Georgia,serif"
		p.Measure = 720
		p.Size = 18
		p.Spacing = 1.7
		p.Sidebar = true
		p.AutoRead = true
	}
	if p.Closed == nil {
		p.Closed = []string{}
	}
	if p.Excerpts == nil {
		p.Excerpts = []int64{}
	}
	return (p.Lang == "de" || p.Lang == "en") && (p.Theme == "auto" || p.Theme == "light" || p.Theme == "black" || p.Theme == "dark") &&
		p.Tracking >= 0 && p.Tracking <= 0.12 && (p.Font == "Georgia,serif" || p.Font == "system-ui,sans-serif" || p.Font == "Verdana,sans-serif" || p.Font == "Palatino,serif" || p.Font == "ui-monospace,monospace") && p.Measure >= 480 && p.Measure <= 960 && p.Size >= 14 && p.Size <= 26 && p.Spacing >= 1.3 && p.Spacing <= 2.1 && len(p.Closed) <= 5000 && len(p.Excerpts) <= 10000 && len(p.FullText) <= 10000
}
func (s *Server) publicConfig(w http.ResponseWriter, r *http.Request) {
	var title, label string
	var local, signup, verify, sealed, hasAdmin bool
	err := s.db.QueryRowContext(r.Context(), `SELECT title,oidc_label,local_login,signup,verify_signup,setup_closed,
 EXISTS(SELECT FROM users WHERE role='Admin') FROM settings WHERE id=1`).Scan(&title, &label, &local, &signup, &verify, &sealed, &hasAdmin)
	if err != nil {
		http.Error(w, "unavailable", 503)
		return
	}
	_, ready, mailErr := s.signupMail(r.Context())
	verify = verify || ready || mailErr != nil
	open := s.setup && !sealed && local && !hasAdmin
	// Managed installations can only bootstrap through the configured IdP.
	managed := !local && !hasAdmin && s.idp != nil && s.idp.Provision
	_ = jsonOut(w, map[string]any{
		"signupInfo": signupInfo(), "setup": open, "setupOIDC": managed, "codeRequired": open && s.setupCodeRequired(),
		"title": title, "oidc": s.idp != nil, "oidcProvider": s.idp.displayName(label), "local": local, "verify": verify, "signup": hasAdmin && local && signup,
	})
}
func (s *Server) identityConfig(w http.ResponseWriter, r *http.Request, a actor) error {
	if a.Role != "Admin" {
		return problem{403, "admin_required"}
	}
	return jsonOut(w, s.idp)
}
func (s *Server) createAccount(w http.ResponseWriter, r *http.Request, a actor) error {
	if a.Role != "Admin" {
		return problem{403, "admin_required"}
	}
	var p struct {
		Login, Role, Password, Email string
		Confirmed                    bool
	}
	if decode(r, &p) != nil {
		return invalid
	}
	p.Email = strings.ToLower(strings.TrimSpace(p.Email))
	if !p.Confirmed || !addressOK(p.Email) || addLocalUser(r.Context(), s.db, strings.ToLower(p.Login), p.Role, []byte(p.Password), p.Email) != nil {
		return invalid
	}
	return ok(w)
}

// Preset keys are durable. The artwork named Classic Sparrow in the UI is the singing bird.
const defaultIconPreset = "singing-color"

func validPreset(name string) bool {
	name = strings.TrimSuffix(name, "-color")
	return name == "singing" || name == "pane" || name == "rss" || name == "classic"
}

func (s *Server) icon(w http.ResponseWriter, r *http.Request) {
	kind := r.PathValue("kind")
	if kind != "app" && kind != "tab" {
		http.NotFound(w, r)
		return
	}
	var data []byte
	var preset string
	err := s.db.QueryRowContext(r.Context(), `SELECT CASE WHEN $1='tab' AND favicon IS NOT NULL THEN favicon WHEN icon_preset IS NULL THEN app_icon END, coalesce(icon_preset,$2::text) FROM settings WHERE id=1`, kind, defaultIconPreset).Scan(&data, &preset)
	if err != nil {
		http.Error(w, "icon unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	if len(data) == 0 {
		if !validPreset(preset) {
			http.NotFound(w, r)
			return
		}
		svg, e := assets.ReadFile("static/" + preset + ".svg")
		if e != nil {
			http.NotFound(w, r)
			return
		}
		if !strings.HasSuffix(preset, "-color") && (r.URL.Query().Get("theme") == "dark" || r.URL.Query().Get("theme") == "black") {
			svg = []byte(strings.NewReplacer(`fill="black"`, `fill="white"`, `fill="white"`, `fill="black"`).Replace(string(svg)))
		}
		w.Header().Set("Content-Type", "image/svg+xml")
		_, _ = w.Write(svg)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	_, _ = w.Write(data)
}
func iconBytes(raw string) ([]byte, error) {
	if raw == "" {
		return nil, nil
	}
	data, err := base64.StdEncoding.DecodeString(raw)
	if err != nil || len(data) > 524288 {
		return nil, invalid
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width != cfg.Height || cfg.Width < 16 || cfg.Width > 1024 {
		return nil, invalid
	}
	im, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, invalid
	}
	var out bytes.Buffer
	if png.Encode(&out, im) != nil {
		return nil, invalid
	}
	return out.Bytes(), nil
}
func (s *Server) brand(w http.ResponseWriter, r *http.Request, a actor) error {
	if a.Role != "Admin" {
		return problem{403, "admin_required"}
	}
	var p struct {
		Title    string
		Interval int
		App, Fav *string
		Preset   *string
	}
	if decode(r, &p) != nil {
		return invalid
	}
	p.Title = strings.TrimSpace(p.Title)
	if p.Title == "" || len([]rune(p.Title)) > 32 || p.Interval < 300 || p.Interval > 86400 {
		return invalid
	}
	var preset any
	if p.Preset != nil {
		if p.App != nil && (*p.App != "" || *p.Preset == "custom") {
			return invalid
		}
		if validPreset(*p.Preset) {
			preset = *p.Preset
		} else if *p.Preset != "custom" {
			return invalid
		}
	}
	var app, fav []byte
	var err error
	if p.App != nil {
		if app, err = iconBytes(*p.App); err != nil {
			return err
		}
	}
	if p.Fav != nil {
		if fav, err = iconBytes(*p.Fav); err != nil {
			return err
		}
	}
	_, err = s.db.ExecContext(r.Context(), `UPDATE settings SET title=$1,poll_seconds=$2,
 app_icon=CASE WHEN $3 THEN $4::bytea ELSE app_icon END,
 favicon=CASE WHEN $5 THEN $6::bytea ELSE favicon END,
 icon_preset=CASE WHEN $7 THEN $8::text ELSE icon_preset END WHERE id=1`, p.Title, p.Interval, p.App != nil, app, p.Fav != nil, fav, p.Preset != nil || p.App != nil, preset)
	if err != nil {
		return err
	}
	return ok(w)
}
