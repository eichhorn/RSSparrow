package web

import (
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func checkMoveFeed(t *testing.T, db *sql.DB, a, other actor, article int64) {
	t.Helper()
	var feed, version int64
	if err := db.QueryRow("SELECT feed,revision FROM articles a JOIN users u ON a.owner=u.id WHERE a.id=$1", article).Scan(&feed, &version); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("UPDATE users SET folders=ARRAY['One','Two','Three'] WHERE id=$1", a.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("UPDATE feeds SET folders=ARRAY['One','Three'],alias='Unchanged' WHERE id=$1", feed); err != nil {
		t.Fatal(err)
	}
	s := Server{db: db}
	if err := db.QueryRow("SELECT revision FROM users WHERE id=$1", a.ID).Scan(&version); err != nil {
		t.Fatal(err)
	}
	move := func(user actor, rev int64, from, to string, allowed bool) {
		t.Helper()
		body, _ := json.Marshal(map[string]any{"revision": rev, "from": from, "to": to})
		req := httptest.NewRequest("POST", "/api/v1/feeds/1/move", strings.NewReader(string(body)))
		req.Header.Set("Content-Type", "application/json")
		req.SetPathValue("id", strconv.FormatInt(feed, 10))
		err := s.moveFeed(httptest.NewRecorder(), req, user)
		if (err == nil) != allowed {
			t.Fatalf("unexpected move result %v", err)
		}
	}
	check := func(want string) {
		t.Helper()
		var got string
		if err := db.QueryRow("SELECT folders::text FROM feeds WHERE alias='Unchanged' AND id=$1", feed).Scan(&got); err != nil || got != want {
			t.Fatalf("folders %s, expected %s: %v", got, want, err)
		}
	}
	move(other, 0, "One", "", false)
	move(a, version, "One", "Bogus", false)
	move(a, version, "One", "Two", true)
	check("{Three,Two}")
	move(a, version, "Three", "Two", false)
	move(a, version+1, "Three", "Two", true)
	check("{Two}")
	move(a, version+2, "Two", "", true)
	check("{}")
	move(a, version+3, "", "One", true)
	check("{One}")
}
