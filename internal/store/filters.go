package store

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"sync"
	"time"

	"github.com/eichhorn/rssparrow/internal/feeds"
)

var filterLocal struct {
	sync.Mutex
	checked time.Time
	saved   [3]time.Time
}

// API and worker have separate processes. Load each snapshot only when changed.
func LoadFilters(ctx context.Context, db *sql.DB) error {
	filterLocal.Lock()
	defer filterLocal.Unlock()
	if time.Since(filterLocal.checked) < 30*time.Second {
		return nil
	}
	rows, e := db.QueryContext(ctx, `SELECT id,saved,payload FROM filter_lists WHERE saved IS NOT NULL AND saved IS DISTINCT FROM (ARRAY[$1::timestamptz,$2::timestamptz,$3::timestamptz])[id+1]`, filterLocal.saved[0], filterLocal.saved[1], filterLocal.saved[2])
	if e != nil {
		return e
	}
	defer rows.Close()
	for rows.Next() {
		var i int
		var data []byte
		var saved time.Time
		if e = rows.Scan(&i, &saved, &data); e != nil {
			return e
		}
		feeds.InstallRules(i, feeds.CompileRules(data))
		filterLocal.saved[i] = saved
	}
	if e = rows.Err(); e == nil {
		filterLocal.checked = time.Now()
	}
	return e
}
func refreshFilters(ctx context.Context, db *sql.DB) error {
	for i := range feeds.FilterURLs {
		var due bool
		err := db.QueryRowContext(ctx, `UPDATE filter_lists SET checked=now() WHERE id=$1
  AND (checked IS NULL OR checked<now()-CASE WHEN failed THEN interval '1 hour' ELSE interval '1 day' END)
  AND EXISTS(SELECT FROM feeds WHERE ad_policy<>'off' AND (coalesce(nullif(split_part(ad_policy,':',2),''),'0')::int & (1<<$1))<>0)
  RETURNING true`, i).Scan(&due)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return err
		}
		data, e := feeds.DownloadRules(ctx, i)
		rules := feeds.CompileRules(data)
		if e != nil || rules.Count < 100 {
			if _, err = db.ExecContext(ctx, "UPDATE filter_lists SET failed=true WHERE id=$1", i); err != nil {
				return err
			}
			continue
		}
		if err = saveRules(ctx, db, i, data, rules); err != nil {
			return err
		}
	}
	return nil
}
func saveRules(ctx context.Context, db *sql.DB, i int, data []byte, rules *feeds.FilterRules) error {
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var changed bool
	if e = tx.QueryRowContext(ctx, `UPDATE filter_lists SET payload=$2,saved=now(),rule_count=$3,failed=false WHERE id=$1 RETURNING OLD.payload IS DISTINCT FROM NEW.payload`, i, data, rules.Count).Scan(&changed); e != nil {
		return e
	}
	if changed {
		if _, e = tx.ExecContext(ctx, `WITH touched AS MATERIALIZED (SELECT id FROM feeds WHERE (coalesce(nullif(split_part(ad_policy,':',2),''),'0')::int & (1<<$1))<>0),
    cleared AS (DELETE FROM article_extracts WHERE feed IN (SELECT id FROM touched))
    UPDATE articles SET filter_pending=true WHERE feed IN (SELECT id FROM touched)`, i); e != nil {
			return e
		}
	}
	if e = tx.Commit(); e != nil {
		return e
	}
	filterLocal.Lock()
	filterLocal.checked = time.Time{}
	filterLocal.Unlock()
	return LoadFilters(ctx, db)
}
func Refilter(ctx context.Context, db *sql.DB) (int, error) {
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		return 0, e
	}
	defer tx.Rollback()
	rows, e := tx.QueryContext(ctx, `SELECT a.id,a.url,a.feed_markup,a.content,a.thumbnail,f.ad_policy FROM articles a JOIN feeds f ON f.id=a.feed WHERE a.filter_pending ORDER BY a.id DESC LIMIT 50 FOR UPDATE OF a SKIP LOCKED`)
	if e != nil {
		return 0, e
	}
	defer rows.Close()
	type update struct {
		id      int64
		body    *string
		blocked bool
	}
	var batch []update
	for rows.Next() {
		var u update
		var raw, src, plain, thumb, mode string
		if e = rows.Scan(&u.id, &raw, &src, &plain, &thumb, &mode); e != nil {
			return 0, e
		}
		u.body, _ = feeds.FilterFeed(mode, raw, src, plain)
		u.blocked = feeds.BlockedImage(mode, thumb)
		batch = append(batch, u)
	}
	if e = rows.Err(); e != nil {
		return 0, e
	}
	for _, u := range batch {
		if _, e = tx.ExecContext(ctx, "UPDATE articles SET filtered_body=$2,blocked_thumbnail=$3,filter_pending=false WHERE id=$1", u.id, u.body, u.blocked); e != nil {
			return 0, e
		}
	}
	return len(batch), tx.Commit()
}
func filterWorker(ctx context.Context, db *sql.DB) {
	var next time.Time
	for ctx.Err() == nil {
		if time.Now().After(next) {
			if e := refreshFilters(ctx, db); e != nil {
				log.Print("filter list refresh failed")
			}
			next = time.Now().Add(time.Minute)
		}
		if e := LoadFilters(ctx, db); e != nil {
			log.Print("filter list load failed")
		}
		n, e := Refilter(ctx, db)
		if e != nil {
			log.Print("feed cleanup failed")
		}
		delay := 2 * time.Second
		if n == 50 && e == nil {
			delay = 100 * time.Millisecond
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
	}
}
