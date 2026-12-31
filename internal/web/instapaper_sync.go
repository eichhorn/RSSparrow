package web

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

// A personal connection is the unit of exclusion. The lease changes on each
// run, including after a crash. Never hold a database lock during HTTP.
type instapaperRun struct {
	owner, since int64
	lease        string
	link         instapaperLink
}

func (s *Server) instapaperProgress(ctx context.Context, owner int64) (json.RawMessage, error) {
	var data json.RawMessage
	err := s.db.QueryRowContext(ctx, `SELECT json_build_object(
 'running',coalesce(lease_end>now(),false) OR
 ((due<=now() OR n.pending>0) AND (retry_after IS NULL OR retry_after<=now())),
 'lastSuccess',last_success,'lastIssue',issue,'pending',n.pending,'linked',n.linked,'skipped',n.skipped)
 FROM instapaper_sync s CROSS JOIN LATERAL
 (SELECT count(*) FILTER(WHERE command IN ('save','archive')) pending,
 count(bookmark) linked,count(*) FILTER(WHERE command='skipped') skipped
 FROM instapaper_items WHERE owner=s.owner) n WHERE s.owner=$1`, owner).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return data, err
}

func (s *Server) requestInstapaperSync(w http.ResponseWriter, r *http.Request, a actor) error {
	var p struct{ IncludeLocal bool }
	if decode(r, &p) != nil {
		return invalid
	}
	ctx := r.Context()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var busy bool
	err = tx.QueryRowContext(ctx, `SELECT coalesce(lease_end>now(),false) OR
 coalesce(issue='limited' AND retry_after>now(),false)
 FROM instapaper_sync WHERE owner=$1 FOR UPDATE`, a.ID).Scan(&busy)
	if errors.Is(err, sql.ErrNoRows) {
		return problem{409, "not_connected"}
	}
	if err != nil {
		return err
	}
	if busy {
		return problem{409, "sync_busy"}
	}
	if p.IncludeLocal {
		// Backfilling items saved before a connection needs an explicit user action.
		// Imported private copies must never be published to a different account.
		_, err = tx.ExecContext(ctx, `INSERT INTO instapaper_items(owner,article,command)
 SELECT a.owner,a.id,'save' FROM articles a JOIN feed_subscriptions f ON f.owner=a.owner AND f.id=a.feed
 WHERE a.owner=$1 AND a.wake_at IS NOT NULL AND a.url<>''
 ON CONFLICT(owner,article) DO UPDATE SET command='save',changed=now(),seq=instapaper_items.seq+1
 WHERE instapaper_items.command='skipped' OR instapaper_items.remote_archived`, a.ID)
		if err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, "UPDATE instapaper_sync SET due=now(),retry_after=NULL,issue='' WHERE owner=$1", a.ID)
	if err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	return ok(w)
}

