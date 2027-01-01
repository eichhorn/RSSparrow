package web

import (
	"context"
	"errors"
	"testing"

	"github.com/eichhorn/rssparrow/internal/feeds"
)

func TestSubscriptionErrors(t *testing.T) {
	for _, tt := range []struct {
		cause error
		code  string
	}{
		{feeds.ErrEncoding, "feed_encoding"},
		{feeds.ErrFeedTooLarge, "feed_too_large"},
		{feeds.ErrInvalidFeed, "invalid_feed"},
		{feeds.ErrNoFeed, "no_feed"},
		{feeds.ErrEmpty, "empty_feed"},
		{context.DeadlineExceeded, "unreachable_feed"},
	} {
		s := &Server{discover: func(context.Context, string) (string, feeds.Result, error) {
			return "", feeds.Result{}, tt.cause
		}}
		_, _, err := s.initial(context.Background(), "https://example.org/feed")
		if !errors.Is(err, problem{422, tt.code}) {
			t.Errorf("%v mapped to %v, want %s", tt.cause, err, tt.code)
		}
	}
}
