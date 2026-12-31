package web

import (
	"strings"
	"testing"
	"time"
)

func TestSearchSyntax(t *testing.T) {
	bind := func(any) string { return "$1" }
	for _, q := range []string{"", "after:2026-02-31", "is:invalid", "x OR", "AND y", "x AND OR y", "()", "(a", "a)", "-", "title:", `"missing`, "reading-time:>0", "has:video", strings.Repeat("x ", 66)} {
		if _, err := searchWhere(q, "UTC", bind); err == nil {
			t.Errorf("accepted %q", q)
		}
	}
	for _, q := range []string{`(docker OR "home assistant") is:unread -beta`, `feed:"Daily News" tag:Tech`, "published:>now-1d is:updated", "title:Go AND NOT has:image", "is:starred reading-time:<=5", "before:2027-01-01"} {
		if _, err := searchWhere(q, "UTC", bind); err != nil {
			t.Errorf("rejected %q", q)
		}
	}
	sql, err := searchWhere(`"user's phrase" OR title:test -excluded`, "UTC", bind)
	if err != nil || strings.Contains(sql, "user") || !strings.Contains(sql, "phraseto_tsquery") || !strings.Contains(sql, " AND NOT ") {
		t.Fatal(sql)
	}
}

func TestSearchDateZone(t *testing.T) {
	var got any
	bind := func(v any) string { got = v; return "$1" }
	if _, err := searchWhere("after:2026-03-30", "Europe/Berlin", bind); err != nil || got != time.Date(2026, 3, 29, 22, 0, 0, 0, time.UTC).Unix() {
		t.Fatal(got, err)
	}
	if _, err := searchWhere("before:2026-03-30", "../unknown", bind); err == nil {
		t.Fatal("invalid zone")
	}
}
