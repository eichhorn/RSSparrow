package web

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/lib/pq"
	"golang.org/x/net/html"
)

// All index operations use the same eligibility and revision checks.
const candidates40 = `WITH candidates AS MATERIALIZED (
 SELECT a.id,a.edition,a.published,x.saved AS extracted,coalesce(nullif(f.alias,''),f.title) AS source
 FROM search_jobs j JOIN users u ON u.id=j.owner AND u.enabled
 JOIN ai_preferences p ON p.owner=j.owner
 JOIN feed_subscriptions f ON f.owner=j.owner JOIN visible_articles a ON a.feed=f.id AND a.owner=j.owner
 LEFT JOIN article_extracts x ON j.use_full AND f.precache AND x.article=a.id AND x.payload IS NOT NULL
 WHERE j.owner=$1 AND j.generation=$2 AND NOT f.muted AND f.access_mode<>'subscriber'
 AND f.url NOT LIKE 'https://newsletter.invalid/%' AND a.access_state NOT IN ('premium','registration','consent')
 AND NOT coalesce((p.config->'exclude') @> jsonb_build_array(f.id),false)
 AND a.published >= extract(epoch from now())::bigint-j.days*86400
 ORDER BY a.published DESC,a.id DESC LIMIT 2000
) `
const ready40 = ` v.generation=$2 AND v.article=c.id AND v.edition=c.edition AND v.extracted IS NOT DISTINCT FROM c.extracted `

func (v aiState) searchStamp() string {
	p, _ := v.selected()
	if p.Local() {
		return v.stamp() + "-local"
	}
	return v.stamp() + "-remote"
}

func cutoff41(model string) float64 {
	switch name := strings.ToLower(model); {
	case strings.Contains(name, "bge-m3"):
		return 0.43
	case strings.Contains(name, "nomic-embed-text"):
		return 0.65
	default:
		return 0.45
	}
}

type searchStatus struct {
	Minimum                                    float64
	Generation                                 int64
	Days, Total, Indexed                       int
	Full, Automatic, Running, Available, Local bool
	Revision, Endpoint, Model, Issue           string
	Bytes                                      int64
	Seconds                                    float64
}

func (s *Server) searchStatus(ctx context.Context, id int64, v aiState) (searchStatus, error) {
	p, _ := v.selected()
	d := searchStatus{Revision: v.searchStamp(), Days: 30}
	if v.active() {
		d.Endpoint, d.Model, d.Local = p.Base, p.Embedding, p.Local()
		d.Available = strings.TrimSpace(p.Embedding) != "" && p.Validate(v.Prefs.Own, v.Policy.LocalOnly) == nil && !(p.Local() && strings.Contains(strings.ToLower(p.Embedding), "cloud"))
	}
	d.Minimum = cutoff41(d.Model)
	err := s.db.QueryRowContext(ctx, `SELECT generation,days,use_full,automatic,due IS NOT NULL,issue,seconds_per_item FROM search_jobs WHERE owner=$1 AND stamp=$2`, id, d.Revision).Scan(&d.Generation, &d.Days, &d.Full, &d.Automatic, &d.Running, &d.Issue, &d.Seconds)
	if err == sql.ErrNoRows {
		return d, nil
	}
	if err != nil {
		return d, err
	}
	err = s.db.QueryRowContext(ctx, candidates40+`SELECT count(*),count(v.article),coalesce(sum(pg_column_size(v.embedding)),0) FROM candidates c LEFT JOIN search_vectors v ON `+ready40, id, d.Generation).Scan(&d.Total, &d.Indexed, &d.Bytes)
	return d, err
}

