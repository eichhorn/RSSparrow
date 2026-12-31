package store

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/eichhorn/rssparrow/internal/search"
	"github.com/lib/pq"
)

type Rule struct {
	TitleContains string `json:"titleContains,omitempty"`
	Exclude       bool   `json:"exclude,omitempty"`
	Author        string `json:"author,omitempty"`
	Access        string `json:"access,omitempty"`
	Minutes       int    `json:"minutes,omitempty"`
	Hours         int    `json:"hours,omitempty"`
	Offline       bool   `json:"offline,omitempty"`
	Mail          string `json:"mail,omitempty"`
	Summary       bool   `json:"summary,omitempty"`
	Archive       bool   `json:"archive"`
	Snooze        int    `json:"snooze"`
	WakeUnread    bool   `json:"wakeUnread"`
	Change        string `json:"change"`
	Name          string `json:"name"`
	Query         string `json:"query"`
	Zone          string `json:"zone"`
	Feed          int64  `json:"feed"`
	Folder        string `json:"folder"`
	Enabled       bool   `json:"enabled"`
	Updates       bool   `json:"updates"`
	Read          bool   `json:"read"`
	Star          bool   `json:"star"`
	Alert         bool   `json:"alert"`
	Stop          bool   `json:"stop"`
}

func (v Rule) External() bool {
	return v.Mail != "" || v.Summary
}

var ErrRule = errors.New("invalid rule")

// A source-only rule is explicit. Never turn an empty global query into a catch-all.
func (v Rule) Predicate(args *[]any) (string, error) {
	if v.Snooze < 0 || v.Snooze > 8760 || v.Archive && v.Snooze != 0 || v.Feed < 0 || v.Feed != 0 && v.Folder != "" || len(v.Folder) > 600 || len(v.Zone) > 80 || strings.Contains(v.Zone, "..") || strings.HasPrefix(v.Zone, "/") || v.Zone == "Local" || strings.ContainsRune(v.Folder, 0) {
		return "", ErrRule
	}
	if _, err := time.LoadLocation(v.Zone); err != nil {
		return "", ErrRule
	}
	bind := func(x any) string { *args = append(*args, x); return "$" + strconv.Itoa(len(*args)) }
	var terms []string
	if v.Exclude && (v.Offline || v.External() || v.Archive || v.Snooze != 0 || v.Alert || v.Star) {
		return "", ErrRule
	}
	if v.TitleContains != "" {
		if len(v.TitleContains) > 400 || strings.TrimSpace(v.TitleContains) != v.TitleContains || strings.ContainsRune(v.TitleContains, 0) {
			return "", ErrRule
		}
		terms = append(terms, "strpos(lower(a.title),lower("+bind(v.TitleContains)+"))>0")
	}
	if v.Minutes < 0 || v.Minutes > 1440 || v.Hours < 0 || v.Hours > 8760 || len(v.Author) > 300 || strings.ContainsRune(v.Author, 0) || v.Author != strings.TrimSpace(v.Author) || v.Offline && (v.Archive || v.Snooze != 0) {
		return "", ErrRule
	}
	if v.Author != "" {
		terms = append(terms, "strpos(lower(a.author),lower("+bind(v.Author)+"))>0")
	}
	if v.Minutes > 0 {
		terms = append(terms, `cardinality(regexp_split_to_array(trim(a.content),'\s+')) > `+bind((v.Minutes-1)*220))
	}
	if v.Hours > 0 {
		terms = append(terms, "a.published BETWEEN extract(epoch FROM now())::bigint-"+bind(v.Hours*3600)+"::bigint AND extract(epoch FROM now())::bigint")
	}
	if v.Access != "" {
		switch v.Access {
		case "open", "premium", "registration", "consent":
		default:
			return "", ErrRule
		}
		terms = append(terms, "a.access_state="+bind(v.Access))
	}
	if v.Feed != 0 {
		terms = append(terms, "a.feed="+bind(v.Feed))
	}
	if v.Folder != "" {
		terms = append(terms, "f.folders @> ARRAY["+bind(v.Folder)+"]::text[]")
	}
	if q := strings.TrimSpace(v.Query); q != "" {
		pred, err := search.Where(q, v.Zone, bind)
		if err != nil {
			return "", err
		}
		terms = append(terms, pred)
	}
	if v.Change != "" {
		if len(v.Change) > 320 || strings.TrimSpace(v.Change) == "" || strings.ContainsRune(v.Change, 0) || !v.Updates {
			return "", ErrRule
		}
		term := bind(v.Change)
		terms = append(terms, `EXISTS(SELECT 1 FROM article_versions v JOIN users u ON u.id=a.owner WHERE v.article=a.id AND v.edition=a.edition-1 AND v.replaced>now()-make_interval(days=>u.history_days) AND (
  length(lower(v.title))-length(replace(lower(v.title),lower(`+term+`),''))<>length(lower(a.title))-length(replace(lower(a.title),lower(`+term+`),'')) OR
  length(lower(v.content))-length(replace(lower(v.content),lower(`+term+`),''))<>length(lower(a.content))-length(replace(lower(a.content),lower(`+term+`),''))))`)
	}
	if len(terms) == 0 {
		return "", ErrRule
	}
	if v.Exclude {
		terms = append(terms, "NOT a.starred AND a.wake_at IS NULL AND NOT a.archived")
	}
	return strings.Join(terms, " AND "), nil
}

