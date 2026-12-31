package feeds

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"net"
	"net/http"
	"regexp"
	"strings"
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

var encodingDecl = regexp.MustCompile(`(?i)^\s*<\?xml[^?]*encoding\s*=\s*["']([a-z0-9._-]{1,32})["']`)

func (m *Measurement) describe(data []byte) {
	m.Encoding = "UTF-8"
	if bytes.HasPrefix(bytes.TrimSpace(data), []byte("{")) {
		m.Kind = "JSON Feed"
		return
	}
	if match := encodingDecl.FindSubmatch(bytes.TrimPrefix(data[:min(len(data), 512)], []byte{0xef, 0xbb, 0xbf})); match != nil {
		m.Encoding = strings.ToUpper(string(match[1]))
	}
	d := xml.NewDecoder(bytes.NewReader(data))
	for {
		token, e := d.Token()
		if e != nil {
			return
		}
		if start, ok := token.(xml.StartElement); ok {
			m.Kind = map[string]string{"rss": "RSS", "RDF": "RDF", "feed": "Atom", "urlset": "News sitemap"}[start.Name.Local]
			return
		}
	}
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
		case errors.As(err, &doc) && len(doc.data) > Limit:
			out.Measure.Issue = "size"
		case errors.As(err, &doc):
			out.Measure.Issue = "parse"
		case out.Measure.Status != 0 && out.Measure.Status != http.StatusOK:
			out.Measure.Issue = "http"
		default:
			out.Measure.Issue = "network"
		}
	}
	return out, err
}
