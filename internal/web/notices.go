package web

import (
	"net/http"
	"strconv"
)

func (s *Server) notices(w http.ResponseWriter, r *http.Request, a actor) error {
	ctx := r.Context()
	if r.Method == "POST" {
		var p struct{ ID, Through int64 }
		if decode(r, &p) != nil || p.ID < 0 || p.Through < 0 || (p.ID == 0) == (p.Through == 0) {
			return invalid
		}
		// Rule events remain the source of truth for the older history view.
		_, err := s.db.ExecContext(ctx, `WITH target AS MATERIALIZED (
 SELECT id,event FROM notices WHERE owner=$1 AND kind<>'brief' AND NOT seen AND (id=$2 OR id<=$3)
 ), marked AS (UPDATE rule_events SET seen=true WHERE owner=$1 AND id IN (SELECT event FROM target))
 UPDATE notices SET seen=true WHERE owner=$1 AND id IN (SELECT id FROM target WHERE event IS NULL)`, a.ID, p.ID, p.Through)
		if err != nil {
			return err
		}
	}
	return s.raw(w, r, `SELECT json_build_object('count',count(*),'latest',coalesce(max(id),0),
 'ready',coalesce(max(floor(extract(epoch FROM release_at)*1000)) FILTER(WHERE release_at<=now() AND release_at>now()-interval '1 hour'),0),
 'quiet',notice_allowed_at((SELECT config FROM notice_preferences WHERE owner=$1),now())>now(),
 'subscribed',EXISTS(SELECT FROM push_devices WHERE session_key=$2 AND (rules OR health)))
 FROM notices WHERE owner=$1 AND kind<>'brief' AND NOT seen`, a.ID, a.Key[:])
}

func (s *Server) inbox(w http.ResponseWriter, r *http.Request, a actor) error {
	q := r.URL.Query()
	slot, err := strconv.ParseInt(q.Get("slot"), 10, 64)
	if q.Has("slot") && (err != nil || slot < 1 || slot > 253402300799) {
		return invalid
	}
	before, err := strconv.ParseInt(q.Get("before"), 10, 64)
	if q.Has("before") && (err != nil || before < 1) {
		return invalid
	}
	return s.raw(w, r, `SELECT coalesce(json_agg(t),'[]') FROM (
 SELECT n.id,n.kind,n.seen,n.feed,e.article,e.name,a.title,coalesce(nullif(f.alias,''),f.title) AS source,
 extract(epoch from n.occurred)::bigint AS stamp
 FROM notices n LEFT JOIN rule_events e ON e.id=n.event AND e.owner=n.owner
 LEFT JOIN articles a ON a.id=e.article AND a.owner=n.owner
 LEFT JOIN feeds f ON f.id=coalesce(a.feed,n.feed) AND f.owner=n.owner
 WHERE n.owner=$1 AND n.kind<>'brief' AND ($2::bigint=0 OR n.id<$2) AND (NOT $3 OR NOT n.seen)
 AND ($5::bigint=0 OR (n.cadence IN ('daily','weekly') AND n.release_at=to_timestamp($5::bigint)))
 AND ($4='' OR n.kind=$4 OR ($4='health' AND n.kind IN ('up','down')))
 ORDER BY n.id DESC LIMIT 50)t`, a.ID, before, q.Get("unread") == "1", q.Get("kind"), slot)
}
