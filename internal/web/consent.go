package web

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/eichhorn/rssparrow/internal/feeds"
)

func consentLabel(owner, id int64) string { return fmt.Sprintf("feed-consent/%d/%d", owner, id) }

// Zero days means the reader sets no deadline. The browser may still supply
// an earlier publisher expiry, which applies to the whole preference set.
func consentDeadline(days int) time.Time {
	if days == 0 {
		return time.Time{}
	}
	return time.Now().Add(time.Duration(days) * 24 * time.Hour)
}

func (s *Server) saveConsent(ctx context.Context, owner, id int64, feed string, c feeds.Consent, until time.Time) error {
	if !c.Valid() {
		return problem{422, "invalid_consent"}
	}
	sealed, err := sealShare(consentLabel(owner, id), c)
	if err != nil {
		return problem{422, "consent_key"}
	}
	// NULL with encrypted data means unlimited. Removing a preference clears
	// both columns. Existing finite deadlines remain intact until replaced.
	deadline := sql.NullTime{Time: until, Valid: !until.IsZero()}
	result, err := s.db.ExecContext(ctx, `UPDATE feed_subscriptions SET consent_data=$3,consent_until=$4
 WHERE owner=$1 AND id=$2 AND url=$5 AND ($4::timestamptz IS NULL OR $4>now())`, owner, id, sealed, deadline, feed)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil || n != 1 {
		return invalid
	}
	return nil
}

func (s *Server) consent(w http.ResponseWriter, r *http.Request, a actor) error {
	id := resourceID(r)
	ctx := r.Context()
	w.Header().Set("Cache-Control", "no-store")
	if r.Method == "DELETE" {
		return s.raw(w, r, `UPDATE feed_subscriptions SET consent_data=NULL, consent_until=NULL WHERE owner=$1 AND id=$2 RETURNING json_build_object('ok',true)`, a.ID, id)
	}
	var address string
	var sealed []byte
	var until sql.NullTime
	if err := s.db.QueryRowContext(ctx, `SELECT url,consent_data,consent_until FROM feed_subscriptions WHERE owner=$1 AND id=$2`, a.ID, id).Scan(&address, &sealed, &until); err != nil {
		return err
	}
	// Only offer exact HTTPS origins from this user's stored articles. Never accept arbitrary URLs.
	rows, err := s.db.QueryContext(ctx, `SELECT id,url FROM articles WHERE owner=$1 AND feed=$2 AND url LIKE 'https://%' ORDER BY id DESC LIMIT 250`, a.ID, id)
	if err != nil {
		return err
	}
	defer rows.Close()
	hosts := map[string]int64{}
	for rows.Next() {
		var article int64
		var raw string
		if err = rows.Scan(&article, &raw); err != nil {
			return err
		}
		normalized, e := feeds.Normalize(raw)
		if e != nil {
			continue
		}
		u, e := url.Parse(normalized)
		if e == nil && hosts[u.Host] == 0 {
			hosts[u.Host] = article
		}
	}
	if err = rows.Err(); err != nil {
		return err
	}
	if r.Method == "GET" {
		var c feeds.Consent
		var expires int64
		if until.Valid {
			expires = until.Time.Unix()
		}
		active := len(sealed) > 0 && (!until.Valid || until.Time.After(time.Now())) && readShare(consentLabel(a.ID, id), sealed, &c) == nil && c.Valid()
		_, keyErr := appEncryptionKey()
		return jsonOut(w, map[string]any{"browser": browserEnabled(), "hosts": hosts, "host": c.Host, "active": active, "configured": len(sealed) > 0, "until": expires, "available": keyErr == nil})
	}
	var p struct {
		Host   string
		Values map[string]string
		Days   int
	}
	if decode(r, &p) != nil || hosts[p.Host] == 0 || p.Days < 0 || p.Days > 90 {
		return invalid
	}
	c := feeds.Consent{Host: p.Host, Values: p.Values}
	if err := s.saveConsent(ctx, a.ID, id, address, c, consentDeadline(p.Days)); err != nil {
		return err
	}
	return ok(w)
}
