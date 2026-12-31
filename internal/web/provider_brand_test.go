package web

import (
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/oauth2"
	"testing"
)

func TestDisplayHints310(t *testing.T) {
	for host, name := range map[string]string{"pocket-id.example": "Pocket ID", "authelia.example": "Authelia", "id.zitadel.cloud": "ZITADEL", "kanidm.example": "Kanidm", "tenant.logto.app": "Logto", "id.example/dex": "Dex", "id.example/cas/oidc": "Apereo CAS", "casdoor.example": "Casdoor", "id.oryapis.com": "Ory Hydra", "id.logto.app.invalid": "OpenID Connect", "id.example": "OpenID Connect"} {
		p := &identity{Issuer: "https://" + host}
		if got := p.displayName(""); got != name {
			t.Errorf("%s got %s", host, got)
		}
		for _, v := range brands {
			if p.displayName(v) != v {
				t.Fatal(v)
			}
		}
	}
	e := oauth2.Endpoint{AuthURL: "https://id.example/api/oidc/authorization", TokenURL: "https://id.example/api/oidc/token"}
	if metadataBrand(e, "https://id.example/jwks") != "Authelia" || metadataBrand(e, "https://another.example/jwks") != "" {
		t.Fatal("metadata")
	}
	for _, key := range []string{"RSSPARROW_PRECACHE_DEFAULT", "RSSPARROW_OFFLINE_DEFAULT"} {
		t.Setenv(key, "")
		if !defaultOn(key) {
			t.Fatal(key)
		}
		t.Setenv(key, "false")
		if defaultOn(key) {
			t.Fatal(key)
		}
	}
}
func TestLocalPasswordStorage310(t *testing.T) {
	a, err := bcrypt.GenerateFromPassword([]byte(t.Name()), 12)
	if err != nil {
		t.Fatal(err)
	}
	b, err := bcrypt.GenerateFromPassword([]byte(t.Name()), 12)
	if err != nil || string(a) == string(b) {
		t.Fatal("missing random salt")
	}
	if n, e := bcrypt.Cost(a); e != nil || n != 12 {
		t.Fatal("unexpected work factor")
	}
	if bcrypt.CompareHashAndPassword(a, []byte(t.Name())) != nil || bcrypt.CompareHashAndPassword(a, []byte("different")) == nil {
		t.Fatal("verification")
	}
}
