package web

import (
	"database/sql"
	"errors"
	"github.com/lib/pq"
	"net/http"
	"slices"
)

// Moving a sidebar row edits only its membership. Changing an alias or
// re-fetching the entire subscription would invalidate unrelated feed data.
func (s *Server) moveFeed(w http.ResponseWriter, r *http.Request, a actor) error {
	var p struct {
		Revision *int64
		From, To *string
	}
	if decode(r, &p) != nil || p.Revision == nil || p.From == nil || p.To == nil || *p.From == *p.To {
		return invalid
	}
	ctx := r.Context()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var revision int64
	var targetExists bool
	err = tx.QueryRowContext(ctx, `SELECT revision, $2='' OR $2=ANY(folders) OR EXISTS
 (SELECT 1 FROM feed_subscriptions f WHERE f.owner=$1 AND $2=ANY(f.folders)) FROM users WHERE id=$1 FOR UPDATE`, a.ID, *p.To).Scan(&revision, &targetExists)
	if err != nil {
		return err
	}
	if revision != *p.Revision {
		return problem{409, "catalog_changed"}
	}
	if !targetExists {
		return invalid
	}
	var existing []string
	id := resourceID(r)
	err = tx.QueryRowContext(ctx, "SELECT folders FROM feed_subscriptions WHERE owner=$1 AND id=$2 FOR UPDATE", a.ID, id).Scan(pq.Array(&existing))
	if errors.Is(err, sql.ErrNoRows) {
		return problem{404, "not_found"}
	}
	if err != nil {
		return err
	}
	if (*p.From == "" && len(existing) != 0) || (*p.From != "" && !slices.Contains(existing, *p.From)) {
		return problem{409, "catalog_changed"}
	}
	next := []string{}
	if *p.To != "" {
		for _, name := range existing {
			if name != *p.From {
				next = append(next, name)
			}
		}
		if !slices.Contains(next, *p.To) {
			next = append(next, *p.To)
		}
	}
	_, err = tx.ExecContext(ctx, "UPDATE feed_subscriptions SET folders=$3 WHERE owner=$1 AND id=$2", a.ID, id, pq.Array(next))
	if err != nil {
		return err
	}
	// Keep the source folder visible even if its last feed was moved.
	err = tx.QueryRowContext(ctx, `UPDATE users SET folders=CASE WHEN $2<>'' AND NOT $2=ANY(folders)
 THEN array_append(folders,$2) ELSE folders END WHERE id=$1 RETURNING revision`, a.ID, *p.From).Scan(&revision)
	if err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	return jsonOut(w, map[string]any{"ok": true, "revision": revision, "groups": next})
}
