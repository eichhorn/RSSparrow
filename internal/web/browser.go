package web

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/eichhorn/rssparrow/internal/feeds"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"time"
)

const browserSocket = "/ipc/browser.sock"

func browserEnabled() bool { return os.Getenv("RSSPARROW_BROWSER") == "1" }

var browserHTTP = &http.Client{Timeout: 34 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }, Transport: &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
	return new(net.Dialer).DialContext(ctx, "unix", browserSocket)
}}}
var sessionPattern = regexp.MustCompile("^[a-f0-9-]{36}$")

type preference struct {
	Name, Value string
	Expires     float64
}
type screen struct {
	Status, Image string
	Cookies       []preference
}

func browserCall(ctx context.Context, payload map[string]any) (screen, error) {
	var view screen
	b, _ := json.Marshal(payload)
	req, _ := http.NewRequestWithContext(ctx, "POST", "http://browser/", bytes.NewReader(b))
	res, e := browserHTTP.Do(req)
	if e != nil {
		return view, e
	}
	defer res.Body.Close()
	e = json.NewDecoder(io.LimitReader(res.Body, 2<<20)).Decode(&view)
	return view, e
}
func browserPreferences(host string, cookies []preference, until time.Time) (feeds.Consent, time.Time) {
	c := feeds.Consent{Host: host, Values: map[string]string{}}
	for _, cookie := range cookies {
		if len(c.Values) >= 3 {
			break
		}
		if _, ok := c.Values[cookie.Name]; ok {
			continue
		}
		c.Values[cookie.Name] = cookie.Value
		if !c.Valid() {
			delete(c.Values, cookie.Name)
			continue
		}
		if cookie.Expires > 0 && int64(cookie.Expires) < until.Unix() {
			until = time.Unix(int64(cookie.Expires), 0)
		}
	}
	return c, until
}
func (s *Server) browser(w http.ResponseWriter, r *http.Request, a actor) error {
	if !browserEnabled() {
		return problem{404, "disabled"}
	}
	w.Header().Set("Cache-Control", "no-store")
	var p struct {
		Session, Op, Host string
		Article           int64
		X, Y, Days        int
	}
	if decode(r, &p) != nil || !sessionPattern.MatchString(p.Session) || p.X < 0 || p.X >= 960 || p.Y < 0 || p.Y >= 720 || p.Days < 1 || p.Days > 90 {
		return invalid
	}
	switch p.Op {
	case "open", "click", "up", "down", "refresh", "close", "test", "save":
	default:
		return invalid
	}
	ctx := r.Context()
	id := resourceID(r)
	var raw, feed string
	if e := s.db.QueryRowContext(ctx, "SELECT a.url,f.url FROM articles a JOIN feed_subscriptions f ON f.owner=a.owner AND f.id=a.feed WHERE a.owner=$1 AND a.feed=$2 AND a.id=$3", a.ID, id, p.Article).Scan(&raw, &feed); e != nil {
		return e
	}
	normalized, e := feeds.Normalize(raw)
	if e != nil {
		return invalid
	}
	u, e := url.Parse(normalized)
	if e != nil || u.Scheme != "https" || u.Host != p.Host {
		return invalid
	}
	op := p.Op
	if op == "save" || op == "test" {
		op = "collect"
	}
	payload := map[string]any{"op": op, "url": normalized, "x": p.X, "y": p.Y, "key": fmt.Sprintf("%d/%d/%d/%s", a.ID, id, p.Article, p.Session)}
	reply := func(status string) error { return jsonOut(w, map[string]string{"status": status}) }
	view, e := browserCall(ctx, payload)
	if e != nil {
		return reply("unavailable")
	}
	if op != "collect" || view.Status != "collected" {
		return jsonOut(w, map[string]string{"status": view.Status, "image": view.Image})
	}
	if len(view.Cookies) == 0 {
		return reply("missing")
	}
	select {
	case extractionSlots <- struct{}{}:
		defer func() { <-extractionSlots }()
	default:
		return reply("busy")
	}
	var hints []string
	_, _ = feeds.ProbeText(ctx, normalized, feeds.Consent{}, &hints)
	selected := declaredPreferences(view.Cookies, hints)
	if len(selected) == 0 {
		selected = view.Cookies
	}
	c, until := browserPreferences(u.Host, selected, time.Now().Add(time.Duration(p.Days)*24*time.Hour))
	if !c.Valid() || !until.After(time.Now()) {
		return reply("missing")
	}
	_, e = feeds.FullTextWithConsent(ctx, normalized, c)
	if e == feeds.ErrConsent {
		return reply("blocked")
	}
	if e != nil {
		return reply("failed")
	}
	if p.Op == "test" {
		return reply("verified")
	}
	sealed, e := sealShare(consentLabel(a.ID, id), c)
	if e != nil {
		return problem{422, "consent_key"}
	}
	result, e := s.db.ExecContext(ctx, "UPDATE feed_subscriptions SET consent_data=$3,consent_until=$4 WHERE owner=$1 AND id=$2 AND url=$5", a.ID, id, sealed, until, feed)
	if e != nil {
		return e
	}
	if n, _ := result.RowsAffected(); n != 1 {
		return invalid
	}
	payload["op"] = "close"
	_, _ = browserCall(ctx, payload)
	return reply("saved")
}

// Prefer names declared on the publisher's consent screen. The first cookies
// returned by Chromium can instead belong to a generic consent manager.
func declaredPreferences(cookies []preference, names []string) []preference {
	var selected []preference
	for _, name := range names {
		for _, c := range cookies {
			if c.Name == name {
				selected = append(selected, c)
				break
			}
		}
	}
	return selected
}
