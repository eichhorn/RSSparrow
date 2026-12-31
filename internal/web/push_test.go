package web

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

type testRelay55 func(*http.Request) (*http.Response, error)

func (fn testRelay55) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }

func TestPushRequest(t *testing.T) {
	for _, raw := range []string{"http://web.push.apple.com/example", "https://fcm.googleapis.com.example.org/fcm/send/test", "https://localhost/anything", "https://web.push.apple.com:4443/example", "https://x@web.push.apple.com/example", "https://fcm.googleapis.com/admin/test"} {
		if pushURL(raw) {
			t.Fatal(raw)
		}
	}
	k, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	relay := testRelay55(func(r *http.Request) (*http.Response, error) {
		if r.Body != nil || r.Method != "POST" || r.Header.Get("TTL") != "600" {
			t.Fatal("unexpected push payload")
		}
		auth := r.Header.Get("Authorization")
		signed := strings.TrimSuffix(strings.TrimPrefix(auth, "vapid t="), ", k="+pushPublic(k))
		token, err := jwt.Parse(signed, func(t *jwt.Token) (any, error) { return &k.PublicKey, nil }, jwt.WithAudience("https://web.push.apple.com"), jwt.WithValidMethods([]string{"ES256"}))
		if err != nil || !token.Valid {
			t.Fatal(err)
		}
		return &http.Response{StatusCode: 201, Body: http.NoBody}, nil
	})
	if relayPush(context.Background(), relay, k, "https://reader.example.org", "https://web.push.apple.com/example") != 201 {
		t.Fatal("unexpected status")
	}
}

func checkPush55(t *testing.T, db *sql.DB, call func(string, string, string, int) string) {
	t.Helper()
	ctx := context.Background()
	exec := func(q string) {
		t.Helper()
		if _, e := db.Exec(q); e != nil {
			t.Fatal(e)
		}
	}
	call("GET", "push", "", 200)
	call("PUT", "push", `{"endpoint":"https://localhost/private","health":true}`, 400)
	call("PUT", "push", `{"endpoint":"https://web.push.apple.com/example","briefs":true}`, 400)
	call("PUT", "push", `{"endpoint":"https://web.push.apple.com/example","health":true}`, 200)
	if strings.Contains(call("GET", "push", "", 200), "apple.com") {
		t.Fatal("endpoint leaked")
	}
	// Simulate an existing device with a pending briefing at upgrade time.
	exec("UPDATE push_devices SET briefs=true,health=false; INSERT INTO notices(owner,kind) VALUES(1,'brief'); UPDATE notices SET cadence='daily' WHERE kind='brief'")
	var queued int
	if err := db.QueryRow("SELECT count(*) FROM push_queue").Scan(&queued); err != nil || queued != 1 {
		t.Fatal("legacy push fixture", err, queued)
	}
	for _, path := range []string{"notifications", "notifications?kind=brief", "notifications/digests"} {
		if body := call("GET", path, "", 200); body != "[]" {
			t.Fatal("retired notice", path, body)
		}
	}
	var counts struct {
		Count, Latest, Ready int64
		Subscribed           bool
	}
	if err := json.Unmarshal([]byte(call("GET", "notifications/count", "", 200)), &counts); err != nil || counts.Count != 0 || counts.Latest != 0 || counts.Ready != 0 || counts.Subscribed {
		t.Fatal("retired notifications in counters", counts, err)
	}
	var config struct{ Device *struct{ Pending int } }
	if err := json.Unmarshal([]byte(call("GET", "push", "", 200)), &config); err != nil || config.Device == nil || config.Device.Pending != 0 {
		t.Fatal("subscription must remain manageable with no pending messages", err)
	}
	if more, err := deliverPush(ctx, db, testRelay55(func(*http.Request) (*http.Response, error) {
		t.Fatal("unexpected legacy push")
		return nil, nil
	}), ""); more || err != nil {
		t.Fatal(more, err)
	}
	call("PUT", "push", `{"endpoint":"https://web.push.apple.com/example","health":true,"briefs":true}`, 200)
	if err := db.QueryRow("SELECT count(*) FROM push_queue").Scan(&queued); err != nil || queued != 0 {
		t.Fatal("legacy push still queued", err, queued)
	}
	exec("DELETE FROM notices WHERE kind='brief'")
	exec("UPDATE feeds SET failures=5,health_alerts=true WHERE id=1; UPDATE feeds SET failures=0 WHERE id=1")
	var list []struct {
		ID   int64
		Kind string
	}
	if e := json.Unmarshal([]byte(call("GET", "notifications?unread=1&kind=health", "", 200)), &list); e != nil || len(list) != 2 || list[0].Kind != "up" || list[1].Kind != "down" {
		t.Fatal(list, e)
	}
	send := func(code int) {
		t.Helper()
		hit := false
		more, e := deliverPush(ctx, db, testRelay55(func(r *http.Request) (*http.Response, error) {
			hit = true
			return &http.Response{StatusCode: code, Body: http.NoBody}, nil
		}), "https://reader.example.org")
		if !more || e != nil || !hit {
			t.Fatal("delivery", more, e)
		}
	}
	checkPlan57(t, db, call)
	send(503)
	exec("UPDATE push_devices SET due=now()")
	send(201)
	var count int
	if e := db.QueryRow("SELECT count(*) FROM push_queue").Scan(&count); e != nil || count != 0 {
		t.Fatal("queue", count, e)
	}
	body, _ := json.Marshal(map[string]int64{"id": list[0].ID})
	call("POST", "notifications", string(body), 200)
	body, _ = json.Marshal(map[string]int64{"through": list[0].ID})
	call("POST", "notifications", string(body), 200)
	if call("GET", "notifications?unread=1&kind=health", "", 200) != "[]" {
		t.Fatal("not dismissed")
	}
	exec("UPDATE push_devices SET due=now(); UPDATE feeds SET failures=5 WHERE id=1")
	send(410)
	if e := db.QueryRow("SELECT count(*) FROM push_devices").Scan(&count); e != nil || count != 0 {
		t.Fatal("expired subscription", count, e)
	}
	exec("UPDATE feeds SET failures=0,health_alerts=false WHERE id=1;DELETE FROM notices WHERE feed=1")
	call("DELETE", "push", "", 200)
	// The Docker browser stage uses its own instance encryption key.
	exec("UPDATE settings SET push_key=NULL")
}