func (s *Server) semantic(w http.ResponseWriter, r *http.Request, a actor) error {
	ctx := r.Context()
	if r.Method == "DELETE" {
		if _, e := s.db.ExecContext(ctx, "DELETE FROM search_jobs WHERE owner=$1", a.ID); e != nil {
			return e
		}
		return ok(w)
	}
	v, e := s.aiState(ctx, a.ID)
	if e != nil {
		return e
	}
	d, e := s.searchStatus(ctx, a.ID, v)
	if e != nil {
		return e
	}
	if r.Method == "GET" || r.Method == "HEAD" {
		return jsonOut(w, d)
	}
	var in struct {
		Revision, Mode, Query, Endpoint, Model, Filter, Zone string
		Minimum                                              *float64
		Similar                                              int64
		Local                                                bool
		Days                                                 int
		Full, Automatic, Consent                             bool
		Generation                                           int64
	}
	if decode(r, &in) != nil {
		return invalid
	}
	if !d.Available || in.Endpoint != d.Endpoint || in.Model != d.Model || in.Local != d.Local || in.Revision != d.Revision || in.Generation != d.Generation {
		return problem{409, "settings_changed"}
	}
	if r.Method == "PUT" {
		if !in.Consent || in.Days != 7 && in.Days != 30 && in.Days != 90 && in.Days != 365 {
			return invalid
		}
		tx, e := s.db.BeginTx(ctx, nil)
		if e != nil {
			return e
		}
		defer tx.Rollback()
		if _, e = tx.ExecContext(ctx, "DELETE FROM search_jobs WHERE owner=$1 AND generation=$2", a.ID, d.Generation); e != nil {
			return e
		}
		_, e = tx.ExecContext(ctx, `INSERT INTO search_jobs(owner,stamp,days,use_full,automatic) VALUES($1,$2,$3,$4,$5)`, a.ID, v.searchStamp(), in.Days, in.Full, in.Automatic)
		if e != nil {
			return e
		}
		if e = tx.Commit(); e != nil {
			return e
		}
		return ok(w)
	}
	q := strings.TrimSpace(in.Query)
	if (q == "" && in.Similar == 0) || in.Similar < 0 || (in.Similar != 0 && q != "") || len(q) > 600 || strings.ContainsRune(q, 0) || in.Mode != "semantic" && in.Mode != "hybrid" {
		return invalid
	}
	if d.Indexed == 0 {
		return problem{409, "index_empty"}
	}
	minimum := d.Minimum
	if in.Minimum != nil {
		minimum = *in.Minimum
	}
	if minimum < 0 || minimum > 1 {
		return invalid
	}
	args := []any{a.ID, d.Generation, nil, minimum}
	predicate := "TRUE"
	if strings.TrimSpace(in.Filter) != "" {
		predicate, e = searchWhere(in.Filter, in.Zone, func(value any) string { args = append(args, value); return "$" + strconv.Itoa(len(args)) })
		if e != nil {
			return e
		}
	}
	if in.Similar > 0 {
		var ref pq.Float32Array
		err := s.db.QueryRowContext(ctx, candidates40+`SELECT v.embedding FROM candidates c JOIN search_vectors v ON `+ready40+` WHERE c.id=$3`, a.ID, d.Generation, in.Similar).Scan(&ref)
		if err == sql.ErrNoRows {
			return problem{404, "not_indexed"}
		}
		if err != nil {
			return err
		}
		args[2] = ref
		args = append(args, in.Similar)
		predicate += " AND a.id<>$" + strconv.Itoa(len(args))
		return s.ranked(w, r, a.ID, d.Generation, "", len(ref), predicate, args)
	}
	vec, e := s.embeddings(ctx, a.ID, v, []string{q})
	if e != nil {
		return e
	}
	args[2] = pq.Array(vec[0])
	return s.ranked(w, r, a.ID, d.Generation, q, len(vec[0]), predicate, args)
}

var quota40 = problem{429, "monthly_limit"}

func (s *Server) embeddings(ctx context.Context, id int64, v aiState, texts []string) ([][]float32, error) {
	p, box := v.selected()
	if !v.active() || p.Validate(v.Prefs.Own, v.Policy.LocalOnly) != nil {
		return nil, invalid
	}
	client, e := aiClient(id, v.Prefs.Own, p, box)
	if e != nil {
		return nil, e
	}
	// Embedding pricing differs from text generation. Reserve one unpriced request per batch.
	var calls int
	e = s.db.QueryRowContext(ctx, `INSERT INTO ai_usage(owner,month,calls,unpriced) VALUES($1,date_trunc('month',now() AT TIME ZONE 'UTC')::date,1,1)
 ON CONFLICT(owner,month) DO UPDATE SET calls=ai_usage.calls+1,unpriced=ai_usage.unpriced+1 WHERE ai_usage.calls<$2 RETURNING calls`, id, v.Policy.Limit).Scan(&calls)
	if e == sql.ErrNoRows {
		return nil, quota40
	}
	if e != nil {
		return nil, e
	}
	vectors, e := client.Embed(ctx, texts)
	if e != nil {
		return nil, problem{502, "embedding_failed"}
	}
	return vectors, nil
}

