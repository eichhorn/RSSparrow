package web

import (
	"context"
	"github.com/eichhorn/rssparrow/internal/feeds"
	"github.com/eichhorn/rssparrow/internal/store"
	"net/http"
	"sync"
	"time"
)

type previewKey struct {
	owner, id              int64
	raw, candidate, policy string
	version                int64
}
type previewItem struct {
	data  []byte
	until time.Time
}

var previews = struct {
	sync.Mutex
	items map[previewKey]previewItem
	slots chan struct{}
}{items: make(map[previewKey]previewItem), slots: make(chan struct{}, 3)}

func (s *Server) preview(w http.ResponseWriter, r *http.Request, a actor) error {
	k := previewKey{owner: a.ID, id: resourceID(r)}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	if err := s.db.QueryRowContext(ctx, "SELECT a.url,a.thumbnail,f.ad_policy,a.sync_version FROM articles a JOIN feeds f ON f.id=a.feed WHERE a.owner=$1 AND a.id=$2", k.owner, k.id).Scan(&k.raw, &k.candidate, &k.policy, &k.version); err != nil {
		return err
	}
	previews.Lock()
	item := previews.items[k]
	previews.Unlock()
	if time.Now().After(item.until) {
		select {
		case previews.slots <- struct{}{}:
			defer func() { <-previews.slots }()
		case <-ctx.Done():
			w.WriteHeader(http.StatusNoContent)
			return nil
		}
		if k.policy != "off" {
			if err := store.LoadFilters(ctx, s.db); err != nil {
				return err
			}
		}
		item.data = feeds.Thumbnail(ctx, k.raw, k.candidate, k.policy)
		if ctx.Err() == nil {
			ttl := 6 * time.Hour
			if len(item.data) == 0 {
				ttl = 15 * time.Minute
			}
			item.until = time.Now().Add(ttl)
			previews.Lock()
			if len(previews.items) >= 512 {
				for key := range previews.items {
					delete(previews.items, key)
					break
				}
			}
			previews.items[k] = item
			previews.Unlock()
		}
	}
	w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
	w.Header().Set("Vary", "Cookie")
	if len(item.data) == 0 {
		w.Header().Set("Cache-Control", "private, max-age=300")
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
	w.Header().Set("Cache-Control", "private, max-age=3600")
	w.Header().Set("Content-Type", "image/jpeg")
	_, err := w.Write(item.data)
	return err
}
