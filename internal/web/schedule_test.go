package web

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
	"time"
)

func TestNoticePlan(t *testing.T) {
	p := noticePlan{"daily", "weekly", "inbox", "Europe/Berlin", true, "22:00", "07:00", "08:00", 1}
	if !p.valid() {
		t.Fatal("valid schedule rejected")
	}
	for _, change := range []func(*noticePlan){
		func(v *noticePlan) { v.Weekday = 0 }, func(v *noticePlan) { v.Start = v.End }, func(v *noticePlan) { v.Clock = "25:00" }, func(v *noticePlan) { v.Zone = "../zone" }, func(v *noticePlan) { v.Health = "never" },
	} {
		bad := p
		change(&bad)
		if bad.valid() {
			t.Fatal(bad)
		}
	}
}

func checkPlan57(t *testing.T, db *sql.DB, call func(string, string, string, int) string) {
	t.Helper()
	plan := noticePlan{"instant", "daily", "", "Europe/Berlin", true, "22:00", "07:00", "06:00", 1}
	data, _ := json.Marshal(plan)
	for _, tc := range []struct{ mode, at, want string }{
		{"instant", "2026-03-28T22:00:00+01:00", "2026-03-29T05:00:00Z"},
		{"instant", "2026-03-29T07:00:00+02:00", "2026-03-29T05:00:00Z"},
		{"daily", "2026-10-24T23:00:00+02:00", "2026-10-25T06:00:00Z"},
		{"weekly", "2026-12-28T08:00:00+01:00", "2027-01-04T06:00:00Z"},
	} {
		var got time.Time
		if e := db.QueryRow("SELECT notice_slot($1,$2,$3)", string(data), tc.mode, tc.at).Scan(&got); e != nil || got.UTC().Format(time.RFC3339) != tc.want {
			t.Fatal(tc, got, e)
		}
	}
	path := "notifications/schedule"
	save := func(rev int, status int) {
		body, _ := json.Marshal(map[string]any{"revision": rev, "config": plan})
		call("PUT", path, string(body), status)
	}
	save(0, 200)
	save(0, 409)
	call("GET", "notifications?slot=-1", "", 400)
	var batches []struct {
		Slot   int64
		Unread int
	}
	if e := json.Unmarshal([]byte(call("GET", "notifications/digests", "", 200)), &batches); e != nil || len(batches) != 1 || batches[0].Unread != 2 {
		t.Fatal(e, batches)
	}
	var items []any
	if e := json.Unmarshal([]byte(call("GET", "notifications?slot="+strconv.FormatInt(batches[0].Slot, 10), "", 200)), &items); e != nil || len(items) != 2 {
		t.Fatal(e, items)
	}
	call("PUT", "push", `{"endpoint":"https://web.push.apple.com/example","health":true,"rules":true}`, 200)
	if more, e := deliverPush(context.Background(), db, testRelay55(func(*http.Request) (*http.Response, error) { t.Fatal("early digest"); return nil, nil }), ""); more || e != nil {
		t.Fatal(more, e)
	}
	plan.Quiet = false
	plan.Health = "instant"
	save(1, 200)
	var queued int
	if e := db.QueryRow("SELECT count(*) FROM push_queue").Scan(&queued); e != nil || queued != 2 {
		t.Fatal(queued, e)
	}
}
