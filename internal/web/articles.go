package web

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/lib/pq"
)

func (s *Server) articles(w http.ResponseWriter, r *http.Request, a actor) error {
	if r.Method == "PATCH" {
		var flags struct {
			Read *bool `json:"is_read"`
			Star *bool `json:"starred"`
		}
		if err := decode(r, &flags); err != nil {
			return err
		}
		if flags.Read == nil && flags.Star == nil {
			return invalid
		}
		return s.setFlags(w, r, a, flags.Read, flags.Star)
	}
	if r.PathValue("id") != "" {
		return s.raw(w, r, `SELECT row_to_json(t) FROM (SELECT id,access_state,access_reason,title,url,coalesce(filtered_body,content) AS content,archived,wake_unread,wake_at IS NOT NULL AS later,
    CASE WHEN isfinite(wake_at) THEN extract(epoch from wake_at)::bigint END AS wake,articles.edition,articles.opened_edition,(articles.edition>1 AND EXISTS(SELECT 1 FROM article_versions v JOIN users u ON u.id=articles.owner WHERE v.article=articles.id AND v.edition>=articles.edition-u.history_limit AND v.replaced>now()-make_interval(days=>u.history_days))) has_versions,published,feed,is_read,starred,(SELECT json_object_agg(CASE WHEN full_text THEN 'full' ELSE 'feed' END,json_build_object('fraction',fraction,'revision',revision)) FROM reader_positions WHERE article=articles.id) positions
    FROM articles WHERE owner=$1 AND id=$2)t`, a.ID, resourceID(r))
	}
	return s.articlePage(w, r, a, articleScope{markRead: r.Method == http.MethodPost})
}

type articleScope struct {
	keep     []int64
	markRead bool
	filing   *filingRequest
}

// feedVisit is a read-only list query. The body keeps long visits out of URLs.
// Only the unread predicate changes. Ownership, feed and filing still apply.
func (s *Server) feedVisit(w http.ResponseWriter, r *http.Request, a actor) error {
	var visit struct {
		Keep []int64 `json:"keep"`
	}
	if r.URL.Query().Has("through") || decode(r, &visit) != nil || len(visit.Keep) == 0 {
		return invalid
	}
	return s.articlePage(w, r, a, articleScope{keep: visit.Keep})
}

