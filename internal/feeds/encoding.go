package feeds

import (
	"bytes"
	"errors"
	"io"
	"mime"
	"regexp"
	"strings"

	"golang.org/x/text/encoding/ianaindex"
)

var (
	ErrEncoding     = errors.New("unsupported feed encoding")
	ErrFeedTooLarge = errors.New("feed exceeds size limit")
	encodingDecl    = regexp.MustCompile(`(?i)^\s*<\?xml\s+(?:[^?>]*?\s+)?encoding\s*=\s*["']([a-z0-9._-]{1,32})["']`)
)

// feedUTF8 normalizes a feed once so validation and unmarshalling see identical
// bytes. Preserve the source encoding for diagnostics, never the raw header.
func feedUTF8(data []byte, contentType string, m *Measurement) ([]byte, error) {
	if len(data) > Limit {
		return nil, ErrFeedTooLarge
	}
	m.Kind, m.Encoding = "", "UTF-8"
	body := bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})
	if !bytes.HasPrefix(bytes.TrimSpace(body), []byte("<")) {
		return body, nil
	}

	// The BOM and XML declaration take precedence over a server's default charset.
	decl := encodingDecl.FindSubmatchIndex(body[:min(len(body), 512)])
	label := ""
	if len(data) == len(body) {
		if decl != nil {
			label = string(body[decl[2]:decl[3]])
		} else if contentType != "" {
			_, params, _ := mime.ParseMediaType(contentType)
			label = params["charset"]
		}
	}
	if strings.EqualFold(label, "UTF-8") || label == "" && decl == nil {
		return body, nil
	}

	var reader io.Reader = bytes.NewReader(body)
	if decl != nil {
		// Only replace the charset name. Keep the XML version and all other
		// markup intact for the strict decoder. Discovery still owns the input.
		reader = io.MultiReader(bytes.NewReader(body[:decl[2]]), strings.NewReader("UTF-8"), bytes.NewReader(body[decl[3]:]))
	}
	if label != "" && !strings.EqualFold(label, "UTF8") {
		// IANA distinguishes ISO-8859-1 from the HTML Windows-1252 alias.
		switch strings.ToUpper(label) {
		case "CP1252":
			label = "windows-1252"
		case "ISO8859-1":
			label = "ISO-8859-1"
		}
		m.Encoding = ""
		enc, err := ianaindex.MIME.Encoding(label)
		if err != nil || enc == nil {
			return nil, ErrEncoding
		}
		name, err := ianaindex.MIME.Name(enc)
		if err != nil {
			return nil, ErrEncoding
		}
		m.Encoding = strings.ToUpper(name)
		reader = enc.NewDecoder().Reader(reader)
	}
	decoded, err := io.ReadAll(io.LimitReader(reader, Limit+1))
	if err != nil {
		return nil, ErrEncoding
	}
	if len(decoded) > Limit {
		return nil, ErrFeedTooLarge
	}
	return decoded, nil
}