// The API process has the encryption key. The feed polling worker never sees
// personal credentials. Multiple API replicas safely claim different owners.
func ScheduleInstapaper(ctx context.Context, db *sql.DB) {
	s := &Server{db: db, instapaper: defaultInstapaperRelay()}
	for ctx.Err() == nil {
		did, err := s.syncNextInstapaper(ctx)
		delay := 3 * time.Second
		if did && err == nil {
			delay = 300 * time.Millisecond
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
	}
}

func (s *Server) syncNextInstapaper(ctx context.Context) (bool, error) {
	job := instapaperRun{lease: rand.Text()}
	err := s.db.QueryRowContext(ctx, `WITH pick AS (
 SELECT s.owner FROM instapaper_sync s JOIN users u ON u.id=s.owner
 WHERE u.enabled AND (s.lease_end IS NULL OR s.lease_end<=now()) AND (s.retry_after IS NULL OR s.retry_after<=now())
 AND (s.due<=now() OR EXISTS(SELECT FROM instapaper_items i WHERE i.owner=s.owner AND i.command IN ('save','archive')))
 ORDER BY s.due,s.owner LIMIT 1 FOR UPDATE OF s SKIP LOCKED)
 UPDATE instapaper_sync s SET lease=$1,lease_end=now()+interval '2 minutes'
 FROM pick WHERE s.owner=pick.owner RETURNING s.owner,s.since_time`, job.lease).Scan(&job.owner, &job.since)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	job.link, err = s.instapaperLink(ctx, job.owner)
	if err == nil {
		err = s.runInstapaper(ctx, job)
	}
	if err == nil {
		return true, nil
	}
	if errors.Is(err, errInstapaperExpired) {
		return true, s.expireInstapaper(ctx, job.owner, job.link)
	}
	issue := "retry"
	if errors.Is(err, errInstapaperLimited) {
		issue = "limited"
	} else if job.link.Token == "" {
		issue = "paused"
	} else if errors.Is(err, errInstapaperRejected) {
		issue = "failed"
	}
	_, dbErr := s.db.ExecContext(ctx, `UPDATE instapaper_sync SET lease=NULL,lease_end=NULL,issue=$3,failures=least(10,failures+1),
 retry_after=now()+CASE WHEN $3='limited' THEN interval '15 minutes' ELSE interval '1 minute' * (1<<least(4,failures)) END
 WHERE owner=$1 AND lease=$2`, job.owner, job.lease, issue)
	return true, errors.Join(err, dbErr)
}

func (s *Server) pullInstapaper(ctx context.Context, j instapaperRun, section string, folder int64) error {
	cursor := ""
	for {
		if err := j.check(ctx, s.db); err != nil {
			return err
		}
		var page instapaperPage
		var err error
		if section == "" {
			page, err = s.instapaper.listBookmarks(ctx, j.link.Token, j.since, cursor)
		} else {
			page, err = s.instapaper.sectionPage(ctx, j.link.Token, section, folder, cursor)
		}
		if err != nil {
			return err
		}
		if err = s.applyInstapaperPage(ctx, j, page); err != nil {
			return err
		}
		if page.Next == "" {
			return nil
		}
		cursor = page.Next
	}
}

func (s *Server) runInstapaper(ctx context.Context, j instapaperRun) error {
	// Read every list on first use. Liked is a filter over the same items.
	// Replay changes since the beginning of the snapshot to include concurrent
	// saves, moves and deletions. A failed page leaves the old checkpoint intact.
	started := time.Now().Unix() - 2
	if j.since == 0 {
		for _, section := range []string{"home", "archive"} {
			if err := s.pullInstapaper(ctx, j, section, 0); err != nil {
				return err
			}
		}
		if err := j.check(ctx, s.db); err != nil {
			return err
		}
		folders, err := s.instapaper.folderIDs(ctx, j.link.Token)
		if err != nil {
			return err
		}
		for _, folder := range folders {
			if err := s.pullInstapaper(ctx, j, "folder", folder); err != nil {
				return err
			}
		}
		j.since = started
	}
	if err := s.pullInstapaper(ctx, j, "", 0); err != nil {
		return err
	}
	// A successful pull is checkpointed even when the subsequent upload fails.
	_, err := s.db.ExecContext(ctx, "UPDATE instapaper_sync SET since_time=$3 WHERE owner=$1 AND lease=$2", j.owner, j.lease, started)
	if err != nil {
		return err
	}
	for n := 0; n < 40; n++ {
		more, err := s.pushInstapaper(ctx, j)
		if err != nil {
			return err
		}
		if !more {
			break
		}
	}
	_, err = s.db.ExecContext(ctx, `UPDATE instapaper_sync SET lease=NULL,lease_end=NULL,issue='',failures=0,retry_after=NULL,
 last_success=CASE WHEN NOT EXISTS(SELECT FROM instapaper_items i WHERE i.owner=$1 AND command IN ('save','archive')) THEN now() ELSE last_success END,
 due=now()+interval '15 minutes' WHERE owner=$1 AND lease=$2`, j.owner, j.lease)
	return err
}

type instapaperQuerier interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func (j instapaperRun) check(ctx context.Context, db instapaperQuerier) error {
	var ok bool
	return db.QueryRowContext(ctx, `UPDATE instapaper_sync s SET lease_end=now()+interval '2 minutes'
 FROM sharing_links l JOIN users u ON l.owner=u.id WHERE u.enabled AND s.owner=l.owner AND s.app=l.app
 AND s.owner=$1 AND s.lease=$2 AND l.credential=$3 RETURNING true`, j.owner, j.lease, j.link.Ciphertext).Scan(&ok)
}

// A retry may see a remote bookmark before its save response has been
// recorded. Reconcile by cleaned URL first, without contacting publishers.
func pendingInstapaperLinks(ctx context.Context, tx *sql.Tx, owner int64) (map[string][]int64, error) {
	rows, err := tx.QueryContext(ctx, `SELECT a.id,a.url FROM articles a LEFT JOIN instapaper_items i
 ON a.owner=i.owner AND a.id=i.article WHERE a.owner=$1 AND i.bookmark IS NULL AND
 (i.command IN ('save','archive') OR (a.wake_at IS NOT NULL AND i.owner IS NULL))`, owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := map[string][]int64{}
	for rows.Next() {
		var id int64
		var raw string
		if err = rows.Scan(&id, &raw); err != nil {
			return nil, err
		}
		if address := instapaperURL(raw); address != "" {
			items[address] = append(items[address], id)
		}
	}
	return items, rows.Err()
}

func (s *Server) applyInstapaperPage(ctx context.Context, j instapaperRun, page instapaperPage) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = j.check(ctx, tx); err != nil {
		return err
	}
	pending, err := pendingInstapaperLinks(ctx, tx, j.owner)
	if err != nil {
		return err
	}
	for _, b := range page.Bookmarks {
		if b.PrivateSource == "" {
			key := instapaperURL(b.URL)
			for _, article := range pending[key] {
				if _, err = tx.ExecContext(ctx, `INSERT INTO instapaper_items(owner,article,bookmark,remote_archived)
 SELECT owner,id,$3,$4 FROM articles WHERE owner=$1 AND id=$2 ON CONFLICT(owner,article)
 DO UPDATE SET bookmark=$3,remote_archived=$4 WHERE instapaper_items.bookmark IS NULL`, j.owner, article, b.ID, b.Archived); err != nil {
					return err
				}
			}
			delete(pending, key)
		}
		// Apply a remote transition only once. An overlapping page must not reset
		// a local reminder, undo or removal. An unsent local intent takes priority.
		_, e := tx.ExecContext(ctx, `UPDATE articles a SET archived=$3,wake_at=CASE WHEN $3 THEN NULL ELSE coalesce(a.wake_at,'infinity') END,
 wake_unread=NOT $3 AND a.wake_unread,filing_op=NULL FROM instapaper_items t
 WHERE a.owner=$1 AND t.owner=a.owner AND a.id=t.article AND t.bookmark=$2 AND t.remote_archived<>$3 AND t.command=''`, j.owner, b.ID, b.Archived)
		if e != nil {
			return e
		}
		res, e := tx.ExecContext(ctx, `UPDATE instapaper_items SET remote_archived=$3,
 command=CASE WHEN (command='save' AND NOT $3) OR (command='archive' AND $3) THEN '' ELSE command END
 WHERE owner=$1 AND bookmark=$2`, j.owner, b.ID, b.Archived)
		if e != nil {
			return e
		}
		n, e := res.RowsAffected()
		if e != nil {
			return e
		}
		if n != 0 {
			continue
		}
		id, e := importInstapaperArticle(ctx, tx, j.owner, b, b.Archived)
		if e != nil {
			return e
		}
		if id != 0 {
			if _, err = tx.ExecContext(ctx, `INSERT INTO instapaper_items(owner,article,bookmark,remote_archived)
 VALUES($1,$2,$3,$4) ON CONFLICT(owner,article) DO UPDATE SET bookmark=excluded.bookmark,
 remote_archived=excluded.remote_archived WHERE instapaper_items.bookmark IS NULL`, j.owner, id, b.ID, b.Archived); err != nil {
				return err
			}
		}
	}
	for _, id := range page.DeletedIDs {
		// Drop only the link. Retain the story in Archive instead of deleting a
		// native article or pushing the remote deletion back as a new save.
		_, err = tx.ExecContext(ctx, `WITH gone AS (
 DELETE FROM instapaper_items WHERE owner=$1 AND bookmark=$2 AND command<>'save' RETURNING article),
 requeue AS (UPDATE instapaper_items SET bookmark=NULL WHERE owner=$1 AND bookmark=$2 AND command='save')
 UPDATE articles a SET archived=true,wake_at=NULL,wake_unread=false,filing_op=NULL
 FROM gone g WHERE a.owner=$1 AND a.id=g.article AND a.wake_at IS NOT NULL`, j.owner, id)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Server) pushInstapaper(ctx context.Context, j instapaperRun) (bool, error) {
	if err := j.check(ctx, s.db); err != nil {
		return false, err
	}
	var article, seq, bookmark int64
	var command, raw string
	var archived bool
	err := s.db.QueryRowContext(ctx, `SELECT i.article,i.seq,coalesce(i.bookmark,0),i.command,a.url,i.remote_archived
 FROM instapaper_items i JOIN articles a ON i.article=a.id AND i.owner=a.owner JOIN instapaper_sync s ON s.owner=i.owner
 WHERE i.owner=$1 AND s.lease=$2 AND i.command IN ('save','archive') ORDER BY i.changed,i.article LIMIT 1`, j.owner, j.lease).
		Scan(&article, &seq, &bookmark, &command, &raw, &archived)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	target := command == "archive"
	if bookmark == 0 && !target {
		var b instapaperBookmark
		b, err = s.instapaper.saveBookmark(ctx, j.link.Token, raw)
		if err == nil {
			bookmark, archived = b.ID, b.Archived
		}
	}
	if err == nil && bookmark > 0 && archived != target {
		if err = j.check(ctx, s.db); err != nil {
			return false, err
		}
		err = s.instapaper.archiveBookmark(ctx, j.link.Token, bookmark, target)
		if err == nil {
			archived = target
		}
	}
	outcome := ""
	switch {
	case errors.Is(err, errInstapaperMissing), errors.Is(err, errInstapaperRejected), errors.Is(err, errInstapaperSkipped):
		outcome = "skipped"
	case err != nil:
		// Network failures are retried after backing off. Do not let a single
		// unresolvable host starve the rest of the queue.
		_, _ = s.db.ExecContext(ctx, `UPDATE instapaper_items i SET changed=now() FROM instapaper_sync s
 WHERE s.owner=i.owner AND i.owner=$1 AND s.lease=$2 AND i.article=$3 AND seq=$4`, j.owner, j.lease, article, seq)
		return false, err
	}
	// Persist the provider ID even if the user changed their mind during the
	// request. Only the exact version that was sent can clear a pending command.
	_, err = s.db.ExecContext(ctx, `UPDATE instapaper_items i SET bookmark=nullif($5::bigint,0),remote_archived=$6,
 command=CASE WHEN i.seq=$4 THEN $7 ELSE command END FROM instapaper_sync s
 WHERE s.owner=i.owner AND i.owner=$1 AND s.lease=$2 AND i.article=$3`, j.owner, j.lease, article, seq, bookmark, archived, outcome)
	return true, err
}
