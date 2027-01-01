package feeds

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"
)

// Measurement contains no response bodies, redirect paths, headers or query strings.
type Measurement struct {
	Status   int    `json:"status"`
	Millis   int64  `json:"ms"`
	Kind     string `json:"kind"`
	Encoding string `json:"encoding"`
	Redirect string `json:"redirect"`
	Issue    string `json:"issue"`
}

func Fetch(ctx context.Context, raw, etag, modified string) (Result, error) {
	start := time.Now()
	out, err := fetchMeasured(ctx, raw, etag, modified)
	out.Measure.Millis = max(1, time.Since(start).Milliseconds())
	if err != nil {
		var dns *net.DNSError
		var netErr net.Error
		var doc *documentError
		switch {
		case errors.Is(err, denied):
			out.Measure.Issue = "blocked"
		case errors.As(err, &netErr) && netErr.Timeout():
			out.Measure.Issue = "timeout"
		case errors.As(err, &dns):
			out.Measure.Issue = "dns"
		case errors.Is(err, ErrFeedTooLarge) || errors.As(err, &doc) && len(doc.data) > Limit:
			out.Measure.Issue = "size"
		case errors.Is(err, ErrEncoding) || errors.Is(err, ErrInvalidFeed) || errors.As(err, &doc):
			out.Measure.Issue = "parse"
		case out.Measure.Status != 0 && out.Measure.Status != http.StatusOK:
			out.Measure.Issue = "http"
		default:
			out.Measure.Issue = "network"
		}
	}
	return out, err
}
