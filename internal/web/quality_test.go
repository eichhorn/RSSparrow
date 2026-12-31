package web

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

// Run after the shared HTTP fixtures so the original login budget stays intact.
func checkRecovery53(t *testing.T, db *sql.DB) {
	t.Helper()
	s := Server{db: db, origin: "https://reader.example.org"}
	exec := func(q string, args ...any) {
		t.Helper()
		if _, e := db.Exec(q, args...); e != nil {
			t.Fatal(e)
		}
	}
	exec("UPDATE settings SET local_login=true,signup=false,invitations=true,local_policy='optional'")
	defer db.Exec("UPDATE settings SET invitations=false,verify_signup=false,signup=false")
	send := func(route string, p map[string]string, want error) {
		t.Helper()
		data, _ := json.Marshal(p)
		r := httptest.NewRequest("POST", s.origin+"/api/v1/"+route, strings.NewReader(string(data)))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		var e error
		if route == "register" {
			e = s.register(w, r)
		} else {
			e = s.recover43(w, r)
		}
		if e != want {
			t.Fatalf("%s: got %v want %v", route, e, want)
		}
	}
	email := "invite53@example.invalid"
	invite := rand.Text()
	account := map[string]string{"login": "invited53", "name": "Pilot test", "password": rand.Text()}
	send("register", account, problem{403, "verification_required"})
	exec("INSERT INTO access_links(digest,kind,address,expires) VALUES($1,'invite',$2,now()-interval '1 minute')", deviceHash(invite), email)
	account["token"] = invite
	send("register", account, invalid)
	exec("UPDATE access_links SET expires=now()+interval '1 minute' WHERE digest=$1", deviceHash(invite))
	send("register", account, nil)
	send("register", account, invalid)
	var id int64
	if e := db.QueryRow("SELECT id FROM users WHERE login='invited53' AND verified_email=$1 AND role='User'", email).Scan(&id); e != nil {
		t.Fatal(e)
	}
	defer db.Exec("DELETE FROM users WHERE id=$1", id)
	reset := rand.Text()
	exec("INSERT INTO access_links(digest,kind,address,account,expires) VALUES($1,'reset',$2,$3,now()+interval '1 minute')", deviceHash(reset), email, id)
	exec("INSERT INTO sync_devices(owner,name,verifier,token_hash)VALUES($1,'fixture', $2,$3)", id, deviceHash(rand.Text()), deviceHash(rand.Text()))
	payload := map[string]string{"token": reset, "kind": "reset", "password": rand.Text()}
	send("recovery", payload, nil)
	send("recovery", payload, invalid)
	var cleared bool
	if e := db.QueryRow("SELECT NOT EXISTS(SELECT FROM sessions WHERE owner=$1) AND NOT EXISTS(SELECT FROM sync_devices WHERE owner=$1)", id).Scan(&cleared); e != nil || !cleared {
		t.Fatal("reset failed to revoke sessions", e)
	}
	exec("UPDATE settings SET signup=true,verify_signup=true")
	delete(account, "token")
	send("register", account, problem{403, "verification_required"})
}