func (s *Server) articlePage(w http.ResponseWriter, r *http.Request, a actor, scope articleScope) error {
	q := r.URL.Query()
	view := q.Get("view")
	bulk := scope.markRead || scope.filing != nil
	if len(scope.keep) > 0 {
		if view != "unread" || q.Get("feed") == "" || q.Has("q") {
			return invalid
		}
		for _, id := range scope.keep {
			if id <= 0 {
				return invalid
			}
		}
	}
	if view == "snoozed" {
		view = "later"
	}
	priority, err := parsePriority(q)
	if err != nil {
		return err
	}
	limit := 50
	if q.Has("limit") {
		n, err := strconv.Atoi(q.Get("limit"))
		if err != nil || n < 1 || n > 100 {
			return invalid
		}
		limit = n
	}
	sortCol, direction, op := "id", " DESC", "<"
	switch view {
	case "", "all", "unread":
		// Preserve arrival order for API clients that omit an explicit sort.
		if view != "unread" && q.Get("sort") != "oldest" && q.Get("sort") != "newest" {
			break
		}
		sortCol = "published"
		if q.Get("sort") == "oldest" {
			direction = " ASC"
			op = ">"
		}
	case "later", "archive":
		// Imports may arrive in reverse order over several pages. Use the same
		// date and ID tuple for ordering and keyset pagination.
		sortCol = "published"
	case "updated":
		sortCol = "updated_at"
	case "recent":
		sortCol = "read_at"
	}
	args := []any{a.ID}
	projection := `a.id,a.access_state,a.access_reason,(SELECT max(id) FROM articles WHERE owner=$1) AS watermark,a.title,a.published,a.read_at,a.updated_at,a.thumbnail,a.archived,a.wake_unread,a.wake_at IS NOT NULL AS later,
    CASE WHEN isfinite(a.wake_at) THEN extract(epoch from a.wake_at)::bigint END AS wake,a.edition,a.opened_edition,(a.edition>1 AND EXISTS(SELECT 1 FROM article_versions v JOIN users u ON u.id=a.owner WHERE v.article=a.id AND v.edition>=a.edition-u.history_limit AND v.replaced>now()-make_interval(days=>u.history_days))) has_versions,a.feed,a.is_read,a.starred,left(a.content,160) summary,
 (SELECT max(fraction) FROM reader_positions WHERE article=a.id) progress,
    coalesce(nullif(f.alias,''),f.title) AS source`
	from := " FROM visible_articles a JOIN feeds f ON f.id=a.feed"
	query := " WHERE a.owner=$1"
	pageAfter := ""
	mode := q.Get("group")
	if mode != "" && mode != "smart" && mode != "exact" {
		return invalid
	}
	bind := func(v any) string { args = append(args, v); return "$" + strconv.Itoa(len(args)) }
	weightPrefix, weightField := "", ""
	if priority.weighted && !bulk {
		weightPrefix = priority.weights(bind)
		from += " JOIN weights w ON w.id=a.feed"
		weightField = ",w.tier"
		projection += weightField
	}
	for _, key := range []string{"feed", "before"} {
		if !q.Has(key) {
			continue
		}
		id, err := strconv.ParseInt(q.Get(key), 10, 64)
		if err != nil || id < 1 {
			return invalid
		}
		if key == "feed" {
			query += " AND a.feed=" + bind(id)
		} else {
			ref := bind(id)
			pageAfter = " AND (a." + sortCol + ",a.id)" + op + "(SELECT " + sortCol + ",id FROM articles WHERE owner=$1 AND id=" + ref + ")"
			if weightPrefix != "" {
				sign := ""
				if op == ">" {
					sign = "-"
				}
				pageAfter = " AND (" + sign + "w.tier,a.published,a.id)" + op + "(SELECT " + sign + "cw.tier,c.published,c.id FROM articles c JOIN weights cw ON cw.id=c.feed WHERE c.owner=$1 AND c.id=" + ref + ")"
			}
		}
	}
	switch view {
	case "archive":
		query += " AND a.archived"
	case "later":
		query += " AND a.wake_at IS NOT NULL"
	case "starred":
	default:
		if strings.TrimSpace(q.Get("q")) == "" {
			query += " AND NOT a.archived AND a.wake_at IS NULL"
		}
	}
	if !q.Has("feed") && view != "starred" && view != "archive" && view != "later" && excludeMuted(strings.TrimSpace(q.Get("q"))) {
		query += " AND NOT f.muted"
	}
	switch view {
	case "updated", "recent":
		query += " AND a." + sortCol + " IS NOT NULL"
	case "starred":
		query += " AND a.starred"
	case "unread":
		if len(scope.keep) > 0 {
			query += " AND (NOT a.is_read OR a.id=ANY(" + bind(pq.Array(scope.keep)) + "::bigint[]))"
		} else {
			query += " AND NOT a.is_read"
		}
	case "", "all", "archive", "later":
	default:
		return invalid
	}
	if name := q.Get("folder"); name != "" {
		query += " AND f.folders @> ARRAY[" + bind(name) + "]::text[]"
	}
	if term := strings.TrimSpace(q.Get("q")); term != "" {
		predicate, err := searchWhere(term, q.Get("zone"), bind)
		if err != nil {
			return err
		}
		query += " AND " + predicate
	}
	if q.Has("loose") {
		query += " AND cardinality(f.folders)=0"
	}
	if q.Get("active") == "1" {
		query += " AND NOT f.muted AND NOT a.archived AND a.wake_at IS NULL"
	}
	// Apply the original scope before ranking. A filtered or muted copy must
	// never replace the first visible article, even across a cursor boundary.
	join := " JOIN copy_index ci ON ci.article=a.id AND ci.owner=a.owner"
	eligible := "NOT ci.separate AND ci.anchor IS NOT NULL"
	if mode == "exact" {
		eligible += " AND ci.reason<>'near'"
	}
	cluster := q.Get("cluster") == "1"
	if q.Has("cluster") && !cluster || q.Has("event") && (!cluster || q.Has("copies")) {
		return invalid
	}
	if mode == "" {
		eligible += " AND ci.article=ci.anchor"
	}
	overlay := ""
	if q.Get("aiGroups") == "1" && (cluster || mode == "smart") && (!bulk || q.Has("event") || q.Has("copies")) {
		overlay, err = s.overlay42(r.Context(), a.ID, mode == "smart", cluster, bind)
		if err != nil {
			return err
		}
	}
	eventJoin := " LEFT JOIN copy_index seed ON seed.article=ci.anchor AND seed.owner=ci.owner"
	if q.Has("event") {
		id, err := strconv.ParseInt(q.Get("event"), 10, 64)
		if err != nil || id < 1 {
			return invalid
		}
		from += join + eventJoin
		query += " AND " + eligible + " AND seed.event_id=" + bind(id)
		projection += ",seed.event_id AS event_group"
	}
	if q.Has("copies") {
		group, err := strconv.ParseInt(q.Get("copies"), 10, 64)
		if err != nil || group < 1 || mode == "" {
			return invalid
		}
		from += join
		query += " AND " + eligible + " AND ci.anchor=" + bind(group)
		projection += ",ci.reason AS copy_reason,ci.anchor AS copy_group"
	}
	if bulk {
		top, err := strconv.ParseInt(q.Get("through"), 10, 64)
		if err != nil || top <= 0 {
			return invalid
		}
		ids := "SELECT a.id" + from + query + pageAfter + " AND a.id<=" + bind(top)
		if overlay != "" {
			ids = "WITH " + overlay + ids
		}
		if scope.filing != nil {
			if !q.Has("copies") && !q.Has("event") {
				return invalid
			}
			return s.fileRows(w, r, ids, args, *scope.filing, true)
		}
		return s.bulkFlags(w, r, a, ids, args)
	}
	order := "a." + sortCol + direction + ",a.id" + direction
	outerOrder := "t." + sortCol + direction + ",t.id" + direction
	if weightPrefix != "" {
		order = "w.tier DESC, " + order
		outerOrder = "t.tier DESC, " + outerOrder
	}
	prefix := ""
	if cluster && !q.Has("copies") && !q.Has("event") {
		// Resolve event membership within the current scope. A single visible
		// source or a set of syndicated copies falls back to copy ranking.
		prefix = `WITH candidates AS (
  SELECT a.id,a.feed,a.published,a.read_at,a.updated_at,ci.anchor,ci.reason,seed.event_id` + weightField +
			from + join + eventJoin + query + " AND " + eligible + ` AND (
   seed.event_id IN (SELECT event_id FROM copy_index WHERE owner=$1 AND event_id<>article)
   OR ci.anchor IN (SELECT anchor FROM copy_index WHERE owner=$1 AND anchor<>article AND NOT separate))
 ), events AS (
  SELECT event_id,array_agg(DISTINCT feed ORDER BY feed) AS sources FROM candidates
  WHERE event_id IS NOT NULL GROUP BY event_id
  HAVING count(DISTINCT feed)>1 AND count(DISTINCT anchor)>1
 ), ranked AS (
  SELECT a.id,a.anchor,e.event_id,e.sources,
   row_number() OVER (PARTITION BY coalesce(e.event_id,-a.anchor) ORDER BY ` + strings.ReplaceAll(order, "w.tier", "a.tier") + `) AS rank,
   count(*) OVER (PARTITION BY coalesce(e.event_id,-a.anchor)) AS copies,
   bool_or(a.reason IN ('near','semantic')) OVER (PARTITION BY coalesce(e.event_id,-a.anchor)) AS approximate, bool_or(a.reason IN ('semantic','related')) OVER (PARTITION BY coalesce(e.event_id,-a.anchor)) ai_group
  FROM candidates a LEFT JOIN events e ON e.event_id=a.event_id
 ) `
		from += join + eventJoin + " LEFT JOIN ranked r ON r.id=a.id"
		query += " AND (r.rank IS NULL OR r.rank=1)"
		projection += `,(ci.anchor IS NULL OR seed.event_id IS NULL) AS index_pending,ci.separate,
  coalesce(r.copies,1) copies,r.approximate,r.ai_group,r.event_id AS event_group,r.sources,
  CASE WHEN r.copies>1 AND r.event_id IS NULL THEN r.anchor END AS copy_group`
	} else if mode != "" && !q.Has("copies") && !q.Has("event") {
		// Rank only actual duplicate candidates, not an entire account archive.
		prefix = `WITH ranked AS (SELECT a.id,ci.anchor,
   row_number() OVER (PARTITION BY ci.anchor ORDER BY ` + order + `) AS rank,
   count(*) OVER (PARTITION BY ci.anchor) AS copies,
   bool_or(ci.reason IN ('near','semantic')) OVER (PARTITION BY ci.anchor) AS approximate, bool_or(ci.reason='semantic') OVER (PARTITION BY ci.anchor) ai_group` + from + join + query +
			" AND " + eligible + ` AND ci.anchor IN (SELECT anchor FROM copy_index
    WHERE owner=$1 AND anchor<>article AND NOT separate)) `
		from += join + " LEFT JOIN ranked r ON r.id=a.id"
		query += " AND (r.rank IS NULL OR r.rank=1)"
		projection += ",ci.anchor IS NULL AS index_pending,ci.separate,coalesce(r.copies,1) copies,r.approximate,r.ai_group,CASE WHEN r.copies>1 THEN r.anchor END AS copy_group"
	}
	if overlay != "" {
		if weightPrefix != "" {
			overlay += ", " + weightPrefix
		}
		weightPrefix = overlay
	}
	if weightPrefix != "" {
		if prefix != "" {
			weightPrefix += ", " + strings.TrimPrefix(prefix, "WITH ")
		}
		prefix = "WITH " + weightPrefix
	}
	query = prefix + "SELECT row_to_json(t),t.id FROM (SELECT " + projection + from + query + pageAfter + " ORDER BY " + order + " LIMIT " + bind(limit+1) + ") t ORDER BY " + outerOrder
	rows, err := s.db.QueryContext(r.Context(), query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	items := make([]json.RawMessage, 0, limit)
	var previous int64
	var cursor any
	for rows.Next() {
		var raw []byte
		var id int64
		if err = rows.Scan(&raw, &id); err != nil {
			return err
		}
		if len(items) == limit {
			cursor = previous
			break
		}
		items = append(items, json.RawMessage(raw))
		previous = id
	}
	if err = rows.Err(); err != nil {
		return err
	}
	return jsonOut(w, map[string]any{"items": items, "before": cursor})
}

func (s *Server) separate(w http.ResponseWriter, r *http.Request, a actor) error {
	var p struct{ Separate *bool }
	if decode(r, &p) != nil || p.Separate == nil {
		return invalid
	}
	return s.raw(w, r, `UPDATE copy_index SET separate=$3 WHERE owner=$1 AND article=$2 RETURNING json_build_object('ok',true)`, a.ID, resourceID(r), p.Separate)
}
