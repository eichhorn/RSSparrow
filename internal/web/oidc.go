package web

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

type identity struct {
	detected                                          atomic.Pointer[string]
	Issuer, ClientID, AdminGroup, UserGroup, Callback string
	Provision                                         bool
	secret                                            string
	client                                            *http.Client
}

func configure(origin string) (*identity, error) {
	issuer := os.Getenv("RSSPARROW_OIDC_ISSUER")
	if issuer == "" {
		return nil, nil
	}
	u, err := url.Parse(issuer)
	p := &identity{Issuer: issuer, ClientID: os.Getenv("RSSPARROW_OIDC_CLIENT_ID"), AdminGroup: os.Getenv("RSSPARROW_OIDC_ADMIN_GROUP"), UserGroup: os.Getenv("RSSPARROW_OIDC_USER_GROUP"), Callback: origin + "/api/v1/oidc/callback", Provision: os.Getenv("RSSPARROW_OIDC_PROVISION") == "true", client: &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" || u.RawQuery != "" || p.ClientID == "" || strings.TrimSpace(p.AdminGroup) == "" || strings.TrimSpace(p.UserGroup) == "" || p.UserGroup == p.AdminGroup {
		return nil, errors.New("invalid OIDC configuration")
	}
	data, err := os.ReadFile(os.Getenv("RSSPARROW_OIDC_SECRET_FILE"))
	p.secret = strings.TrimSpace(string(data))
	if err != nil || p.secret == "" {
		return nil, errors.New("missing OIDC secret file")
	}
	if p.providerName() == "OpenID Connect" {
		go p.detectBrand()
	}
	return p, nil
}

func (p *identity) discover(ctx context.Context) (*oidc.Provider, oauth2.Config, error) {
	provider, err := oidc.NewProvider(ctx, p.Issuer)
	if err != nil {
		return nil, oauth2.Config{}, err
	}
	endpoints := provider.Endpoint()
	var metadata struct {
		JWKS string `json:"jwks_uri"`
	}
	if provider.Claims(&metadata) != nil {
		return nil, oauth2.Config{}, invalid
	}
	for _, raw := range []string{endpoints.AuthURL, endpoints.TokenURL, metadata.JWKS} {
		u, e := url.Parse(raw)
		if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
			return nil, oauth2.Config{}, invalid
		}
	}
	if name := metadataBrand(endpoints, metadata.JWKS); name != "" {
		p.detected.Store(&name)
	}
	return provider, oauth2.Config{ClientID: p.ClientID, ClientSecret: p.secret, Endpoint: endpoints, RedirectURL: p.Callback, Scopes: []string{oidc.ScopeOpenID, "profile", "email"}}, nil
}

func (s *Server) federation(w http.ResponseWriter, r *http.Request) {
	if s.idp == nil || r.Method != "GET" {
		http.NotFound(w, r)
		return
	}
	if !s.logins.allow() {
		http.Error(w, "Try again later", 429)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	ctx = oidc.ClientContext(ctx, s.idp.client)
	if s.exchange(ctx, w, r) != nil {
		http.Redirect(w, r, s.home()+"?login=failed", 303)
	}
}

func (s *Server) exchange(ctx context.Context, w http.ResponseWriter, r *http.Request) error {
	p := s.idp
	cookie := &http.Cookie{Name: "rssparrow_flow", Path: s.mount + "/api/v1/oidc", HttpOnly: true, Secure: strings.HasPrefix(s.origin, "https://"), SameSite: http.SameSiteLaxMode, MaxAge: 300}
	if r.URL.Path == "/api/v1/oidc/start" {
		_, cfg, err := p.discover(ctx)
		if err != nil {
			return err
		}
		state, nonce, key := oauth2.GenerateVerifier(), oauth2.GenerateVerifier(), oauth2.GenerateVerifier()
		cookie.Value = oauth2.GenerateVerifier()
		if _, err = s.db.ExecContext(ctx, "DELETE FROM login_attempts WHERE expires<=now()"); err != nil {
			return err
		}
		_, err = s.db.ExecContext(ctx, "INSERT INTO login_attempts VALUES($1,$2,$3,$4,now()+interval '5 minutes')", state, cookie.Value, nonce, key)
		if err != nil {
			return err
		}
		http.SetCookie(w, cookie)
		http.Redirect(w, r, cfg.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(key)), 303)
		return nil
	}
	flow, err := r.Cookie(cookie.Name)
	q := r.URL.Query()
	if err != nil || q.Get("code") == "" || q.Get("error") != "" {
		return invalid
	}
	var nonce, key string
	err = s.db.QueryRowContext(ctx, "DELETE FROM login_attempts WHERE state=$1 AND browser=$2 AND expires>now() RETURNING nonce,verifier", q.Get("state"), flow.Value).Scan(&nonce, &key)
	if err != nil {
		return err
	}
	cookie.MaxAge = -1
	http.SetCookie(w, cookie)
	provider, cfg, err := p.discover(ctx)
	if err != nil {
		return err
	}
	token, err := cfg.Exchange(ctx, q.Get("code"), oauth2.VerifierOption(key))
	if err != nil {
		return err
	}
	raw, _ := token.Extra("id_token").(string)
	id, err := provider.VerifierContext(ctx, &oidc.Config{ClientID: p.ClientID, SupportedSigningAlgs: []string{oidc.RS256}}).Verify(ctx, raw)
	if err != nil || id.Nonce != nonce || id.Subject == "" || len(id.Subject) > 255 {
		return invalid
	}
	var claims struct {
		Groups     []string `json:"groups"`
		Name       string   `json:"preferred_username"`
		Authorized string   `json:"azp"`
	}
	if id.Claims(&claims) != nil || (len(id.Audience) > 1 || claims.Authorized != "") && claims.Authorized != p.ClientID {
		return invalid
	}
	uid, err := s.provision(ctx, id.Subject, claims.Name, claims.Groups)
	if err != nil {
		return err
	}
	if err = s.issue(w, ctx, uid); err != nil {
		return err
	}
	http.Redirect(w, r, s.home(), 303)
	return nil
}

