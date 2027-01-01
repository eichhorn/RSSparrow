package web

import (
	"fmt"
	"github.com/eichhorn/rssparrow/internal/feeds"
	"net/http"
	"net/url"
	"time"
)

func consentLabel(owner, id int64) string { return fmt.Sprintf("feed-consent/%d/%d", owner, id) }
func (s *Server) consent(w http.ResponseWriter, r *http.Request, a actor) error {
	id := resourceID(r)
	ctx := r.Context()
	w.Header().Set("Cache-Control", "no-store")
	if r.Method == "DELETE" {
		return s.raw(w, r, `UPDATE feed_subscriptions SET consent_data=NULL, consent_until=NULL WHERE owner=$1 AND id=$2 RETURNING json_build_object('ok',true)`, a.ID, id)
	}
	var address string
	var sealed []byte
	var until int64
	if err := s.db.QueryRowContext(ctx, `SELECT url,consent_data,coalesce(extract(epoch from consent_until)::bigint,0) FROM feed_subscriptions WHERE owner=$1 AND id=$2`, a.ID, id).Scan(&address, &sealed, &until); err != nil {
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
	label := consentLabel(a.ID, id)
	if r.Method == "GET" {
		var c feeds.Consent
		active := until > time.Now().Unix() && len(sealed) > 0 && readShare(label, sealed, &c) == nil && c.Valid()
		_, keyErr := appEncryptionKey()
		return jsonOut(w, map[string]any{"browser": browserEnabled(), "hosts": hosts, "host": c.Host, "active": active, "configured": len(sealed) > 0, "until": until, "available": keyErr == nil})
	}
	var p struct {
		Host   string
		Values map[string]string
		Days   int
	}
	if decode(r, &p) != nil || hosts[p.Host] == 0 || p.Days < 1 || p.Days > 90 {
		return invalid
	}
	c := feeds.Consent{Host: p.Host, Values: p.Values}
	if !c.Valid() {
		return problem{422, "invalid_consent"}
	}
	raw, err := sealShare(label, c)
	if err != nil {
		return problem{422, "consent_key"}
	}
	return s.raw(w, r, `UPDATE feed_subscriptions SET consent_data=$3,consent_until=now()+$4::integer*interval '1 day' WHERE owner=$1 AND id=$2 AND url=$5 RETURNING json_build_object('ok',true)`, a.ID, id, raw, p.Days, address)
}