// Run indexing in the process that holds the configured provider credentials.
func ScheduleIndex(ctx context.Context, db *sql.DB) {
	s := Server{db: db}
	tick := time.NewTicker(4 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			s.indexNext(ctx)
		}
	}
}

func (s *Server) indexNext(ctx context.Context) {
	var owner, gen int64
	var stamp string
	e := s.db.QueryRowContext(ctx, `UPDATE search_jobs SET due=now()+interval '2 minutes' WHERE owner=(
 SELECT owner FROM search_jobs WHERE due<=now() ORDER BY due LIMIT 1 FOR UPDATE SKIP LOCKED)
 RETURNING owner,generation,stamp`).Scan(&owner, &gen, &stamp)
	if e != nil {
		return
	}
	v, e := s.aiState(ctx, owner)
	if e != nil {
		return
	}
	if !v.active() || stamp != v.searchStamp() {
		_, _ = s.db.ExecContext(ctx, "DELETE FROM search_jobs WHERE generation=$1", gen)
		return
	}
	start := time.Now()
	n, e := s.indexBatch(ctx, owner, gen, v)
	issue := ""
	if errors.Is(e, quota40) {
		issue = "quota"
	} else if e != nil {
		issue = "provider"
	}
	seconds := (time.Since(start).Seconds() + 4) / float64(max(n, 1))
	_, _ = s.db.ExecContext(ctx, `UPDATE search_jobs SET issue=$2::text,
 seconds_per_item=CASE WHEN $3::int>0 THEN $4 ELSE seconds_per_item END,
 due=CASE WHEN $2='quota' THEN (date_trunc('month',now() AT TIME ZONE 'UTC')+interval '1 month') AT TIME ZONE 'UTC'
 WHEN $2<>'' THEN NULL WHEN $3>0 THEN now() WHEN automatic THEN now()+interval '5 minutes' END WHERE generation=$1`, gen, issue, n, seconds)
}

func extract40(payload []byte, fallback string) string { return extractText(payload, fallback, 6000) }
func extractText(payload []byte, fallback string, limit int) string {
	var x struct{ HTML string }
	if len(payload) == 0 || json.Unmarshal(payload, &x) != nil {
		return fallback
	}
	z := html.NewTokenizer(strings.NewReader(x.HTML))
	var b strings.Builder
	for b.Len() < limit {
		t := z.Next()
		if t == html.ErrorToken {
			break
		}
		if t == html.TextToken {
			b.Write(z.Text())
			b.WriteByte(' ')
		}
	}
	if strings.TrimSpace(b.String()) == "" {
		return fallback
	}
	return b.String()
}

