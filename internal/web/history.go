package web

import "net/http"

// Older installations may still contain non-mail events. Clearing or pruning
// the email history must leave those records alone.
func (s *Server) startMailEvent(r *http.Request, a actor) (int64, error) {
	var id int64
	e := s.db.QueryRowContext(r.Context(), `INSERT INTO sharing_events(owner,article,title,service,status)
 SELECT owner,id,left(title,240),'mail','pending' FROM articles WHERE owner=$1 AND id=$2 RETURNING id`, a.ID, resourceID(r)).Scan(&id)
	if e == nil {
		_, _ = s.db.ExecContext(r.Context(), `DELETE FROM sharing_events WHERE id IN
 (SELECT id FROM sharing_events WHERE owner=$1 AND service='mail' ORDER BY id DESC OFFSET 100)`, a.ID)
	}
	return id, e
}

func (s *Server) history(w http.ResponseWriter, r *http.Request, a actor) error {
	if r.Method == "DELETE" {
		_, e := s.db.ExecContext(r.Context(), "DELETE FROM sharing_events WHERE owner=$1 AND service='mail'", a.ID)
		if e != nil {
			return e
		}
		return ok(w)
	}
	return s.raw(w, r, `SELECT coalesce(json_agg(t),'[]') FROM (
 SELECT id,article,title,service,failure,(retry IS NOT NULL AND created>now()-interval '24 hours') AS retryable,
 CASE WHEN status='pending' AND created<now()-interval '2 minutes' THEN 'unknown' ELSE status END AS status,
 extract(epoch from created)::bigint AS stamp FROM sharing_events
 WHERE owner=$1 AND service='mail' ORDER BY id DESC LIMIT 100)t`, a.ID)
}
