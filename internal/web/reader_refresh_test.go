package web

import (
	"context"
	"database/sql"
	"github.com/eichhorn/rssparrow/internal/store"
	"testing"
)

func TestProviderDisplay(t *testing.T) {
	if (*identity)(nil).providerName() != "" {
		t.Fatal("no provider")
	}
	for issuer, want := range map[string]string{
		"https://sso.example.org/application/o/reader/": "authentik", "https://id.example.org/auth/realms/team": "Keycloak", "https://accounts.google.com": "Google", "https://login.microsoftonline.com/tenant/v2.0": "Microsoft Entra ID", "https://tenant.eu.auth0.com/": "Auth0", "https://tenant.okta.com/oauth2/default": "Okta", "https://notokta.com": "OpenID Connect", "https://accounts.google.com.invalid": "OpenID Connect", "https://id.example.org": "OpenID Connect"} {
		if got := (&identity{Issuer: issuer}).providerName(); got != want {
			t.Errorf("%s: %s", issuer, got)
		}
	}
}
func checkReadingPolicies(t *testing.T, db *sql.DB) {
	t.Helper()
	tx, e := db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	var owner, feed int64
	if e = tx.QueryRow("INSERT INTO users(login,verifier,role) VALUES('cache-check',''::bytea,'User') RETURNING id").Scan(&owner); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 2; i++ {
		if e = tx.QueryRow("INSERT INTO feeds(owner,url,title) VALUES($1,$2,'test') RETURNING id", owner, []string{"https://example.org/a", "https://example.org/b"}[i]).Scan(&feed); e != nil {
			t.Fatal(e)
		}
		if _, e = tx.Exec(`INSERT INTO articles(owner,feed,uid,title,url,content,published,edition_at,starred,wake_at)
 SELECT $1,$2,uuid_send(gen_random_uuid()),CASE WHEN n<=3 THEN 'ANZEIGE: offer' ELSE 'Anzeige ohne Doppelpunkt' END,'https://example.org/'||n,'Body',n,now()-interval '10 days',n=2,CASE WHEN n=3 THEN now()+interval '1 day' END FROM generate_series(1,45) n`, owner, feed); e != nil {
			t.Fatal(e)
		}
	}
	count := func(want int) {
		var got int
		if err := tx.QueryRow("SELECT count(*) FROM preload_targets WHERE owner=$1", owner).Scan(&got); err != nil || got != want {
			t.Fatalf("targets %d want %d %v", got, want, err)
		}
	}
	count(90)
	if _, e = tx.Exec("UPDATE users SET cache_per_feed=4 WHERE id=$1", owner); e != nil {
		t.Fatal(e)
	}
	count(8)
	if _, e = tx.Exec("UPDATE articles SET is_read=true WHERE owner=$1 AND published>2", owner); e != nil {
		t.Fatal(e)
	}
	count(4)
	r := store.Rule{Name: "Promotions", TitleContains: "Anzeige:", Exclude: true, Enabled: true}
	if n, err := store.RunSaved(context.Background(), tx, owner, r); err != nil || n != 2 {
		t.Fatalf("excluded %d %v", n, err)
	}
	count(2)
	var archived int
	if err := tx.QueryRow("SELECT count(*) FROM articles WHERE owner=$1 AND archived AND is_read AND published=1", owner).Scan(&archived); err != nil || archived != 2 {
		t.Fatal(archived, err)
	}
}
