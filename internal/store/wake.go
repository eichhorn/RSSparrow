package store

import (
	"context"
	"database/sql"
)

// Claim a bounded batch so multiple workers can safely drain overdue reminders.
func Wake(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `WITH due AS (
 SELECT id FROM articles WHERE wake_at<=now() ORDER BY wake_at LIMIT 256 FOR UPDATE SKIP LOCKED)
 UPDATE articles a SET wake_at=NULL, filing_op=NULL,
 is_read=is_read AND NOT wake_unread,
 read_at=CASE WHEN wake_unread THEN NULL ELSE read_at END,
 read_op=CASE WHEN wake_unread THEN NULL ELSE read_op END,
 wake_unread=false FROM due WHERE a.id=due.id`)
	return err
}
