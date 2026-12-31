package web

import (
	"context"
	"github.com/eichhorn/rssparrow/internal/feeds"
	"net/http"
	"strings"
	"sync"
	"time"
)

type faviconEntry struct {
	data    []byte
	typ     string
	expires time.Time
}
type faviconCache struct {
	sync.Mutex
	items map[int64]faviconEntry
	slots chan struct{}
}

func (s *Server) favicon(w http.ResponseWriter, r *http.Request, a actor) error {
	id := resourceID(r)
	var raw, story string
	if err := s.db.QueryRowContext(r.Context(), `SELECT url,coalesce((SELECT url FROM articles WHERE owner=$1 AND feed=$2 AND url<>'' ORDER BY id DESC LIMIT 1),'') FROM feed_subscriptions WHERE owner=$1 AND id=$2`, a.ID, id).Scan(&raw, &story); err != nil {
		return err
	}
	if strings.HasPrefix(raw, "https://newsletter.invalid/") {
		var sender string
		if err := s.db.QueryRowContext(r.Context(), "SELECT title FROM feed_subscriptions WHERE owner=$1 AND id=$2", a.ID, id).Scan(&sender); err != nil {
			return err
		}
		_, domain, ok := strings.Cut(sender, "@")
		if !ok || !addressOK(sender) || strings.ContainsAny(domain, "/:?#%@[]") {
			w.WriteHeader(204)
			return nil
		}
		raw = "https://" + domain + "/"
		story = ""
	}
	w.Header().Set("Vary", "Cookie")
	w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
	c := &s.favicons
	c.Lock()
	if c.items == nil {
		c.items = make(map[int64]faviconEntry)
		c.slots = make(chan struct{}, 5)
	}
	v := c.items[id]
	c.Unlock()
	if time.Now().After(v.expires) {
		ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
		defer cancel()
		select {
		case c.slots <- struct{}{}:
			defer func() { <-c.slots }()
		case <-ctx.Done():
			w.WriteHeader(204)
			return nil
		}
		v.data, v.typ = feeds.Favicon(ctx, raw, story)
		ttl := 12 * time.Hour
		if v.typ == "" {
			ttl = 15 * time.Minute
		}
		v.expires = time.Now().Add(ttl)
		if r.Context().Err() == nil {
			c.Lock()
			if len(c.items) >= 256 {
				for key := range c.items {
					delete(c.items, key)
					break
				}
			}
			c.items[id] = v
			c.Unlock()
		}
	}
	if v.typ == "" {
		w.Header().Set("Cache-Control", "private, max-age=300")
		w.WriteHeader(204)
		return nil
	}
	w.Header().Set("Cache-Control", "private, max-age=3600")
	w.Header().Set("Content-Type", v.typ)
	_, err := w.Write(v.data)
	return err
}
