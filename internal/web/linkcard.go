package web

import (
	"github.com/eichhorn/rssparrow/internal/feeds"
	"net/http"
	"strconv"
)

var linkSlots = make(chan struct{}, 6)

func (s *Server) linkCard(w http.ResponseWriter, r *http.Request, a actor) error {
	var in struct{ URL string }
	if decode(r, &in) != nil || len(in.URL) > 2000 {
		return invalid
	}
	if !s.limit43(r.Context(), "linkcard:"+strconv.FormatInt(a.ID, 10), 30) {
		return problem{429, "preview_limit"}
	}
	select {
	case linkSlots <- struct{}{}:
		defer func() { <-linkSlots }()
	default:
		return problem{429, "preview_busy"}
	}
	card, err := feeds.InspectLink(r.Context(), in.URL)
	if err != nil {
		return problem{422, "preview_unavailable"}
	}
	w.Header().Set("Cache-Control", "private, no-store")
	return jsonOut(w, card)
}
