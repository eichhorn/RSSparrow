package web

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"time"
)

func (s *Server) artwork(w http.ResponseWriter, r *http.Request, a actor) error {
	var data []byte
	if e := s.db.QueryRowContext(r.Context(), "SELECT artwork FROM feeds WHERE owner=$1 AND id=$2 AND artwork IS NOT NULL", a.ID, resourceID(r)).Scan(&data); e != nil {
		return e
	}
	w.Header().Set("Cache-Control", "private, max-age=3600")
	w.Header().Set("Vary", "Cookie")
	w.Header().Set("Content-Type", "image/png")
	_, e := w.Write(data)
	return e
}

// Count publication days in UTC only when subscription management opens.
func (s *Server) activity(w http.ResponseWriter, r *http.Request, a actor) error {
	return s.raw(w, r, `WITH daily AS (
 SELECT feed, floor(published/86400.0)::bigint AS day,count(*) n FROM articles WHERE owner=$1 AND published>=86400*(floor(extract(epoch from now())/86400)-29) AND published<=extract(epoch from now()) GROUP BY 1,2)
 SELECT coalesce(json_object_agg(f.id,json_build_object('last',(SELECT max(published) FROM articles WHERE owner=$1 AND feed=f.id AND published<=extract(epoch from now())), 'days',d.days)), '{}'::json)
 FROM feed_subscriptions f LEFT JOIN (SELECT feed,json_object_agg(day,n) days FROM daily GROUP BY feed) d ON f.id=d.feed WHERE f.owner=$1`, a.ID)
}

type atomLink struct {
	URL string `xml:"href,attr"`
}
type atomEntry struct {
	ID      string    `xml:"id"`
	Title   string    `xml:"title"`
	Updated string    `xml:"updated"`
	Content string    `xml:"content"`
	Link    *atomLink `xml:"link,omitempty"`
}

func (s *Server) starFeed(w http.ResponseWriter, r *http.Request, a actor) error {
	var on bool
	if e := s.db.QueryRowContext(r.Context(), "SELECT coalesce((preferences->>'starFeed')::boolean,false) FROM users WHERE id=$1", a.ID).Scan(&on); e != nil {
		return e
	}
	if !on {
		return problem{404, "disabled"}
	}
	rows, e := s.db.QueryContext(r.Context(), "SELECT id,title,url,published,content FROM visible_articles WHERE owner=$1 AND starred ORDER BY published DESC,id DESC LIMIT 100", a.ID)
	if e != nil {
		return e
	}
	defer rows.Close()
	feed := struct {
		XMLName xml.Name    `xml:"http://www.w3.org/2005/Atom feed"`
		ID      string      `xml:"id"`
		Title   string      `xml:"title"`
		Author  string      `xml:"author>name"`
		Updated string      `xml:"updated"`
		Entries []atomEntry `xml:"entry"`
	}{ID: fmt.Sprintf("urn:rssparrow:stars:%d", a.ID), Title: "RSSparrow · Starred", Author: "RSSparrow", Updated: time.Now().UTC().Format(time.RFC3339)}
	for rows.Next() {
		var v atomEntry
		var id, stamp int64
		var link string
		if e = rows.Scan(&id, &v.Title, &link, &stamp, &v.Content); e != nil {
			return e
		}
		if link != "" {
			v.Link = &atomLink{URL: link}
		}
		v.ID = fmt.Sprintf("urn:rssparrow:article:%d", id)
		v.Updated = time.Unix(stamp, 0).UTC().Format(time.RFC3339)
		feed.Entries = append(feed.Entries, v)
	}
	if e = rows.Err(); e != nil {
		return e
	}
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Type", "application/atom+xml; charset=utf-8")
	return xml.NewEncoder(w).Encode(feed)
}
