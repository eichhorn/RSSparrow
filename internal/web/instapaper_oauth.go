package web

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/eichhorn/rssparrow/internal/feeds"
)

const instapaperHost = "https://www.instapaper.com"
const instapaperCallbackPath = "/api/v1/instapaper/callback"

func (s *Server) instapaperReturnURL() string { return s.baseURL() + instapaperCallbackPath }

func (s *Server) startInstapaper(w http.ResponseWriter, r *http.Request, a actor) error {
	ctx := r.Context()
	if !s.limit43(ctx, "instapaper/"+strconv.FormatInt(a.ID, 10), 15) {
		return problem{429, "try_later"}
	}
	app, err := s.instapaperApp(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return problem{409, "not_configured"}
	}
	if err != nil {
		return problem{503, "storage_key"}
	}
	state := rand.Text()
	callback := s.instapaperReturnURL()
	// One pending grant per reader and client revision. Persist only a digest.
	_, err = s.db.ExecContext(ctx, `INSERT INTO sharing_flows(owner,app,session_hash,nonce,verifier,target)
 VALUES($1,$2,$3,$4,'pending',$5) ON CONFLICT(owner,app) DO UPDATE SET
 session_hash=excluded.session_hash,nonce=excluded.nonce,verifier='pending',target=excluded.target,expires=excluded.expires`,
		a.ID, app.Revision, a.Key[:], hex.EncodeToString(deviceHash(state)), callback)
	if err != nil {
		return err
	}
	params := url.Values{"response_type": {"code"}, "client_id": {app.ClientID}, "redirect_uri": {callback}, "state": {state}}
	return jsonOut(w, map[string]string{"url": instapaperHost + "/oauth2/authorize?" + params.Encode()})
}

// Return a first-party document before requiring the SameSite=Strict cookie.
// No code, state or caller-provided URL is interpolated into this document.
func (s *Server) instapaperCallback(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
	fmt.Fprintf(w, `<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Instapaper · RSSparrow</title><script defer src="%s/instapaper-return.js"></script><body><p>Instapaper · RSSparrow</p><noscript>Enable JavaScript to complete the connection.</noscript></body></html>`, s.mount)
}

func (s *Server) finishInstapaper(w http.ResponseWriter, r *http.Request, a actor) error {
	var p struct{ State, Code, Error string }
	if decode(r, &p) != nil {
		return invalid
	}
	result := func(v string) error { return jsonOut(w, map[string]string{"result": v}) }
	if p.State == "" || len(p.State) > 128 {
		return result("expired")
	}
	ctx := r.Context()
	digest := hex.EncodeToString(deviceHash(p.State))
	callback := s.instapaperReturnURL()
	var revision int64
	// Consume once before any provider I/O. Never hold a transaction open
	// while awaiting an external service. A newer connection invalidates this one.
	err := s.db.QueryRowContext(ctx, `UPDATE sharing_flows SET verifier='exchanging'
 WHERE owner=$1 AND session_hash=$2 AND nonce=$3 AND target=$4 AND expires>now()
 AND verifier='pending' AND app=(SELECT revision FROM sharing_apps WHERE service=$5)
 RETURNING app`, a.ID, a.Key[:], digest, callback, instapaperService).Scan(&revision)
	if errors.Is(err, sql.ErrNoRows) {
		return result("expired")
	}
	if err != nil {
		return err
	}
	pending := true
	defer func() {
		if pending {
			clean, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
			defer cancel()
			_, _ = s.db.ExecContext(clean, "DELETE FROM sharing_flows WHERE owner=$1 AND app=$2 AND nonce=$3", a.ID, revision, digest)
		}
	}()
	if p.Error == "access_denied" {
		return result("denied")
	}
	if p.Error != "" || p.Code == "" || len(p.Code) > 4096 {
		return result("failed")
	}
	app, err := s.instapaperApp(ctx)
	if err != nil || app.Revision != revision {
		return result("expired")
	}
	link, err := s.instapaper.exchange(ctx, app, callback, p.Code)
	if err != nil {
		return result("failed")
	}
	// Disconnect, sign-out or a new connection during the exchange wins.
	err = s.commitInstapaper(ctx, a, digest, link)
	if errors.Is(err, sql.ErrNoRows) {
		return result("expired")
	}
	if err != nil {
		return err
	}
	pending = false
	return result("connected")
}

func (s *Server) commitInstapaper(ctx context.Context, a actor, digest string, link instapaperLink) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var owner int64
	err = tx.QueryRowContext(ctx, `DELETE FROM sharing_flows f
 WHERE f.owner=$1 AND f.app=$2 AND f.nonce=$3 AND f.session_hash=$4 AND f.verifier='exchanging' AND f.expires>now()
 AND EXISTS(SELECT FROM sessions s JOIN users u ON u.id=s.owner WHERE s.digest=f.session_hash
 AND s.owner=f.owner AND s.expires>now() AND u.enabled AND (u.issuer IS NOT NULL OR (SELECT local_login FROM settings)))
 RETURNING f.owner`, a.ID, link.Revision, digest, a.Key[:]).Scan(&owner)
	if err != nil {
		return err
	}
	if err = writeInstapaperLink(ctx, tx, owner, link); err != nil {
		return err
	}
	return tx.Commit()
}

var errInstapaper = errors.New("Instapaper authorization failed")

// Instapaper API v2 uses four form fields for the exchange and JSON for /me.
// Keep the two requests on the documented endpoints even on 30x responses.
func (relay instapaperRelay) exchange(ctx context.Context, app instapaperClient, callback, code string) (instapaperLink, error) {
	var link instapaperLink
	if relay.transport == nil {
		return link, errInstapaper
	}
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	client := http.Client{Transport: relay.transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	fetch := func(req *http.Request, dst any) error {
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", feeds.UserAgent)
		resp, err := client.Do(req)
		if err != nil {
			return errInstapaper
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return errInstapaper
		}
		raw, err := io.ReadAll(io.LimitReader(resp.Body, 65537))
		if err != nil || len(raw) > 65536 || json.Unmarshal(raw, dst) != nil {
			return errInstapaper
		}
		return nil
	}
	form := url.Values{"client_id": {app.ClientID}, "client_secret": {app.ClientSecret}, "redirect_uri": {callback}, "code": {code}}
	req, err := http.NewRequestWithContext(ctx, "POST", instapaperHost+"/oauth2/token", strings.NewReader(form.Encode()))
	if err != nil {
		return link, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var grant struct {
		Token string `json:"access_token"`
		Type  string `json:"token_type"`
		User  struct{ ID int64 }
	}
	if fetch(req, &grant) != nil || !strings.EqualFold(grant.Type, "Bearer") || len(grant.Token) > 4096 || !instapaperBearer.MatchString(grant.Token) {
		return link, errInstapaper
	}
	req, err = http.NewRequestWithContext(ctx, "GET", instapaperHost+"/api/2/me", nil)
	if err != nil {
		return link, err
	}
	req.Header.Set("Authorization", "Bearer "+grant.Token)
	var profile struct {
		ID       int64
		Username string
	}
	if fetch(req, &profile) != nil || profile.ID <= 0 || (grant.User.ID != 0 && profile.ID != grant.User.ID) || strings.TrimSpace(profile.Username) == "" || len(profile.Username) > 512 {
		return link, errInstapaper
	}
	return instapaperLink{ID: profile.ID, Username: profile.Username, Token: grant.Token, Revision: app.Revision}, nil
}
