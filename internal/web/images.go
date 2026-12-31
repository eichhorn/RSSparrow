package web

import (
	"crypto/rand"
	"github.com/eichhorn/rssparrow/internal/feeds"
	"net/http"
	"strconv"
	"sync"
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
	data, typ, err := feeds.FetchImage(ctx, address)
	if err != nil {
		return problem{404, "image_unavailable"}
	}
	w.Header().Set("Content-Type", typ)
	w.Header().Set("Cache-Control", "private, max-age=900")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
	_, _ = w.Write(data)
	return nil
}