// Evaluate only rows returned by the ingestion upsert. Later rules see earlier changes.
func applyRules(ctx context.Context, tx *sql.Tx, owner int64, fresh, changed []int64) error {
	var raw []byte
	var revision int64
	err := tx.QueryRowContext(ctx, "SELECT items,revision FROM rule_sets WHERE owner=$1", owner).Scan(&raw, &revision)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	var rules []Rule
	if err = json.Unmarshal(raw, &rules); err != nil {
		return err
	}
	var immediate []Rule
	var access bool
	for _, v := range rules {
		if !v.Enabled {
			continue
		}
		if v.Access != "" {
			access = access || v.Access != ""
			continue
		}
		immediate = append(immediate, v)
	}
	blocked, err := runBatch(ctx, tx, owner, immediate, fresh, changed)
	if err != nil || !access {
		return err
	}
	ids := append(append([]int64{}, fresh...), changed...)
	var skip []int64
	for id := range blocked {
		skip = append(skip, id)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO workflow_wait(article,edition,revision,edited,needs_vector,needs_access)
 SELECT id,edition,$3,coalesce(id=ANY($4::bigint[]),false),false,f.access_mode<>'all' FROM
 (SELECT id,edition,feed FROM articles WHERE owner=$1 AND id=ANY($2::bigint[]) AND NOT coalesce(id=ANY($5::bigint[]),false)) candidates
 JOIN LATERAL (SELECT access_mode FROM feeds WHERE id=candidates.feed) f ON true
 ON CONFLICT(article) DO UPDATE SET edition=excluded.edition,revision=excluded.revision,edited=true,due=now(),expires=excluded.expires,needs_vector=false,needs_access=excluded.needs_access`, owner, pq.Array(ids), revision, pq.Array(changed), pq.Array(skip))
	return err
}
func runBatch(ctx context.Context, tx *sql.Tx, owner int64, rules []Rule, fresh, changed []int64) (map[int64]bool, error) {
	blocked := map[int64]bool{}
	for _, v := range rules {
		if !v.Enabled {
			continue
		}
		ids := make([]int64, 0, len(fresh)+len(changed))
		for _, id := range fresh {
			if !blocked[id] {
				ids = append(ids, id)
			}
		}
		if v.Updates {
			for _, id := range changed {
				if !blocked[id] {
					ids = append(ids, id)
				}
			}
		}
		if len(ids) == 0 {
			continue
		}
		matched, err := runOne(ctx, tx, owner, v, ids)
		if err != nil {
			return nil, err
		}
		if v.Stop || v.Exclude {
			for _, id := range matched {
				blocked[id] = true
			}
		}
	}
	_, err := tx.ExecContext(ctx, `DELETE FROM rule_events WHERE owner=$1 AND NOT EXISTS(SELECT FROM notices n WHERE n.event=rule_events.id AND NOT n.seen AND n.release_at>now()-interval '1 hour') AND id<(
 SELECT id FROM rule_events WHERE owner=$1 ORDER BY id DESC OFFSET 499 LIMIT 1)`, owner)
	return blocked, err
}

func (v Rule) Fingerprint() []byte {
	data, _ := json.Marshal(v)
	// Keep the original canonical form for deliveries queued before migration 036.
	data = bytes.Replace(data, []byte(`,"stop":`), []byte(`,"label":"","stop":`), 1)
	digest := sha256.Sum256(data)
	return digest[:]
}

func runOne(ctx context.Context, tx *sql.Tx, owner int64, v Rule, ids []int64) ([]int64, error) {
	var actions []string
	for k, on := range map[string]bool{"mail": v.Mail != "", "summary": v.Summary} {
		if on {
			actions = append(actions, k)
		}
	}
	args := []any{owner, pq.Array(ids), v.Read || v.Exclude, v.Star, v.Name, v.Alert, v.Archive || v.Exclude, v.Snooze, v.WakeUnread, v.Offline, v.Fingerprint(), pq.Array(actions)}
	pred, err := v.Predicate(&args)
	if err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `WITH receipts AS (
 INSERT INTO workflow_runs(owner,article,edition,name,definition)
 SELECT a.owner,a.id,a.edition,$5,$11::bytea FROM articles a JOIN feeds f ON f.id=a.feed
 WHERE a.owner=$1 AND a.id=ANY($2::bigint[]) AND (`+pred+`) ORDER BY a.id
 ON CONFLICT DO NOTHING RETURNING id,article),
 queued AS (INSERT INTO workflow_tasks(run,kind) SELECT id,unnest($12::text[]) FROM receipts),
 matched AS (
 UPDATE articles a SET offline_pick=offline_pick OR $10,
 read_op=CASE WHEN $3 AND NOT is_read THEN NULL ELSE read_op END,
 star_op=CASE WHEN $4 AND NOT starred THEN NULL ELSE star_op END,
 is_read=is_read OR $3, starred=starred OR $4,
 archived=CASE WHEN $7::boolean OR $8::int>0 THEN $7 ELSE archived END,
 wake_at=CASE WHEN $7 THEN NULL WHEN $8>0 THEN now()+make_interval(hours=>$8) ELSE wake_at END,
 wake_unread=CASE WHEN $7 OR $8>0 THEN $9::boolean AND $8>0 ELSE wake_unread END,
 filing_op=CASE WHEN $7 OR $8>0 THEN NULL ELSE filing_op END
 FROM receipts r WHERE a.id=r.article
 RETURNING a.id)
 INSERT INTO rule_events(owner,article,name,mark_read,star,alert,archive,snooze)
 SELECT $1,id,$5,$3,$4,$6,$7,$8 FROM matched RETURNING article`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []int64
	for rows.Next() {
		var id int64
		if err = rows.Scan(&id); err != nil {
			return nil, err
		}
		result = append(result, id)
	}
	return result, rows.Err()
}

// An explicit run operates on one saved rule and at most 100 unprocessed editions.
func RunSaved(ctx context.Context, tx *sql.Tx, owner int64, v Rule) (int, error) {
	args := []any{owner, v.Name}
	pred, err := v.Predicate(&args)
	if err != nil {
		return 0, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT a.id FROM articles a JOIN feeds f ON f.id=a.feed WHERE a.owner=$1 AND NOT EXISTS
 (SELECT FROM workflow_runs w WHERE w.owner=$1 AND w.article=a.id AND w.edition=a.edition AND w.name=$2)
 AND (`+pred+`) ORDER BY a.id DESC LIMIT 100 FOR UPDATE OF a`, args...)
	if err != nil {
		return 0, err
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err = rows.Scan(&id); err != nil {
			rows.Close()
			return 0, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if rows.Err() != nil {
		return 0, rows.Err()
	}
	matches, err := runOne(ctx, tx, owner, v, ids)
	if err == nil {
		_, err = tx.ExecContext(ctx, "DELETE FROM rule_events WHERE owner=$1 AND NOT EXISTS(SELECT FROM notices n WHERE n.event=rule_events.id AND NOT n.seen AND n.release_at>now()-interval '1 hour') AND id<(SELECT id FROM rule_events WHERE owner=$1 ORDER BY id DESC OFFSET 499 LIMIT 1)", owner)
	}
	return len(matches), err
}

// Access detection finishes after ingestion. Only consider the original edition and rule revision.
func ResumeRules(ctx context.Context, db *sql.DB) error {
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var owner, id int64
	var raw []byte
	var edited, ready, expired bool
	e = tx.QueryRowContext(ctx, `SELECT a.owner,a.id,rs.items,w.edited,
 (NOT w.needs_access OR a.access_reason<>'') AS ready,w.expires<now()
 FROM workflow_wait w JOIN articles a ON a.id=w.article JOIN users u ON u.id=a.owner
 LEFT JOIN rule_sets rs ON rs.owner=a.owner AND u.enabled AND rs.revision=w.revision AND w.edition=a.edition
 WHERE w.due<=now() ORDER BY w.due LIMIT 1 FOR UPDATE OF w SKIP LOCKED`).Scan(&owner, &id, &raw, &edited, &ready, &expired)
	if e != nil {
		return e
	}
	if !ready && !expired && raw != nil {
		_, e = tx.ExecContext(ctx, "UPDATE workflow_wait SET due=now()+interval '2 minutes' WHERE article=$1", id)
	} else {
		var rules []Rule
		if raw != nil {
			if e = json.Unmarshal(raw, &rules); e != nil {
				return e
			}
		}
		var selected []Rule
		for _, r := range rules {
			if r.Access != "" && (!edited || r.Updates) {
				selected = append(selected, r)
			}
		}
		if _, e = runBatch(ctx, tx, owner, selected, []int64{id}, nil); e != nil {
			return e
		}
		_, e = tx.ExecContext(ctx, "DELETE FROM workflow_wait WHERE article=$1", id)
	}
	if e != nil {
		return e
	}
	return tx.Commit()
}
