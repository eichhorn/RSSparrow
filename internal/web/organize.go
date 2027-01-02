package web

import (
	"crypto/rand"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Read Later keeps undated saves and reminders in the same filing state.
// PostgreSQL infinity survives undo but never becomes due for the wake worker.
// JSON projections only expose a finite return time or null.
const undatedWake = "infinity"

type filingRequest struct {
	Action, Local, Zone string
	Unread              bool
	Instapaper          bool // Older clients send this field. Only a server-side user link grants consent.
}

func (s *Server) fileArticle(w http.ResponseWriter, r *http.Request, a actor) error {
	var p filingRequest
	if decode(r, &p) != nil {
		return invalid
	}
	return s.fileRows(w, r, "SELECT id FROM articles WHERE owner=$1 AND id=$2", []any{a.ID, resourceID(r)}, p, false)
}

func (s *Server) fileGroup(w http.ResponseWriter, r *http.Request, a actor) error {
	var p struct {
		filingRequest
		Keep []int64 `json:"keep"`
	}
	if decode(r, &p) != nil {
		return invalid
	}
	return s.articlePage(w, r, a, articleScope{keep: p.Keep, filing: &p.filingRequest})
}

func reminderTime(local, zone string, now time.Time) (time.Time, error) {
	if zone == "" || zone == "Local" || len(zone) > 80 || strings.Contains(zone, "..") {
		return time.Time{}, invalid
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return time.Time{}, invalid
	}
	const layout = "2006-01-02T15:04"
	t, err := time.ParseInLocation(layout, local, loc)
	if err != nil || t.Format(layout) != local || !t.After(now) {
		return time.Time{}, invalid
	}
	return t, nil
}

func (s *Server) fileRows(w http.ResponseWriter, r *http.Request, ids string, args []any, p filingRequest, group bool) error {
	var wake any
	switch p.Action {
	case "archive", "restore":
	case "later":
		if group || p.Local != "" || p.Zone != "" || p.Unread {
			return invalid
		}
		wake = undatedWake
	case "snooze":
		if group {
			return invalid
		}
		t, err := reminderTime(p.Local, p.Zone, time.Now())
		if err != nil {
			return err
		}
		wake = t
	default:
		return invalid
	}
	bind := func(v any) string { args = append(args, v); return "$" + strconv.Itoa(len(args)) }
	op := bind(rand.Text())
	archived := bind(p.Action == "archive")
	at := bind(wake)
	unread := bind(wake != nil && p.Unread)
	// Restoring an archived Instapaper bookmark returns it to both reading
	// lists. A regular, unlinked archive entry still goes back to the inbox.
	nextWake := at + "::timestamptz"
	if p.Action == "restore" {
		nextWake = "CASE WHEN p.archived AND EXISTS(SELECT FROM instapaper_items m WHERE m.owner=$1 AND m.article=p.id AND m.bookmark IS NOT NULL) THEN 'infinity'::timestamptz ELSE " + nextWake + " END"
	}
	query := `WITH prev AS MATERIALIZED (
 SELECT id,archived,wake_at,wake_unread FROM articles WHERE owner=$1 AND id IN (` + ids + `) ORDER BY id FOR UPDATE),
 changed AS (UPDATE articles a SET archived=` + archived + `,wake_at=` + nextWake + `,wake_unread=` + unread + `,filing_op=` + op + `
 FROM prev p WHERE a.id=p.id AND (p.archived,p.wake_at,p.wake_unread) IS DISTINCT FROM
 (` + archived + `::boolean,` + nextWake + `,` + unread + `::boolean)
 RETURNING p.*,a.wake_at AS target_wake),
 saved AS (INSERT INTO reader_undo(owner,operation,article,old_archive,old_wake,old_unread)
 SELECT $1,` + op + `,id,archived,wake_at,wake_unread FROM changed RETURNING operation, owner, article, old_wake),
 cleanup AS (DELETE FROM reader_undo WHERE expires<=now())`
	// The local filing and the delivery intent commit in a single statement.
	// Reminders that only change their date do not send a second bookmark.
	// A removal can only address an existing mapping or an outstanding save.
	query += `, queued AS (
 INSERT INTO instapaper_items(owner,article,command)
 SELECT v.owner,v.article,CASE WHEN c.target_wake IS NULL THEN 'archive' ELSE 'save' END
 FROM saved v JOIN changed c ON c.id=v.article JOIN instapaper_sync s ON s.owner=v.owner
 WHERE (v.old_wake IS NULL AND c.target_wake IS NOT NULL) OR
       ((v.old_wake IS NOT NULL OR ` + archived + `::boolean) AND c.target_wake IS NULL AND
         EXISTS(SELECT FROM instapaper_items i WHERE i.owner=v.owner AND i.article=v.article))
 ON CONFLICT(owner,article) DO UPDATE SET command=excluded.command,seq=instapaper_items.seq+1,changed=now()
 RETURNING article,command)
 SELECT json_build_object('count',count(*),'undo',min(operation),
 'instapaper',CASE WHEN EXISTS(SELECT FROM queued WHERE command='save') THEN 'queued' ELSE '' END)
 FROM saved`
	return s.raw(w, r, query, args...)
}
