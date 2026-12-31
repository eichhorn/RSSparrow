package web

import (
	"context"
	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var brands = []string{"authentik", "Pocket ID", "Authelia", "ZITADEL", "Keycloak", "Kanidm", "Logto", "Dex", "Apereo CAS", "Casdoor", "Ory Hydra", "Microsoft Entra ID", "Google", "Okta", "Auth0", "OpenID Connect"}

func brandFromURL(u *url.URL) string {
	host := strings.ToLower(u.Hostname())
	for _, pair := range [][2]string{{"zitadel.cloud", "ZITADEL"}, {"logto.app", "Logto"}, {"oryapis.com", "Ory Hydra"}, {"casdoor.com", "Casdoor"}} {
		if host == pair[0] || strings.HasSuffix(host, "."+pair[0]) {
			return pair[1]
		}
	}
	if label, _, _ := strings.Cut(host, "."); label != "" {
		for _, name := range brands[1:11] {
			k := strings.ToLower(strings.ReplaceAll(name, " ", "-"))
			if label == k || label == strings.ReplaceAll(k, "-", "") {
				return name
			}
		}
	}
	p := strings.TrimRight(u.Path, "/")
	switch {
	case strings.HasSuffix(p, "/dex"):
		return "Dex"
	case strings.HasSuffix(p, "/cas/oidc"):
		return "Apereo CAS"
	case strings.Contains(p, "/oauth2/openid/"):
		return "Kanidm"
	}
	return "OpenID Connect"
}
func metadataBrand(e oauth2.Endpoint, jwks string) string {
	a, _ := url.Parse(e.AuthURL)
	t, _ := url.Parse(e.TokenURL)
	j, _ := url.Parse(jwks)
	if a == nil || t == nil || j == nil || a.Host != t.Host || a.Host != j.Host {
		return ""
	}
	for _, rule := range [][3]string{
		{"/api/oidc/authorization", "/api/oidc/token", "Authelia"},
		{"/oauth/v2/authorize", "/oauth/v2/token", "ZITADEL"},
		{"/oidc/auth", "/oidc/token", "Logto"},
		{"/login/oauth/authorize", "/api/login/oauth/access_token", "Casdoor"},
		{"/oauth2/authorise", "/oauth2/token", "Kanidm"},
		{"/dex/auth", "/dex/token", "Dex"},
		{"/cas/oidc/authorize", "/cas/oidc/token", "Apereo CAS"},
		{"/protocol/openid-connect/auth", "/protocol/openid-connect/token", "Keycloak"},
		{"/application/o/authorize", "/application/o/token", "authentik"},
		{"/authorize", "/api/oidc/token", "Pocket ID"},
	} {
		if strings.HasSuffix(strings.TrimRight(a.Path, "/"), rule[0]) && strings.HasSuffix(strings.TrimRight(t.Path, "/"), rule[1]) {
			return rule[2]
		}
	}
	if strings.HasSuffix(a.Path, "/oauth2/auth") && strings.HasSuffix(t.Path, "/oauth2/token") && strings.HasSuffix(j.Path, "/.well-known/jwks.json") {
		return "Ory Hydra"
	}
	return ""
}
func (p *identity) detectBrand() {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	_, _, _ = p.discover(oidc.ClientContext(ctx, p.client))
}
func (p *identity) displayName(label string) string {
	if p == nil {
		return ""
	}
	for _, v := range brands {
		if label == v {
			return v
		}
	}
	return p.providerName()
}
func (s *Server) providerBrand(w http.ResponseWriter, r *http.Request, a actor) error {
	if a.Role != "Admin" {
		return problem{403, "admin_required"}
	}
	if s.idp == nil {
		return invalid
	}
	if r.Method == "PATCH" {
		var body struct{ Label *string }
		if decode(r, &body) != nil || body.Label == nil || (*body.Label != "" && s.idp.displayName(*body.Label) != *body.Label) {
			return invalid
		}
		if _, err := s.db.ExecContext(r.Context(), "UPDATE settings SET oidc_label=$1 WHERE id=1", *body.Label); err != nil {
			return err
		}
		return ok(w)
	}
	var label string
	if err := s.db.QueryRowContext(r.Context(), "SELECT oidc_label FROM settings WHERE id=1").Scan(&label); err != nil {
		return err
	}
	return jsonOut(w, map[string]any{"choices": brands, "label": label, "detected": s.idp.providerName()})
}