func (s *Server) indexBatch(ctx context.Context, id, gen int64, v aiState) (int, error) {
	if _, e := s.db.ExecContext(ctx, candidates40+`DELETE FROM search_vectors v WHERE v.generation=$2 AND NOT EXISTS(SELECT 1 FROM candidates c WHERE `+ready40+")", id, gen); e != nil {
		return 0, e
	}
	rows, e := s.db.QueryContext(ctx, candidates40+`SELECT c.id,c.edition,c.extracted,left(a.title,300),left(a.content,1600),x.payload
 FROM candidates c JOIN articles a ON a.id=c.id LEFT JOIN article_extracts x ON x.article=c.id AND x.saved=c.extracted
 LEFT JOIN search_vectors v ON `+ready40+` WHERE v.article IS NULL ORDER BY c.published DESC,c.id DESC LIMIT 8`, id, gen)
	if e != nil {
		return 0, e
	}
	defer rows.Close()
	type doc struct {
		id, edition int64
		saved       sql.NullTime
	}
	var docs []doc
	var texts []string
	for rows.Next() {
		var d doc
		var title, body string
		var payload []byte
		if e = rows.Scan(&d.id, &d.edition, &d.saved, &title, &body, &payload); e != nil {
			return 0, e
		}
		docs = append(docs, d)
		content := []rune(extract40(payload, body))
		texts = append(texts, title+"\n"+string(content[:min(len(content), 1600)]))
	}
	if e = rows.Err(); e != nil || len(docs) == 0 {
		return 0, e
	}
	vectors, e := s.embeddings(ctx, id, v, texts)
	if e != nil {
		return 0, e
	}
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return 0, e
	}
	defer tx.Rollback()
	result, e := tx.ExecContext(ctx, "UPDATE search_jobs SET dimensions=$2 WHERE generation=$1 AND dimensions IN (0,$2)", gen, len(vectors[0]))
	if e != nil {
		return 0, e
	}
	if count, _ := result.RowsAffected(); count == 0 {
		return 0, invalid
	}
	for i, d := range docs {
		_, e = tx.ExecContext(ctx, `INSERT INTO search_vectors(generation,article,edition,extracted,embedding)
 SELECT $1,id,edition,$4,$5 FROM articles WHERE owner=$2 AND id=$3 AND edition=$6 ON CONFLICT DO NOTHING`, gen, id, d.id, d.saved, pq.Array(vectors[i]), d.edition)
		if e != nil {
			return 0, e
		}
	}
	return len(docs), tx.Commit()
}

func (s *Server) ranked(w http.ResponseWriter, r *http.Request, id, gen int64, q string, dimensions int, predicate string, args []any) error {
	ctx := r.Context()
	var dims int
	var vector bool
	if e := s.db.QueryRowContext(ctx, `SELECT dimensions,EXISTS(SELECT FROM pg_extension WHERE extname='vector' AND extnamespace='public'::regnamespace) FROM search_jobs WHERE owner=$1 AND generation=$2`, id, gen).Scan(&dims, &vector); e != nil {
		return e
	}
	if dims != dimensions {
		return problem{409, "dimension_changed"}
	}
	score := `(SELECT sum(x::float8*y) FROM unnest(v.embedding,$3::real[]) AS pairs(x,y))`
	if vector {
		score = `1-(v.embedding::public.vector OPERATOR(public.<=>) ($3::real[])::public.vector)`
	}
	lexical := "0::real"
	if q != "" {
		args = append(args, q)
		query := "plainto_tsquery('simple',$" + strconv.Itoa(len(args)) + ")"
		// ts_rank can be positive for missing terms. Only matched documents
		// qualify for the lexical list, independently of the cosine cutoff.
		lexical = `CASE WHEN a.search @@ ` + query + ` THEN ts_rank(setweight(to_tsvector('simple',a.title),'A') || a.search,` + query + `) ELSE 0 END`
	}
	return s.raw(w, r, candidates40+`, scores AS MATERIALIZED (
 SELECT c.id,c.source,c.published,a.title,left(a.content,170) AS excerpt,`+score+` AS similarity,`+lexical+` AS lexical
 FROM candidates c JOIN search_vectors v ON `+ready40+` JOIN articles a ON a.id=c.id JOIN feeds f ON f.id=a.feed
 WHERE `+predicate+`
 ), ranked AS (
 SELECT *,CASE WHEN similarity >= $4::float8 THEN 1.0/(60+row_number() OVER(ORDER BY similarity DESC,id DESC)) ELSE 0 END+
 CASE WHEN lexical>0 THEN 1.0/(60+row_number() OVER(ORDER BY lexical DESC,id DESC)) ELSE 0 END AS relevance
 FROM scores WHERE similarity >= $4 OR lexical>0)
 SELECT coalesce(json_agg(t),'[]') FROM (SELECT id,title,source,published,excerpt,lexical>0 AS keyword,similarity FROM ranked ORDER BY relevance DESC,similarity DESC,id DESC LIMIT 40)t`, args...)
}
