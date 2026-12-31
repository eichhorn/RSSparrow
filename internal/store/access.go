package store

import (
	"context"
	"database/sql"
	"github.com/eichhorn/rssparrow/internal/feeds"
	"log"
	"time"
)

func accessWorker(ctx context.Context, db *sql.DB) {
	tick := time.NewTicker(3 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			var id, owner int64
			var address, feed string
			err := db.QueryRowContext(ctx, `WITH pick AS (
 SELECT recent.id,f.url FROM feeds f JOIN users u ON u.id=f.owner
 CROSS JOIN LATERAL (SELECT id,access_checked FROM articles WHERE feed=f.id ORDER BY id DESC LIMIT 60) recent
 WHERE u.enabled AND NOT f.paused AND f.access_mode<>'all' AND (recent.access_checked IS NULL OR recent.access_checked<now()-interval '2 days')
 ORDER BY recent.access_checked NULLS FIRST,recent.id DESC LIMIT 1)
 UPDATE articles a SET access_checked=now() FROM pick WHERE a.id=pick.id AND (a.access_checked IS NULL OR a.access_checked<now()-interval '2 days')
 RETURNING a.id,a.owner,a.url,pick.url`).Scan(&id, &owner, &address, &feed)
			if err == sql.ErrNoRows {
				continue
			}
			if err == nil {
				state, reason := feeds.CheckAccess(ctx, feed, address)
				_, err = db.ExecContext(ctx, `UPDATE articles a SET access_state=$1,access_reason=$2,access_checked=now() FROM feeds f WHERE a.id=$3 AND a.owner=$4 AND a.url=$5 AND f.id=a.feed AND f.url=$6 AND f.access_mode<>'all'`, state, reason, id, owner, address, feed)
			}
			if err != nil && ctx.Err() == nil {
				log.Print("access check failed")
			}
		}
	}
}
