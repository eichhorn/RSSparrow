package web

import (
	"context"
	"database/sql"
	"errors"
	"github.com/eichhorn/rssparrow/internal/feeds"
	"github.com/eichhorn/rssparrow/internal/store"
)

var slots = make(chan struct{}, 6)

func (s *Server) initial(ctx context.Context, raw string) (string, feeds.Result, error) {
	select {
	case slots <- struct{}{}:
		defer func() { <-slots }()
	default:
		return "", feeds.Result{}, problem{429, "feed_busy"}
	}
	address, out, err := s.discover(ctx, raw)
	var choices *feeds.Choices
	switch {
	case errors.As(err, &choices):
		return "", feeds.Result{}, choices
	case errors.Is(err, feeds.ErrNoFeed):
		err = problem{422, "no_feed"}
	case errors.Is(err, feeds.ErrEmpty):
		err = problem{422, "empty_feed"}
	case errors.Is(err, feeds.ErrEncoding):
		err = problem{422, "feed_encoding"}
	case errors.Is(err, feeds.ErrFeedTooLarge):
		err = problem{422, "feed_too_large"}
	case errors.Is(err, feeds.ErrInvalidFeed):
		err = problem{422, "invalid_feed"}
	case err != nil:
		err = problem{422, "unreachable_feed"}
	}
	return address, out, err
}
func seed(ctx context.Context, tx *sql.Tx, owner, id int64, out feeds.Result) error {
	j := store.Job{ID: id, Owner: owner}
	if err := tx.QueryRowContext(ctx, "UPDATE feeds SET generation=generation+1 WHERE owner=$1 AND id=$2 RETURNING generation", owner, id).Scan(&j.Generation); err != nil {
		return err
	}
	return store.SaveResult(ctx, tx, j, out)
}