func (s *Server) provision(ctx context.Context, sub, name string, groups []string) (int64, error) {
	p := s.idp
	role := ""
	if slices.Contains(groups, p.UserGroup) {
		role = "User"
	}
	if slices.Contains(groups, p.AdminGroup) {
		role = "Admin"
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(61732462)"); err != nil {
		return 0, err
	}
	if role == "User" {
		var hasAdmin bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT FROM users WHERE role='Admin')").Scan(&hasAdmin); err != nil {
			return 0, err
		}
		if !hasAdmin {
			return 0, invalid
		}
	}
	var id int64
	var enabled bool
	var previous string
	err = tx.QueryRowContext(ctx, "SELECT id,role,enabled FROM users WHERE issuer=$1 AND subject=$2 FOR UPDATE", p.Issuer, sub).Scan(&id, &previous, &enabled)
	if errors.Is(err, sql.ErrNoRows) {
		if role == "" || !p.Provision {
			return 0, invalid
		}
		name = strings.ToLower(name)
		if !validLogin.MatchString(name) {
			name = "member"
		}
		err = tx.QueryRowContext(ctx, "INSERT INTO users(login,issuer,subject,role,cache_all) VALUES($1,$2,$3,$4,$5) RETURNING id", "oidc:"+name+":"+oauth2.GenerateVerifier()[:12], p.Issuer, sub, role, cacheDefault()).Scan(&id)
	} else if err == nil {
		if !enabled {
			return 0, invalid
		}
		if previous != role {
			if _, err = tx.ExecContext(ctx, "DELETE FROM sessions WHERE owner=$1", id); err != nil {
				return 0, err
			}
			if role == "" {
				if _, err = tx.ExecContext(ctx, "DELETE FROM sync_devices WHERE owner=$1", id); err != nil {
					return 0, err
				}
				if err = tx.Commit(); err != nil {
					return 0, err
				}
				return 0, invalid
			}
			_, err = tx.ExecContext(ctx, "UPDATE users SET role=$1 WHERE id=$2", role, id)
		}
	}
	if err != nil {
		return 0, err
	}
	return id, tx.Commit()
}

// providerName is a display hint only. Never use it to pick endpoints or grant access.
func (p *identity) providerName() string {
	if p == nil {
		return ""
	}
	u, err := url.Parse(p.Issuer)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return "OpenID Connect"
	}
	host := strings.ToLower(u.Hostname())
	domain := func(d string) bool { return host == d || strings.HasSuffix(host, "."+d) }
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	n := len(parts)
	switch {
	case host == "accounts.google.com":
		return "Google"
	case host == "login.microsoftonline.com":
		return "Microsoft Entra ID"
	case domain("auth0.com"):
		return "Auth0"
	case domain("okta.com") || domain("okta-emea.com") || domain("oktapreview.com"):
		return "Okta"
	case n >= 3 && parts[n-3] == "application" && parts[n-2] == "o":
		return "authentik"
	case n >= 2 && parts[n-2] == "realms":
		return "Keycloak"
	}
	if n := p.detected.Load(); n != nil {
		return *n
	}
	return brandFromURL(u)
}
