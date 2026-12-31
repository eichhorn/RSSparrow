package feeds

import (
	"context"
	"errors"
	"strconv"
	"strings"
)

// Extract stores the same allowlisted HTML as a foreground request. Image
// capabilities are issued only at display time and never persisted.
type Extract struct {
	HTML     string
	Images   []string
	Removed  int
	Fallback bool
}

func (x Extract) Render(route ImageRoute) string {
	body := x.HTML
	for i, address := range x.Images {
		marker := ` src="cache-image-` + strconv.Itoa(i) + `"`
		if strings.Contains(body, marker) {
			body = strings.ReplaceAll(body, marker, ` src="`+route(address)+`"`)
		}
	}
	return body
}

func Preload(ctx context.Context, feed, address, mode string) (Extract, string) {
	if !PublisherURL(feed, address) {
		return Extract{}, "origin"
	}
	var x Extract
	cleanup := Cleanup{Mode: mode, publisher: feed}
	body, e := ReadArticle(ctx, address, Consent{}, nil, &cleanup, func(src string) string {
		x.Images = append(x.Images, src)
		return "cache-image-" + strconv.Itoa(len(x.Images)-1)
	})
	switch {
	case errors.Is(e, ErrPaywall):
		return Extract{}, "paywall"
	case errors.Is(e, ErrConsent):
		return Extract{}, "consent"
	case e != nil:
		return Extract{}, "failed"
	}
	x.HTML = body
	x.Removed = cleanup.Removed
	x.Fallback = cleanup.Fallback
	return x, ""
}
