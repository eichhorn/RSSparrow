package web

import (
	"path"
	"strings"
	"testing"
)

func TestImageIsolation(t *testing.T) {
	var r imageRegistry
	source := "https://example.org/cover.jpg"
	route := r.register(2, 3)(source)
	token := path.Base(route)
	if strings.Contains(route, "example.org") || r.lookup(2, 3, token) != source || r.lookup(1, 3, token) != "" || r.lookup(2, 4, token) != "" || r.lookup(2, 3, "unknown") != "" {
		t.Fatal("wrong image scope")
	}
}
