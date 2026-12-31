package web

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/eichhorn/rssparrow/internal/feeds"
)

// Articles always belong to an owner-scoped source. This reserved source only
// exists for unmatched imports and is excluded from feed_subscriptions.
const instapaperSourceURL = "https://instapaper.invalid/read-later"

func instapaperSource(ctx context.Context, tx *sql.Tx, owner int64) (int64, error) {
	var id int64
	err := tx.QueryRowContext(ctx, `SELECT id FROM feeds WHERE owner=$1 AND url=$2`, owner, instapaperSourceURL).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		err = tx.QueryRowContext(ctx, `INSERT INTO feeds(owner,url,title,paused) VALUES($1,$2,'Instapaper',true)
 ON CONFLICT(owner,url) DO UPDATE SET paused=true RETURNING id`, owner, instapaperSourceURL).Scan(&id)
	}
	return id, err
}

// Use the provider's reader for private text uploads and non-shareable URLs.
// Never store a signed link, inject provider HTML or fetch a publisher on import.
func instapaperArticle(b instapaperBookmark) (address, title, description, author string, published int64) {
	if b.PrivateSource == "" {
		address = instapaperURL(b.URL)
	}
	if address == "" {
		address = instapaperHost + "/read/" + strconv.FormatInt(b.ID, 10)
	}
	title = feeds.Plain(b.Title, 1200)
	if title == "" {
		title = address
	}
	description = feeds.Plain(b.Description, 16000)
	author = feeds.Plain(b.Author, 500)
	published = b.PubTime
	if published <= 0 || published > 253402300799 {
		published = b.Time
	}
	if published <= 0 || published > 253402300799 {
		published = time.Now().Unix()
	}
	return
}

// Called inside the sync transaction only for a previously unmapped bookmark.
// Prefer the user's existing copy. Initial archive history must not move an
// unrelated live article out of the inbox, nor clear a scheduled local save.
func importInstapaperArticle(ctx context.Context, tx *sql.Tx, owner int64, b instapaperBookmark, archived bool) (int64, error) {
	if b.ID <= 0 {
		return 0, nil
	}
	address, title, description, author, published := instapaperArticle(b)
	original := address
	if b.PrivateSource == "" && !strings.ContainsRune(b.URL, 0) && instapaperURL(b.URL) == address {
		original = b.URL
	}
	var id int64
	var saved bool
	err := tx.QueryRowContext(ctx, `SELECT a.id,a.wake_at IS NOT NULL FROM articles a
 WHERE a.owner=$1 AND md5(a.url) IN (md5($2),md5($3)) AND a.url IN ($2,$3)
 AND (NOT $4 OR a.archived OR a.wake_at IS NOT NULL)
 AND NOT EXISTS (SELECT FROM instapaper_items m WHERE m.owner=a.owner AND m.article=a.id)
 ORDER BY (a.wake_at IS NOT NULL) DESC, a.archived, a.id DESC LIMIT 1 FOR UPDATE OF a`,
		owner, address, original, archived).Scan(&id, &saved)
	if err == nil {
		if !archived && !saved {
			_, err = tx.ExecContext(ctx, `UPDATE articles SET archived=false,wake_at='infinity',wake_unread=false,filing_op=NULL WHERE owner=$1 AND id=$2`, owner, id)
		}
		return id, err
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	source, err := instapaperSource(ctx, tx, owner)
	if err != nil {
		return 0, err
	}
	// The same guard as the portable import prevents a new-article webhook
	// storm, including any external disclosure of private bookmark metadata.
	if _, err := tx.ExecContext(ctx, "SET LOCAL rssparrow.importing='yes'"); err != nil {
		return 0, err
	}
	uid := sha256.Sum256([]byte("instapaper/" + strconv.FormatInt(b.ID, 10)))
	err = tx.QueryRowContext(ctx, `INSERT INTO articles(owner,feed,uid,title,url,content,author,published,archived,wake_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,CASE WHEN NOT $9 THEN 'infinity'::timestamptz END)
 ON CONFLICT(feed,uid) DO UPDATE SET wake_at=CASE WHEN NOT excluded.archived THEN coalesce(articles.wake_at,excluded.wake_at) ELSE articles.wake_at END,
 archived=articles.archived AND excluded.archived RETURNING id`,
		owner, source, uid[:], title, address, description, author, published, archived).Scan(&id)
	return id, err
}
