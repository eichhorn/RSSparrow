package web

import (
	"fmt"
	"github.com/eichhorn/rssparrow/internal/feeds"
	"net/http"
)

func subscriberLabel(owner, id int64) string { return fmt.Sprintf("subscriber/%d/%d", owner, id) }
func (s *Server) access(w http.ResponseWriter, r *http.Request, a actor) error {
	id := resourceID(r)
	w.Header().Set("Cache-Control", "no-store")
	if r.Method == "GET" {
		return s.raw(w, r, `SELECT json_build_object('mode',access_mode,'connected',subscriber_data IS NOT NULL,'paid',(SELECT count(*) FROM articles WHERE feed=f.id AND access_state='premium')) FROM feed_subscriptions f WHERE owner=$1 AND id=$2`, a.ID, id)
	}
	var in struct {
		Mode, URL string
		Remove    bool
	}
	if decode(r, &in) != nil {
		return invalid
	}
	switch in.Mode {
	case "all", "highlight", "hide", "subscriber":
	default:
		return invalid
	}
	var feed string
	if e := s.db.QueryRowContext(r.Context(), "SELECT url FROM feed_subscriptions WHERE owner=$1 AND id=$2", a.ID, id).Scan(&feed); e != nil {
		return e
	}
	var data []byte
	if in.URL != "" {
		if in.Mode != "subscriber" || in.Remove || !feeds.PublisherURL(feed, in.URL) {
			return problem{422, "invalid_subscriber_url"}
		}
		var e error
		data, e = sealShare(subscriberLabel(a.ID, id), in.URL)
		if e != nil {
			return problem{422, "subscriber_key"}
		}
	}
	return s.raw(w, r, `UPDATE feed_subscriptions SET access_mode=$3,subscriber_data=CASE WHEN $4 THEN NULL ELSE coalesce($5::bytea,subscriber_data) END WHERE owner=$1 AND id=$2 AND url=$6 RETURNING json_build_object('ok',true)`, a.ID, id, in.Mode, in.Remove || in.Mode != "subscriber", data, feed)
}
