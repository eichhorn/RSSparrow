package web

import (
	"github.com/eichhorn/rssparrow/internal/store"
	"testing"
)

func TestWorkflowFilters(t *testing.T) {
	for _, r := range []store.Rule{{Hours: -1}, {Minutes: 1441}, {Access: "unknown"}, {Author: " "}, {Feed: 1, Offline: true, Archive: true}} {
		if _, e := r.Predicate(&[]any{}); e == nil {
			t.Fatal(r)
		}
	}
}
