package web

import (
	"encoding/json"
	"fmt"
	"github.com/eichhorn/rssparrow/internal/feeds"
	"html"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/lib/pq"
)

func (s *Server) readerPage(w http.ResponseWriter, r *http.Request, owner int64, action string, rich bool) error {
	p := r.Form
	if len(p["xt"])+len(p["it"]) > 32 || len(p["s"]) > 1 {
		return invalid
	}
	refs := action == "stream/items/ids"
	byID := action == "stream/items/contents"
	limit := 20
	if refs {
		limit = 10000
	}
	if v := p.Get("n"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return invalid
		}
		limit = min(n, 10000)
	}
	if !refs {
		limit = min(limit, 250)
	}
	args := []any{owner}
	where := "a.owner=$1 AND f.owner=a.owner AND f.id=a.feed"
	from := " visible_articles a JOIN feed_subscriptions f ON f.id=a.feed JOIN articles version ON version.id=a.id "
	if v := p.Get("changes_since"); v != "" {
		ts, e := strconv.ParseInt(v, 10, 64)
		if e != nil || ts < 0 || ts > 253402300799999999 || byID {
			return invalid
		}
		args = append(args, time.UnixMicro(ts))
		where += " AND greatest(version.sync_changed,a.crawled,version.extract_changed)>=$2"
	}
	stream := p.Get("s")
	if v, ok := strings.CutPrefix(action, "stream/contents/"); ok {
		stream = v
	}
	if stream == "" {
		stream = readingList
	}
	if byID {
		ids, err := readerIDs(p["i"])
		if err != nil || len(ids) > 1000 {
			return invalid
		}
		args = append(args, pq.Array(ids))
		where += " AND a.id=ANY($2::bigint[])"
		limit = len(ids)
	} else {
		scope, err := readerFilter(stream, &args)
		if err != nil {
			return err
		}
		where += " AND NOT a.archived AND a.wake_at IS NULL AND (" + scope + ")"
		for _, key := range []string{"it", "xt"} {
			for _, v := range p[key] {
				if v == "" {
					continue
				}
				cond, err := readerFilter(v, &args)
				if err != nil {
					return err
				}
				if key == "xt" {
					cond = "NOT (" + cond + ")"
				}
				where += " AND (" + cond + ")"
			}
		}
		for _, key := range []string{"ot", "nt"} {
			if v := p.Get(key); v != "" && v != "0" {
				ts, err := strconv.ParseInt(v, 10, 64)
				if err != nil || ts < 0 || ts > 253402300799 {
					return invalid
				}
				args = append(args, time.Unix(ts, 0))
				op := ">="
				if key == "nt" {
					op = "<"
				}
				where += fmt.Sprintf(" AND a.crawled %s $%d", op, len(args))
			}
		}
	}
	order, op := "DESC", "<"
	if p.Get("r") == "o" {
		order, op = "ASC", ">"
	}
	if v := p.Get("c"); v != "" && v != "0" {
		cursor, err := strconv.ParseInt(v, 10, 64)
		if err != nil || cursor <= 0 {
			return invalid
		}
		args = append(args, cursor)
		where += fmt.Sprintf(" AND a.id %s $%d", op, len(args))
	}
	fields := "a.id,version.sync_version,greatest(version.sync_changed,a.crawled,version.extract_changed),a.feed"
	if !refs {
		fields += ",a.title,a.url,a.content,a.published,a.crawled,a.is_read,a.starred,coalesce(nullif(f.alias,''),f.title),f.folders,f.url"
		if rich {
			from += ` LEFT JOIN article_extracts x ON x.article=a.id AND x.saved>now()-interval '24 hours' AND f.precache `
			fields += `,CASE WHEN f.access_mode<>'subscriber' AND a.access_state NOT IN ('premium','registration','consent','uncertain') THEN x.payload END,
   CASE WHEN f.access_mode<>'subscriber' AND a.access_state NOT IN ('premium','registration','consent','uncertain') THEN a.thumbnail ELSE '' END`
		} else {
			fields += ",NULL::bytea,''::text"
		}
	}
	rows, err := s.db.QueryContext(r.Context(), "SELECT "+fields+" FROM "+from+" WHERE "+where+" ORDER BY a.id "+order+" LIMIT "+strconv.Itoa(limit+1), args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	result := readerObject{}
	items := []readerObject{}
	var last, revision, feed int64
	var changed time.Time
	remaining := 8 << 20
	for rows.Next() {
		if len(items) == limit {
			result["continuation"] = fmt.Sprint(last)
			break
		}
		if refs {
			if err := rows.Scan(&last, &revision, &changed, &feed); err != nil {
				return err
			}
			items = append(items, readerObject{"id": fmt.Sprint(last), "revision": revision, "timestampUsec": fmt.Sprint(changed.UnixMicro()), "directStreamIds": []string{fmt.Sprintf("feed/%d", feed)}})
			continue
		}
		var published int64
		var payload []byte
		var feedURL, thumbnail string
		var title, link, body, source string
		var crawled time.Time
		var read, star bool
		var folders pq.StringArray
		if err := rows.Scan(&last, &revision, &changed, &feed, &title, &link, &body, &published, &crawled, &read, &star, &source, &folders, &feedURL, &payload, &thumbnail); err != nil {
			return err
		}
		content := strings.ReplaceAll(html.EscapeString(body), "\n", "<br>")
		if rich && remaining > 0 {
			if enriched := readerHTML72(feedURL, thumbnail, payload, content); len(enriched) <= remaining {
				remaining -= len(enriched)
				content = enriched
			}
		}
		categories := []string{readingList}
		if read {
			categories = append(categories, readTag)
		}
		if star {
			categories = append(categories, starTag)
		}
		for _, g := range folders {
			categories = append(categories, folderTag+g)
		}
		links := []readerObject{{"href": link, "type": "text/html"}}
		items = append(items, readerObject{
			"id": fmt.Sprintf("%s%016x", itemPrefix, last), "title": title, "published": published, "updated": max(published, changed.Unix()), "revision": revision,
			"crawlTimeMsec": fmt.Sprint(crawled.UnixMilli()), "timestampUsec": fmt.Sprint(crawled.UnixMicro()),
			"categories": categories, "alternate": links, "canonical": links,
			"summary": readerObject{"content": content, "direction": "ltr"},
			"origin":  readerObject{"streamId": fmt.Sprintf("feed/%d", feed), "title": source, "htmlUrl": link},
		})
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if refs {
		result["itemRefs"] = items
	} else {
		result["items"] = items
		result["id"] = stream
		result["title"] = "RSSparrow"
		result["updated"] = time.Now().Unix()
		result["direction"] = "ltr"
	}
	return jsonOut(w, result)
}

// Only opt-in clients receive HTTPS images on the publisher domain. Never
// generate browser-session image capabilities for a third-party reader.
func readerHTML72(feed, thumb string, payload []byte, fallback string) string {
	route := func(raw string) string {
		if !feeds.PublisherURL(feed, raw) {
			return "data:,"
		}
		return html.EscapeString(raw)
	}
	var x feeds.Extract
	if len(payload) > 0 && json.Unmarshal(payload, &x) == nil && x.HTML != "" {
		return x.Render(route)
	}
	if feeds.PublisherURL(feed, thumb) {
		return `<img referrerpolicy="no-referrer" alt="" src="` + route(thumb) + `">` + fallback
	}
	return fallback
}
