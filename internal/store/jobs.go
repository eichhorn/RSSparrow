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

type Job struct {
	ID, Owner, Generation int64
	URL, ETag, Modified   string
}

func Claim(ctx context.Context, db *sql.DB) (Job, error) {
	var j Job
	err := db.QueryRowContext(ctx, `WITH candidate AS (
    SELECT f.id FROM feed_subscriptions f JOIN users u ON u.id=f.owner
    WHERE u.enabled AND f.url NOT LIKE 'https://newsletter.invalid/%' AND NOT f.paused AND due<=now() AND (lease IS NULL OR lease<=now())
    ORDER BY due,f.id LIMIT 1 FOR UPDATE OF f SKIP LOCKED
   )
   UPDATE feeds f SET consent_data=CASE WHEN consent_until IS NULL OR consent_until>now() THEN consent_data END,
    consent_until=CASE WHEN consent_until>now() THEN consent_until END,
    generation=generation+1,lease=now()+interval '2 minutes'
   FROM candidate c WHERE f.id=c.id
   RETURNING f.id,owner,generation,url,coalesce(etag,''),coalesce(modified,'')`).
		Scan(&j.ID, &j.Owner, &j.Generation, &j.URL, &j.ETag, &j.Modified)
	return j, err
}

func Complete(ctx context.Context, db *sql.DB, j Job, out feeds.Result, failed bool) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if failed {
		cause := out.Measure.Issue
		if cause == "" {
			cause = "fetch_or_parse_failed"
		}
		result, e := tx.ExecContext(ctx, `UPDATE feeds SET error=$4,lease=NULL,
 due=now()+make_interval(secs=>least(21600,120*(1<<least(8,failures)))),
 checked=now(),failures=failures+1 WHERE id=$1 AND generation=$2 AND owner=$3 AND NOT paused`, j.ID, j.Generation, j.Owner, cause)
		if e != nil {
			return e
		}
		if n, e := result.RowsAffected(); e != nil || n == 0 {
			return e
		}
		if e = measure(ctx, tx, j, out.Measure, true); e != nil {
			return e
		}
	} else if err = SaveResult(ctx, tx, j, out); err != nil {
		return err
	}
	return tx.Commit()
}
func SaveResult(ctx context.Context, tx *sql.Tx, j Job, out feeds.Result) error {
	result, err := tx.ExecContext(ctx, `UPDATE feeds SET title=coalesce(nullif($3,''),title),
  etag=$4,modified=$5,error=NULL,failures=0,last_ok=now(),checked=now(),lease=NULL,
  due=now()+make_interval(secs=>(SELECT poll_seconds FROM settings WHERE id=1))
  WHERE id=$1 AND generation=$2 AND owner=$6`, j.ID, j.Generation, out.Title, out.ETag, out.Modified, j.Owner)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil || n == 0 {
		return err
	}
	if err = measure(ctx, tx, j, out.Measure, false); err != nil {
		return err
	}
	if len(out.Articles) > 0 {
		var policy string
		if err = tx.QueryRowContext(ctx, "SELECT ad_policy FROM feeds WHERE id=$1", j.ID).Scan(&policy); err != nil {
			return err
		}
		stmt, err := tx.PrepareContext(ctx, `INSERT INTO articles(owner,feed,uid,title,url,content,published,thumbnail,author,feed_markup,filtered_body,blocked_thumbnail)
   VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
   ON CONFLICT(feed,uid) DO UPDATE SET title=excluded.title,url=excluded.url,content=excluded.content,thumbnail=excluded.thumbnail,author=excluded.author,feed_markup=excluded.feed_markup,filtered_body=excluded.filtered_body,blocked_thumbnail=excluded.blocked_thumbnail
   WHERE (articles.title,articles.url,articles.content,articles.thumbnail,articles.author,articles.feed_markup,articles.filtered_body,articles.blocked_thumbnail) IS DISTINCT FROM
         (excluded.title,excluded.url,excluded.content,excluded.thumbnail,excluded.author,excluded.feed_markup,excluded.filtered_body,excluded.blocked_thumbnail) RETURNING id, OLD.id IS NULL, OLD.edition IS DISTINCT FROM NEW.edition`)
		if err != nil {
			return err
		}
		defer stmt.Close()
		var fresh, changed []int64
		for _, a := range out.Articles {
			var id int64
			var inserted, edited bool
			filtered, _ := feeds.FilterFeed(policy, a.URL, a.Markup, a.Content)
			err = stmt.QueryRowContext(ctx, j.Owner, j.ID, a.UID[:], a.Title, a.URL, a.Content, a.Published, a.Thumbnail, a.Author, a.Markup, filtered, feeds.BlockedImage(policy, a.Thumbnail)).Scan(&id, &inserted, &edited)
			if errors.Is(err, sql.ErrNoRows) {
				continue
			}
			if err != nil {
				return err
			}
			if inserted {
				fresh = append(fresh, id)
			} else if edited {
				changed = append(changed, id)
			}
		}
		if len(fresh)+len(changed) > 0 {
			if err = applyRules(ctx, tx, j.Owner, fresh, changed); err != nil {
				return err
			}
		}
	}
	_, err = tx.ExecContext(ctx, `UPDATE feeds f SET due=now()+make_interval(secs=>greatest(s.poll_seconds,least(21600,d.cadence/3)))
 FROM feed_diagnostics d,settings s WHERE f.id=$1 AND d.id=f.id AND f.adaptive AND d.cadence IS NOT NULL AND s.id=1`, j.ID)
	return err
}

