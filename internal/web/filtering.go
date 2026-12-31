package web

import (
	"github.com/eichhorn/rssparrow/internal/feeds"
	"github.com/eichhorn/rssparrow/internal/store"
	"net/http"
)

func (s *Server) filtering(w http.ResponseWriter, r *http.Request, a actor) error {
	ctx := r.Context()
	if r.Method == "GET" {
		return s.raw(w, r, `SELECT json_build_object('policy',ad_policy,'cache',cache_all,
 'lists',(SELECT json_agg(json_build_object('id',id,'saved',saved,'failed',failed,'rules',rule_count) ORDER BY id) FROM filter_lists),
 'pending',(SELECT count(*) FROM articles WHERE owner=$1 AND filter_pending),
 'cached',(SELECT count(*) FROM article_extracts x JOIN feeds f ON f.id=x.feed WHERE f.owner=$1 AND x.saved>now()-interval '24 hours'),
 'feeds',(SELECT count(*) FROM feeds WHERE owner=$1 AND NOT paused),
 'checked',(SELECT max(last_ok) FROM feeds WHERE owner=$1))
 FROM users WHERE id=$1`, a.ID)
	}
	var p struct{ Policy string }
	if decode(r, &p) != nil || !feeds.ValidPolicy(p.Policy) {
		return invalid
	}
	if err := store.LoadFilters(ctx, s.db); err != nil {
		return err
	}
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, "UPDATE users SET ad_policy=$1,revision=revision+1 WHERE id=$2", p.Policy, a.ID); e != nil {
		return e
	}
	if _, e = tx.ExecContext(ctx, "UPDATE feeds SET ad_override='inherit' WHERE owner=$1 AND ad_override='inherit' AND ad_policy<>$2", a.ID, p.Policy); e != nil {
		return e
	}
	if e = tx.Commit(); e != nil {
		return e
	}
	return ok(w)
}
