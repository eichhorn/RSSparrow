package web

import "net/http"

func (s *Server) versions(w http.ResponseWriter, r *http.Request, a actor) error {
	if r.Method == "POST" {
		var p struct{ Edition int64 }
		if decode(r, &p) != nil || p.Edition < 1 {
			return invalid
		}
		_, err := s.db.ExecContext(r.Context(), "UPDATE articles SET opened_edition=edition WHERE owner=$1 AND id=$2 AND edition=$3 AND opened_edition IS DISTINCT FROM edition", a.ID, resourceID(r), p.Edition)
		if err != nil {
			return err
		}
		return ok(w)
	}
	return s.raw(w, r, `SELECT json_build_object('items',(
 SELECT json_agg(t ORDER BY t.edition) FROM (
 SELECT v.edition,v.title,v.content,extract(epoch from v.observed)::bigint stamp
 FROM article_versions v WHERE v.article=a.id AND v.edition>=a.edition-u.history_limit
 AND v.replaced>now()-make_interval(days=>u.history_days)
 UNION ALL SELECT a.edition,a.title,a.content,extract(epoch from a.edition_at)::bigint
 ) t)) FROM articles a JOIN users u ON u.id=a.owner WHERE a.owner=$1 AND a.id=$2`, a.ID, resourceID(r))
}

func (s *Server) versionSettings(w http.ResponseWriter, r *http.Request, a actor) error {
	if r.Method == "GET" {
		return s.raw(w, r, `SELECT json_build_object('enabled',keep_history,'days',history_days,'limit',history_limit,
 'reopen',reopen_updates,'spacing',ignore_spacing,'overrides',(SELECT json_object_agg(id,keep_history) FROM feed_subscriptions WHERE owner=$1 AND keep_history IS NOT NULL)) FROM users WHERE id=$1`, a.ID)
	}
	if r.PathValue("id") != "" {
		var p struct{ Mode string }
		if decode(r, &p) != nil || (p.Mode != "default" && p.Mode != "on" && p.Mode != "off") {
			return invalid
		}
		return s.raw(w, r, `UPDATE feed_subscriptions SET keep_history=CASE WHEN $3::text='default' THEN NULL ELSE $3='on' END WHERE owner=$1 AND id=$2 RETURNING json_build_object('ok',true)`, a.ID, resourceID(r), p.Mode)
	}
	var p struct {
		Enabled, Reopen, Spacing *bool
		Days, Limit              int
	}
	if decode(r, &p) != nil || p.Enabled == nil || p.Reopen == nil || p.Spacing == nil || p.Days < 1 || p.Days > 365 || p.Limit < 1 || p.Limit > 30 {
		return invalid
	}
	_, err := s.db.ExecContext(r.Context(), `UPDATE users SET keep_history=$2,history_days=$3,history_limit=$4,reopen_updates=$5,ignore_spacing=$6 WHERE id=$1`, a.ID, p.Enabled, p.Days, p.Limit, p.Reopen, p.Spacing)
	if err != nil {
		return err
	}
	return ok(w)
}
