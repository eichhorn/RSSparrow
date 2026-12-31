package store

import (
	"context"
	"database/sql"
	"github.com/eichhorn/rssparrow/internal/feeds"
)

// The caller holds the feed row lock after validating the worker generation.
func measure(ctx context.Context, tx *sql.Tx, j Job, m feeds.Measurement, failed bool) error {
	if m.Millis == 0 {
		return nil
	}
	_, err := tx.ExecContext(ctx, `UPDATE feeds SET http_status=nullif($2,0),latency=$3,
 feed_kind=coalesce(nullif($4,''),feed_kind),feed_encoding=coalesce(nullif($5,''),feed_encoding),
 redirect_host=nullif($6,'') WHERE id=$1`, j.ID, m.Status, m.Millis, m.Kind, m.Encoding, m.Redirect)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO feed_hours(feed,bucket,attempts,successes,elapsed,slowest,last_error,error_at)
 VALUES($1,date_trunc('hour',now(),'UTC'),1,CASE WHEN $2 THEN 0 ELSE 1 END,$3,$3,
 CASE WHEN $2 THEN concat_ws(' ',$4::text,nullif($5::int,0)) END, CASE WHEN $2 THEN now() END)
 ON CONFLICT(feed,bucket) DO UPDATE SET attempts=feed_hours.attempts+1,
 successes=feed_hours.successes+excluded.successes,elapsed=feed_hours.elapsed+excluded.elapsed,
 slowest=greatest(feed_hours.slowest,excluded.slowest),
 last_error=coalesce(excluded.last_error,feed_hours.last_error),error_at=coalesce(excluded.error_at,feed_hours.error_at)`,
		j.ID, failed, m.Millis, m.Issue, m.Status)
	return err
}
