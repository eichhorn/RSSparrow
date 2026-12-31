package web

import (
	"context"
	"database/sql"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"github.com/eichhorn/rssparrow/internal/feeds"
	"github.com/lib/pq"
)

type subscription struct {
	URL     string
	Title   *string
	Folders *[]string
	Muted   *bool
}

func labels(values []string) ([]string, error) {
	out := []string{}
	seen := map[string]bool{}
	for _, v := range values {
		name := strings.TrimSpace(v)
		if name == "" || len([]rune(name)) > 200 || strings.ContainsRune(name, 0) {
			return nil, invalid
		}
		if !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	if len(out) > 50 {
		return nil, invalid
	}
	sort.Strings(out)
	return out, nil
}

func subscribe(ctx context.Context, tx *sql.Tx, owner int64, address, title string, groups []string) (int64, error) {
	raw, err := feeds.Normalize(strings.TrimSpace(address))
	if err != nil || len(title) > 1200 || raw == instapaperSourceURL {
		return 0, invalid
	}
	u, err := url.Parse(raw)
	if err != nil {
		return 0, invalid
	}
	names, err := labels(groups)
	if err != nil {
		return 0, err
	}
	var id int64
	err = tx.QueryRowContext(ctx, `INSERT INTO feeds(owner,url,title,alias,folders)
    VALUES($1,$2,$3,$4,$5) ON CONFLICT(owner,url) DO UPDATE SET
    folders=ARRAY(SELECT DISTINCT x FROM unnest(feeds.folders || excluded.folders) AS x ORDER BY x)
    RETURNING id`, owner, raw, u.Hostname(), strings.TrimSpace(title), pq.Array(names)).Scan(&id)
	return id, err
}

func (s *Server) subscriptions(w http.ResponseWriter, r *http.Request, a actor) error {
	ctx := r.Context()
	id := resourceID(r)
	switch r.Pattern {
	case "GET /api/v1/feeds":
		return s.raw(w, r, `SELECT coalesce(json_agg(t),'[]') FROM (
   SELECT f.id,coalesce(nullif(f.alias,''),f.title) AS title,f.url,f.muted,f.folders,
    extract(epoch FROM f.checked)::bigint checked,f.error,extract(epoch FROM f.due)::bigint due,
    extract(epoch FROM f.lease)::bigint lease,
    (SELECT count(*) FROM visible_articles a WHERE a.owner=f.owner AND a.feed=f.id AND NOT a.is_read AND NOT a.archived AND a.wake_at IS NULL) AS unread
    FROM feed_subscriptions f WHERE f.owner=$1 ORDER BY title,f.id)t`, a.ID)
	case "DELETE /api/v1/feeds/{id}":
		return s.raw(w, r, `DELETE FROM feed_subscriptions WHERE owner=$1 AND id=$2 RETURNING json_build_object('ok',true)`, a.ID, id)
	case "POST /api/v1/feeds/{id}/refresh":
		var updated int64
		err := s.db.QueryRowContext(ctx, `UPDATE feed_subscriptions SET due=now() WHERE owner=$1 AND id=$2
   AND NOT paused AND (checked IS NULL OR checked<=now()-interval '30 seconds') RETURNING id`, a.ID, id).Scan(&updated)
		if errors.Is(err, sql.ErrNoRows) {
			if err = s.db.QueryRowContext(ctx, "SELECT id FROM feed_subscriptions WHERE owner=$1 AND id=$2", a.ID, id).Scan(&updated); err != nil {
				return err
			}
			return problem{429, "refresh_cooldown"}
		}
		if err != nil {
			return err
		}
		return jsonOut(w, map[string]bool{"queued": true})
	}
	var data subscription
	if err := decode(r, &data); err != nil {
		return err
	}
	var names []string
	var err error
	if data.Folders != nil {
		names, err = labels(*data.Folders)
		if err != nil {
			return err
		}
	}
	title := ""
	if data.Title != nil {
		title = strings.TrimSpace(*data.Title)
		if len(title) > 1200 {
			return invalid
		}
		data.Title = &title
	}
	if r.Method == "PATCH" {
		return s.raw(w, r, `UPDATE feed_subscriptions SET alias=coalesce($1::text,alias),
     muted=coalesce($2::boolean,muted),folders=coalesce($3::text[],folders)
     WHERE owner=$4 AND id=$5 RETURNING json_build_object('ok',true)`,
			data.Title, data.Muted, pq.Array(names), a.ID, id)
	}
	address, out, err := s.initial(ctx, data.URL)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	id, err = subscribe(ctx, tx, a.ID, address, title, names)
	if err != nil {
		return err
	}
	if err = seed(ctx, tx, a.ID, id, out); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	return jsonOut(w, map[string]int64{"id": id})
}

type outline struct {
	Title    string    `xml:"title,attr,omitempty"`
	Text     string    `xml:"text,attr,omitempty"`
	URL      string    `xml:"xmlUrl,attr,omitempty"`
	Type     string    `xml:"type,attr,omitempty"`
	Children []outline `xml:"outline"`
}
type opmlDocument struct {
	XMLName xml.Name  `xml:"opml"`
	Version string    `xml:"version,attr"`
	Items   []outline `xml:"body>outline"`
}

func (s *Server) opml(w http.ResponseWriter, r *http.Request, a actor) error {
	ctx := r.Context()
	doc := opmlDocument{Version: "2.0"}
	if r.Method == "POST" {
		data, err := io.ReadAll(r.Body)
		if err != nil || feeds.Decode(data, &doc) != nil {
			return invalid
		}
		type record struct {
			title  string
			groups []string
		}
		entries := map[string]*record{}
		var visit func([]outline, string) error
		visit = func(items []outline, path string) error {
			for _, o := range items {
				name := strings.TrimSpace(o.Title)
				if name == "" {
					name = strings.TrimSpace(o.Text)
				}
				if o.URL != "" {
					address, err := feeds.Normalize(strings.TrimSpace(o.URL))
					if err != nil {
						return invalid
					}
					if entries[address] == nil {
						entries[address] = &record{title: name}
					}
					if path != "" {
						entries[address].groups = append(entries[address].groups, path)
					}
				} else {
					next := path
					if name != "" {
						if next != "" {
							next += " / "
						}
						next += name
					}
					if len(next) > 800 {
						return invalid
					}
					if err := visit(o.Children, next); err != nil {
						return err
					}
				}
			}
			return nil
		}
		if visit(doc.Items, "") != nil || len(entries) < 1 || len(entries) > 1000 {
			return invalid
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		keys := make([]string, 0, len(entries))
		for k := range entries {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			item := entries[k]
			if _, err = subscribe(ctx, tx, a.ID, k, item.title, item.groups); err != nil {
				return err
			}
		}
		if err = tx.Commit(); err != nil {
			return err
		}
		return jsonOut(w, map[string]int{"processed": len(entries)})
	}
	rows, err := s.db.QueryContext(ctx, "SELECT url,coalesce(nullif(alias,''),title),folders FROM feed_subscriptions WHERE owner=$1 AND url NOT LIKE 'https://newsletter.invalid/%' ORDER BY url", a.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	groups := map[string][]outline{}
	for rows.Next() {
		var o outline
		var names []string
		if err = rows.Scan(&o.URL, &o.Title, pq.Array(&names)); err != nil {
			return err
		}
		o.Text, o.Type = o.Title, "rss"
		if len(names) == 0 {
			doc.Items = append(doc.Items, o)
		}
		for _, name := range names {
			groups[name] = append(groups[name], o)
		}
	}
	if err = rows.Err(); err != nil {
		return err
	}
	names := make([]string, 0, len(groups))
	for name := range groups {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		doc.Items = append(doc.Items, outline{Title: name, Text: name, Children: groups[name]})
	}
	w.Header().Set("Content-Type", "application/xml")
	w.Header().Set("Content-Disposition", `attachment; filename="RSSparrow.opml"`)
	return xml.NewEncoder(w).Encode(doc)
}
