package web

import (
	"context"
	"crypto/rand"
	"github.com/eichhorn/rssparrow/internal/feeds"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// Only addresses discovered during authorized extraction can be requested.
// A bounded ring avoids storage of publisher URLs in browser or access logs.
type imageRef struct {
	owner, article int64
	address        string
}
type imageRegistry struct {
	mount string
	mu    sync.Mutex
	refs  map[string]imageRef
	keys  [8192]string
	next  int
	retry map[imageRef]time.Time
}

func (r *imageRegistry) register(owner, id int64) feeds.ImageRoute {
	return func(address string) string {
		token := rand.Text()
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.refs == nil {
			r.refs = make(map[string]imageRef)
		}
		delete(r.refs, r.keys[r.next])
		r.keys[r.next] = token
		r.next = (r.next + 1) % len(r.keys)
		r.refs[token] = imageRef{owner, id, address}
		return r.mount + "/api/v1/articles/" + strconv.FormatInt(id, 10) + "/images/" + token
	}
}
func (r *imageRegistry) lookup(owner, id int64, token string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.refs[token]
	if !ok || v.owner != owner || v.article != id {
		return ""
	}
	return v.address
}

var imageSlots = make(chan struct{}, 6)

func (s *Server) articleImage(w http.ResponseWriter, r *http.Request, a actor) error {
	id := resourceID(r)
	address := s.images.lookup(a.ID, id, r.PathValue("token"))
	if address == "" {
		return problem{404, "image_missing"}
	}
	ctx := r.Context()
	select {
	case imageSlots <- struct{}{}:
		defer func() { <-imageSlots }()
	case <-ctx.Done():
		return ctx.Err()
	}
	var exists int
	if err := s.db.QueryRowContext(ctx, "SELECT 1 FROM articles WHERE owner=$1 AND id=$2", a.ID, id).Scan(&exists); err != nil {
		return err
	}
	return s.images.serveAuthorized(ctx, w, imageRef{a.ID, id, address}, feeds.FetchImage)
}

// Only called after token and database ownership checks. New tokens for
// the same article share a short retry delay, never across users.
func (r *imageRegistry) serveAuthorized(ctx context.Context, w http.ResponseWriter, ref imageRef, fetch func(context.Context, string) ([]byte, string, error)) error {
	r.mu.Lock()
	until := r.retry[ref]
	r.mu.Unlock()
	w.Header().Set("Cache-Control", "private, no-store")
	if time.Now().Before(until) {
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
	data, typ, err := fetch(ctx, ref.address)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		r.mu.Lock()
		if r.retry == nil {
			r.retry = make(map[imageRef]time.Time)
		}
		if len(r.retry) >= 1024 {
			for key := range r.retry {
				delete(r.retry, key)
				break
			}
		}
		r.retry[ref] = time.Now().Add(5 * time.Minute)
		r.mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
	w.Header().Set("Content-Type", typ)
	w.Header().Set("Cache-Control", "private, max-age=900")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
	_, _ = w.Write(data)
	return nil
}
