package web

import (
	"testing"
	"time"
)

func TestReminderTime(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, v := range []string{"2026-03-29T02:30", "2025-12-31T23:59", "invalid"} {
		if _, err := reminderTime(v, "Europe/Berlin", now); err == nil {
			t.Fatal(v)
		}
	}
	for _, v := range []struct {
		local string
		hour  int
	}{{"2026-03-28T09:00", 8}, {"2026-03-29T09:00", 7}} {
		x, err := reminderTime(v.local, "Europe/Berlin", now)
		if err != nil || x.UTC().Hour() != v.hour {
			t.Fatal(x, err)
		}
	}
}
