package feeds

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type statusTransport int

func (code statusTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{Request: req, StatusCode: int(code), Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`<?xml version="1.0" encoding="UTF-8"?><rss><channel><title>Sample</title></channel></rss>`))}, nil
}
func TestHealthMeasurement(t *testing.T) {
	old := client
	defer func() { client = old }()
	for _, status := range []int{200, 304, 401, 410, 503} {
		client = &http.Client{Transport: statusTransport(status)}
		result, e := Fetch(context.Background(), "https://example.org/rss", "etag", "")
		m := result.Measure
		if m.Status != status || m.Millis < 1 || (e != nil) != (status >= 400) || status == 200 && (m.Kind != "RSS" || m.Encoding != "UTF-8") || status >= 400 && m.Issue != "http" {
			t.Errorf("%d: %+v %v", status, m, e)
		}
	}
}