func Work(ctx context.Context, db *sql.DB, parallel int) {
	go filterWorker(ctx, db)
	go cacheWorker(ctx, db)
	go accessWorker(ctx, db)
	go pruneVersions(ctx, db)
	go copyWorker(ctx, db)
	var wg sync.WaitGroup
	for range parallel {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ctx.Err() == nil {
				job, err := Claim(ctx, db)
				if err != nil {
					if !errors.Is(err, sql.ErrNoRows) {
						log.Print("feed queue unavailable")
					}
					select {
					case <-ctx.Done():
						return
					case <-time.After(3 * time.Second):
					}
					continue
				}
				out, fetchErr := feeds.Fetch(ctx, job.URL, job.ETag, job.Modified)
				if err := Complete(ctx, db, job, out, fetchErr != nil); err != nil {
					log.Printf("could not commit feed %d", job.ID)
				}
			}
		}()
	}
	wg.Wait()
}

// Expiration is enforced on reads too, including on an idle instance.
func pruneVersions(ctx context.Context, db *sql.DB) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		if _, e := db.ExecContext(ctx, "DELETE FROM ai_cache WHERE created<=now()-interval '7 days'"); e != nil && ctx.Err() == nil {
			log.Print("AI cache cleanup failed")
		}
		if _, e := db.ExecContext(ctx, `DELETE FROM article_extracts x USING articles a WHERE a.id=x.article AND (x.next_try<now()-interval '1 day' OR (x.next_try<=now() AND NOT EXISTS (SELECT FROM preload_targets t WHERE t.id=x.article)))`); e != nil && ctx.Err() == nil {
			log.Print("extract cleanup failed")
		}
		if _, e := db.ExecContext(ctx, "DELETE FROM feed_hours WHERE bucket<now()-interval '90 days'"); e != nil && ctx.Err() == nil {
			log.Print("health history cleanup failed")
		}
		_, err := db.ExecContext(ctx, `DELETE FROM article_versions v USING articles a,users u
   WHERE v.article=a.id AND a.owner=u.id AND
   (v.replaced<=now()-make_interval(days=>u.history_days) OR v.edition<a.edition-u.history_limit)`)
		if err != nil && ctx.Err() == nil {
			log.Print("article history cleanup failed")
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
