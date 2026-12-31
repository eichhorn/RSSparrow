package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"time"

	"github.com/eichhorn/rssparrow/internal/feeds"
)

type preloadFunc func(context.Context, string, string, string) (feeds.Extract, string)

// CacheOne claims one due article, then runs the supplied public extractor.
func CacheOne(ctx context.Context, db *sql.DB, load preloadFunc) error {
	var id, edition, feedID int64
	var address, feed, mode string
	token := rand.Text()
	// A temporary claim can expire after worker termination. Network I/O is
	// outside the statement. A newer claim cannot be overwritten by this one.
	err := db.QueryRowContext(ctx, `WITH pick AS (
 SELECT a.id,a.edition,a.url,f.id AS feed,f.url AS source,CASE WHEN f.ad_policy='off' THEN f.cleanup ELSE f.ad_policy END AS cleanup
 FROM preload_targets t JOIN articles a ON a.id=t.id JOIN feeds f ON f.id=t.feed
 LEFT JOIN article_extracts x ON x.article=a.id
 WHERE (x.next_try IS NULL OR x.next_try<=now())
 ORDER BY x.next_try NULLS FIRST,a.edition_at DESC,a.id DESC LIMIT 1
 ), claimed AS (
 INSERT INTO article_extracts(article,feed,token,next_try)
 SELECT id,feed,$1,now()+interval '2 minutes' FROM pick
 ON CONFLICT(article) DO UPDATE SET token=$1,next_try=excluded.next_try
 WHERE article_extracts.next_try<=now() RETURNING article
 ) SELECT p.id,p.edition,p.url,p.feed,p.source,p.cleanup FROM pick p JOIN claimed ON claimed.article=p.id`, token).Scan(&id, &edition, &address, &feedID, &feed, &mode)
	if err != nil {
		return err
	}
	x, issue := load(ctx, feed, address, mode)
	var payload []byte
	if issue == "" {
		payload, err = json.Marshal(x)
		if err != nil {
			return err
		}
	}
	_, err = db.ExecContext(ctx, `UPDATE article_extracts x SET payload=$3,saved=CASE WHEN $3::bytea IS NOT NULL THEN now() END,
 issue=nullif($4,''),next_try=now()+CASE WHEN $4='failed' THEN interval '6 hours' ELSE interval '24 hours' END
 FROM articles a JOIN feeds f ON f.id=a.feed JOIN users u ON u.id=a.owner
 WHERE x.article=$1 AND x.token=$2 AND a.id=x.article AND f.id=$5 AND a.edition=$6 AND a.url=$7 AND f.url=$8 AND (CASE WHEN f.ad_policy='off' THEN f.cleanup ELSE f.ad_policy END)=$9
 AND NOT a.is_read AND NOT a.archived AND u.enabled AND f.precache AND NOT f.paused AND f.access_mode<>'subscriber' AND a.access_state NOT IN ('premium','registration','consent')`,
		id, token, payload, issue, feedID, edition, address, feed, mode)
	return err
}

func cacheWorker(ctx context.Context, db *sql.DB) {
	tick := time.NewTicker(4 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			if e := CacheOne(ctx, db, feeds.Preload); e != nil && !errors.Is(e, sql.ErrNoRows) && ctx.Err() == nil {
				log.Print("article pre-cache job failed")
			}
		}
	}
}

func Cached(ctx context.Context, db *sql.DB, owner, id int64, mode string) (feeds.Extract, time.Time, bool) {
	var b []byte
	var saved time.Time
	var x feeds.Extract
	err := db.QueryRowContext(ctx, `SELECT x.payload,x.saved FROM article_extracts x JOIN articles a ON a.id=x.article JOIN feeds f ON f.id=a.feed
 WHERE a.owner=$1 AND a.id=$2 AND (CASE WHEN f.ad_policy='off' THEN f.cleanup ELSE f.ad_policy END)=$3 AND f.precache AND f.access_mode<>'subscriber'
 AND a.access_state NOT IN ('premium','registration','consent')
 AND x.saved>now()-interval '24 hours' AND x.payload IS NOT NULL`, owner, id, mode).Scan(&b, &saved)
	ok := err == nil && json.Unmarshal(b, &x) == nil && x.HTML != ""
	return x, saved, ok
}
