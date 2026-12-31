package web

import (
	"encoding/json"
	"github.com/eichhorn/rssparrow/internal/feeds"
	"net/http"
	"strconv"
	"strings"
)

// Return metadata first. Only new editions and refreshed extracts need bodies.
func (s *Server) offlineLibrary(w http.ResponseWriter, r *http.Request, a actor) error {
	q := r.URL.Query()
	if q.Get("owner") != strconv.FormatInt(a.ID, 10) {
		return invalid
	}
	const source = ` FROM visible_articles a JOIN articles picks ON picks.id=a.id JOIN feeds f ON f.id=a.feed AND f.owner=a.owner
 LEFT JOIN article_extracts x ON $2 AND x.article=a.id AND f.precache AND x.saved>now()-interval '24 hours'
 AND x.payload IS NOT NULL
 WHERE a.owner=$1 AND NOT f.muted AND f.access_mode<>'subscriber'
 AND a.access_state NOT IN ('premium','registration','consent')
 AND NOT a.archived AND a.wake_at IS NULL `
	full := q.Get("full") == "1"
	if q.Has("ids") {
		ids := strings.Split(q.Get("ids"), ",")
		if len(ids) > 12 {
			return invalid
		}
		args := []any{a.ID, full}
		var refs []string
		for _, v := range ids {
			id, e := strconv.ParseInt(v, 10, 64)
			if e != nil || id < 1 {
				return invalid
			}
			args = append(args, id)
			refs = append(refs, "$"+strconv.Itoa(len(args)))
		}
		rows, e := s.db.QueryContext(r.Context(), `SELECT a.id,left(a.content,150000),x.payload`+source+" AND a.id IN ("+strings.Join(refs, ",")+")", args...)
		if e != nil {
			return e
		}
		defer rows.Close()
		bodies := map[int64]any{}
		for rows.Next() {
			var id int64
			var text string
			var payload []byte
			if e = rows.Scan(&id, &text, &payload); e != nil {
				return e
			}
			text = extractText(payload, text, 600000)
			bodies[id] = text
			if q.Get("gallery") == "1" && full {
				var x feeds.Extract
				if json.Unmarshal(payload, &x) == nil && len(x.Images) > 0 {
					routes := []string{}
					for i, address := range x.Images {
						if len(routes) == 3 {
							break
						}
						if strings.Contains(x.HTML, `src="cache-image-`+strconv.Itoa(i)+`"`) {
							routes = append(routes, s.images.register(a.ID, id)(address))
						}
					}
					bodies[id] = map[string]any{"text": text, "media": routes}
				}
			}
		}
		if e = rows.Err(); e != nil {
			return e
		}
		return jsonOut(w, bodies)
	}
	days, e := strconv.Atoi(q.Get("days"))
	limit, err := strconv.Atoi(q.Get("limit"))
	if e != nil || err != nil || days < 1 || days > 90 || limit < 1 || limit > 1000 {
		return invalid
	}
	return s.raw(w, r, `SELECT coalesce(json_agg(t),'[]'::json) FROM (
 SELECT a.id,f.folders,left(a.title,400) title,a.published,a.feed,left(coalesce(nullif(f.alias,''),f.title),160) AS source,
 json_build_array(a.is_read,a.starred) AS "before",a.edition,picks.filter_version,x.saved,(a.thumbnail<>'') AS image`+source+`
 AND (picks.offline_pick OR ($3 AND a.starred) OR (a.published>=extract(epoch from now())::bigint-$4::int*86400 AND (NOT $5 OR NOT a.is_read)))
 ORDER BY picks.offline_pick DESC,($3 AND a.starred) DESC,a.published DESC,a.id DESC LIMIT $6)t`, a.ID, full, q.Get("stars") == "1", days, q.Get("unread") == "1", limit)
}
