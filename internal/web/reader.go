package web

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
)

// Lock the original rows before writing flags and an expiring inverse in one statement.
func (s *Server) setFlags(w http.ResponseWriter, r *http.Request, a actor, read, star *bool) error {
	op := rand.Text()
	return s.raw(w, r, `WITH prev AS MATERIALIZED (
 SELECT id,is_read,starred,read_at FROM articles WHERE owner=$3 AND id=$4 FOR UPDATE),
 changed AS (UPDATE articles a SET
 read_at=CASE WHEN $1::boolean AND NOT a.is_read THEN now() WHEN NOT $1::boolean THEN NULL ELSE a.read_at END,
 read_op=CASE WHEN $1::boolean IS NOT NULL AND a.is_read<>$1 THEN $5 ELSE read_op END,
 star_op=CASE WHEN $2::boolean IS NOT NULL AND a.starred<>$2 THEN $5 ELSE star_op END,
 is_read=coalesce($1,a.is_read),starred=coalesce($2,a.starred)
 FROM prev p WHERE a.id=p.id AND a.owner=$3 RETURNING a.id,a.is_read,a.starred,p.read_at,
 CASE WHEN a.is_read<>p.is_read THEN p.is_read END old_read,
 CASE WHEN a.starred<>p.starred THEN p.starred END old_star),
 saved AS (INSERT INTO reader_undo(owner,operation,article,was_read,was_starred,read_time)
 SELECT $3,$5,id,old_read,old_star,read_at FROM changed WHERE old_read IS NOT NULL OR old_star IS NOT NULL RETURNING operation),
 cleanup AS (DELETE FROM reader_undo WHERE expires<=now())
 SELECT json_build_object('is_read',is_read,'starred',starred,'undo',(SELECT operation FROM saved)) FROM changed`, read, star, a.ID, resourceID(r), op)
}
func (s *Server) bulkFlags(w http.ResponseWriter, r *http.Request, a actor, query string, args []any) error {
	op := rand.Text()
	param := "$" + strconv.Itoa(len(args)+1)
	return s.raw(w, r, `WITH changed AS (UPDATE articles SET is_read=true,read_op=`+param+` WHERE owner=$1 AND NOT is_read AND id IN (SELECT id FROM (`+query+`) page) RETURNING id,read_at),
 saved AS (INSERT INTO reader_undo(owner,operation,article,was_read,read_time) SELECT $1,`+param+`,id,false,read_at FROM changed RETURNING operation),
 cleanup AS (DELETE FROM reader_undo WHERE expires<=now())
 SELECT json_build_object('ok',true,'undo',min(operation),'count',count(*)) FROM saved`, append(args, op)...)
}
func (s *Server) undoReader(w http.ResponseWriter, r *http.Request, a actor) error {
	var p struct{ Operation string }
	if decode(r, &p) != nil || len(p.Operation) < 20 || len(p.Operation) > 80 {
		return invalid
	}
	return s.raw(w, r, `WITH prior AS (DELETE FROM reader_undo WHERE owner=$1 AND operation=$2 AND expires>now() RETURNING *),
 restored AS (UPDATE articles a SET
 archived=CASE WHEN a.filing_op=$2 THEN p.old_archive ELSE a.archived END,
 wake_at=CASE WHEN a.filing_op=$2 THEN p.old_wake ELSE a.wake_at END,
 wake_unread=CASE WHEN a.filing_op=$2 THEN p.old_unread ELSE a.wake_unread END,
 filing_op=CASE WHEN a.filing_op=$2 THEN NULL ELSE a.filing_op END,
 is_read=CASE WHEN a.read_op=$2 THEN p.was_read ELSE a.is_read END,
 read_at=CASE WHEN a.read_op=$2 THEN p.read_time ELSE a.read_at END,
 starred=CASE WHEN a.star_op=$2 THEN p.was_starred ELSE a.starred END,
 read_op=CASE WHEN a.read_op=$2 THEN NULL ELSE a.read_op END,
 star_op=CASE WHEN a.star_op=$2 THEN NULL ELSE a.star_op END
 FROM prior p WHERE a.owner=$1 AND a.id=p.article AND (a.read_op=$2 OR a.star_op=$2 OR a.filing_op=$2) RETURNING a.id,a.is_read,a.starred,
 a.wake_at IS NOT NULL AS saved,p.old_archive IS NOT NULL AS filing),
 undo_sync AS (UPDATE instapaper_items i SET command=CASE WHEN r.saved THEN 'save' ELSE 'archive' END,
 seq=i.seq+1,changed=now() FROM restored r WHERE r.filing AND i.owner=$1 AND i.article=r.id)
 SELECT json_build_object('count',count(*),'total',(SELECT count(*) FROM prior),'item',CASE WHEN count(*)=1 THEN
 (SELECT json_build_object('id',id,'is_read',is_read,'starred',starred) FROM restored LIMIT 1) END) FROM restored`, a.ID, p.Operation)
}
func (s *Server) savePosition(w http.ResponseWriter, r *http.Request, a actor) error {
	var p struct {
		Full     bool
		Fraction *int
		Revision int64
	}
	if decode(r, &p) != nil || p.Fraction == nil || *p.Fraction < 0 || *p.Fraction > 10000 || p.Revision < 0 {
		return invalid
	}
	var rev int64
	err := s.db.QueryRowContext(r.Context(), `INSERT INTO reader_positions(article,full_text,fraction)
 SELECT id,$3,$4 FROM articles WHERE owner=$1 AND id=$2
 ON CONFLICT(article,full_text) DO UPDATE SET fraction=excluded.fraction,revision=reader_positions.revision+1
 WHERE reader_positions.revision=$5 RETURNING revision`, a.ID, resourceID(r), p.Full, *p.Fraction, p.Revision).Scan(&rev)
	if errors.Is(err, sql.ErrNoRows) {
		return problem{409, "position_changed"}
	}
	if err != nil {
		return err
	}
	return jsonOut(w, map[string]int64{"revision": rev})
}

// Compare both flags under the row lock. An already-applied retry succeeds.
func (s *Server) offlineSync(w http.ResponseWriter, r *http.Request, a actor) error {
	var in struct {
		Owner         int64
		Before, After []bool
	}
	if decode(r, &in) != nil || in.Owner != a.ID || len(in.Before) != 2 || len(in.After) != 2 {
		return invalid
	}
	return s.raw(w, r, `WITH locked AS MATERIALIZED (SELECT id,is_read,starred FROM articles WHERE owner=$1 AND id=$2 FOR UPDATE),
 changed AS (UPDATE articles t SET is_read=$5,starred=$6,
 read_at=CASE WHEN NOT $5 THEN NULL WHEN NOT p.is_read THEN now() ELSE t.read_at END,
 read_op=CASE WHEN p.is_read=$5 THEN t.read_op END,star_op=CASE WHEN p.starred=$6 THEN t.star_op END
 FROM locked p WHERE t.id=p.id AND p.is_read=$3 AND p.starred=$4 RETURNING t.id)
 SELECT json_build_object('synced',EXISTS(SELECT FROM changed) OR EXISTS(SELECT FROM locked WHERE is_read=$5 AND starred=$6),'missing',NOT EXISTS(SELECT FROM locked))`, a.ID, resourceID(r), in.Before[0], in.Before[1], in.After[0], in.After[1])
}
