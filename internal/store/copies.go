package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"hash/fnv"
	"log"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/lib/pq"
)

type story struct {
	id, owner, published int64
	title, body, link    string
}

func canonicalLink(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return ""
	}
	u.Host = strings.ToLower(u.Host)
	if u.Port() == "443" && u.Scheme == "https" || u.Port() == "80" && u.Scheme == "http" {
		u.Host = strings.TrimSuffix(u.Host, ":"+u.Port())
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return ""
	}
	for k := range q {
		key := strings.ToLower(k)
		if strings.HasPrefix(key, "utm_") || key == "fbclid" || key == "gclid" || key == "mc_cid" || key == "mc_eid" {
			q.Del(k)
		}
	}
	u.RawQuery = q.Encode()
	u.ForceQuery = false
	if !strings.HasPrefix(u.Fragment, "/") && !strings.HasPrefix(u.Fragment, "!") {
		u.Fragment = ""
	}
	if (u.Path == "" || u.Path == "/") && u.RawQuery == "" && u.Fragment == "" {
		return ""
	}
	return u.String()
}

func words(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r) })
}
func key(s string) any {
	if s == "" {
		return nil
	}
	k := sha256.Sum256([]byte(s))
	return k[:]
}
func bodyKey(s string) any {
	if len(s) < 110 || len(strings.Fields(s)) < 18 {
		return nil
	}
	return key(strings.Join(strings.Fields(s), " "))
}
func shingles(w []string, n int) []int64 {
	var result []int64
	for i := 0; i+n <= len(w); i++ {
		h := fnv.New64a()
		for _, v := range w[i : i+n] {
			h.Write([]byte(v))
			h.Write([]byte{0})
		}
		result = append(result, int64(h.Sum64()))
	}
	slices.Sort(result)
	return slices.Compact(result)
}
func overlaps(a, b []int64, percent int) bool {
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	common := 0
	for i, j := 0, 0; i < len(a) && j < len(b); {
		switch {
		case a[i] == b[j]:
			common++
			i++
			j++
		case a[i] < b[j]:
			i++
		default:
			j++
		}
	}
	return common*100 >= percent*(len(a)+len(b)-common)
}
func numbers(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsNumber(r) })
}
func similar(a, b story, grams []int64) bool {
	if len(grams) < 40 || !slices.Equal(numbers(a.title+" "+a.body), numbers(b.title+" "+b.body)) {
		return false
	}
	ta, tb := shingles(words(a.title), 1), shingles(words(b.title), 1)
	return len(ta) >= 3 && len(tb) >= 3 && overlaps(ta, tb, 55) && overlaps(grams, shingles(words(b.body), 3), 82)
}

// Only compare to direct representatives. A chain of small edits cannot absorb an unrelated story.
func indexStory(ctx context.Context, tx *sql.Tx, a story) error {
	link, body := key(canonicalLink(a.link)), bodyKey(a.body)
	grams := shingles(words(a.body), 3)
	var sample []int64
	if len(grams) >= 40 {
		sample = grams[:8]
	}
	anchor, reason := a.id, ""
	rows, err := tx.QueryContext(ctx, `SELECT i.article,b.title,b.content,(i.link_key=$2) IS TRUE,(i.body_key=$3) IS TRUE
 FROM copy_index i JOIN articles b ON b.id=i.article
 WHERE i.owner=$1 AND i.anchor=i.article AND b.published BETWEEN $4::bigint-604800 AND $4::bigint+604800
 AND (i.link_key=$2 OR i.body_key=$3 OR i.samples && $5::bigint[])
 ORDER BY (i.link_key=$2) DESC NULLS LAST,(i.body_key=$3) DESC NULLS LAST,i.article LIMIT 32`,
		a.owner, link, body, a.published, pq.Array(sample))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var b story
		var sameLink, sameText bool
		if err := rows.Scan(&b.id, &b.title, &b.body, &sameLink, &sameText); err != nil {
			return err
		}
		switch {
		case sameLink:
			reason = "url"
		case sameText:
			reason = "text"
		case similar(a, b, grams):
			reason = "near"
		default:
			continue
		}
		anchor = b.id
		break
	}
	if err = rows.Err(); err != nil {
		return err
	}
	if err = rows.Close(); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE copy_index SET anchor=$2,reason=$3,link_key=$4,body_key=$5,samples=$6 WHERE article=$1`,
		a.id, anchor, reason, link, body, pq.Array(sample))
	return err
}

// IndexCopies handles existing subscriptions and new imports in bounded batches.
func IndexCopies(ctx context.Context, db *sql.DB) (int, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var locked bool
	if err = tx.QueryRowContext(ctx, "SELECT pg_try_advisory_xact_lock(61732462)").Scan(&locked); err != nil || !locked {
		return 0, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT a.id,a.owner,a.published,a.title,a.content,a.url
 FROM copy_index i JOIN articles a ON i.article=a.id WHERE i.anchor IS NULL
 ORDER BY i.article LIMIT 32 FOR UPDATE OF i SKIP LOCKED`)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var batch []story
	for rows.Next() {
		var a story
		if err = rows.Scan(&a.id, &a.owner, &a.published, &a.title, &a.body, &a.link); err != nil {
			return 0, err
		}
		batch = append(batch, a)
	}
	if err = rows.Err(); err != nil {
		return 0, err
	}
	for _, a := range batch {
		if err = indexStory(ctx, tx, a); err != nil {
			return 0, err
		}
	}
	return len(batch), tx.Commit()
}
func copyWorker(ctx context.Context, db *sql.DB) {
	for ctx.Err() == nil {
		if err := Wake(ctx, db); err != nil && ctx.Err() == nil {
			log.Print("reminder processing failed")
		}
		n, err := IndexCopies(ctx, db)
		if err != nil && ctx.Err() == nil {
			log.Print("duplicate index unavailable")
		}
		m, eventErr := IndexEvents(ctx, db)
		if eventErr != nil && ctx.Err() == nil {
			log.Print("event index unavailable")
		}
		delay := 10 * time.Second
		if n == 32 && err == nil || m == 32 && eventErr == nil {
			delay = 100 * time.Millisecond
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
	}
}
