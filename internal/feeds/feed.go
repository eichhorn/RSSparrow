package feeds

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"encoding/xml"
	"errors"
	"html"
	"io"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
)

const Limit = 2_000_000

type Article struct {
	UID                 [32]byte
	Title, URL, Content string
	Published           int64
	Thumbnail, Author   string
	Markup              string `json:"-"`
}

type entryLink struct {
	Type string `xml:"type,attr"`
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
	Text string `xml:",chardata"`
}

type Entry struct {
	Creator string `xml:"creator"`
	Author  struct {
		Name string `xml:"name"`
		Text string `xml:",chardata"`
	} `xml:"author"`
	Title     string      `xml:"title"`
	ID        string      `xml:"id"`
	GUID      string      `xml:"guid"`
	Links     []entryLink `xml:"link"`
	Thumbnail struct {
		URL string `xml:"url,attr"`
	} `xml:"thumbnail"`
	Enclosure struct {
		URL  string `xml:"url,attr"`
		Type string `xml:"type,attr"`
	} `xml:"enclosure"`
	Encoded  string `xml:"encoded"`
	Contents []struct {
		URL    string `xml:"url,attr"`
		Medium string `xml:"medium,attr"`
		Type   string `xml:"type,attr"`
		Text   string `xml:",chardata"`
	} `xml:"content"`
	Description string `xml:"description"`
	Summary     string `xml:"summary"`
	Published   string `xml:"published"`
	PubDate     string `xml:"pubDate"`
	Updated     string `xml:"updated"`
	Date        string `xml:"date"`
}

type channel struct {
	Title string  `xml:"title"`
	Items []Entry `xml:"item"`
}

func first(values ...string) string {
	for _, v := range values {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

var markup = regexp.MustCompile(`<[^>]*>`)
var hidden = regexp.MustCompile(`(?is)<(?:script|style)\b[^>]*>.*?</(?:script|style)\s*>`)

func Plain(s string, limit int) string {
	s = hidden.ReplaceAllString(s, "")
	s = html.UnescapeString(markup.ReplaceAllString(s, " "))
	s = strings.TrimSpace(strings.ReplaceAll(s, "\x00", ""))
	if len(s) > limit {
		for limit > 0 && s[limit]&0xc0 == 0x80 {
			limit--
		}
		s = s[:limit]
	}
	return s
}

func Decode(data []byte, out any) error {
	if len(data) > Limit {
		return errors.New("document too large")
	}
	return decodeXML(data, out, nil)
}

func decodeXML(data []byte, out any, m *Measurement) error {
	dec := xml.NewDecoder(bytes.NewReader(data))
	depth, count, roots := 0, 0, 0
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		switch tok := tok.(type) {
		case xml.Directive:
			return errors.New("directives disabled")
		case xml.StartElement:
			if depth == 0 {
				roots++
				if roots == 1 && m != nil {
					m.Kind = map[string]string{"rss": "RSS", "RDF": "RDF", "feed": "Atom", "urlset": "News sitemap"}[tok.Name.Local]
				}
			}
			depth++
			count++
			if depth > 64 || count > 40000 || roots > 1 {
				return errors.New("document limits")
			}
		case xml.EndElement:
			depth--
		case xml.CharData:
			if depth == 0 && len(bytes.TrimSpace(tok)) > 0 {
				return errors.New("unexpected text")
			}
		}
	}
	return xml.Unmarshal(data, out)
}

func Parse(data []byte, base string) (string, []Article, error) {
	return parseFeed(data, base, "", &Measurement{})
}

func parseFeed(data []byte, base, contentType string, m *Measurement) (string, []Article, error) {
	data, err := feedUTF8(data, contentType, m)
	if err != nil {
		return "", nil, err
	}
	if bytes.HasPrefix(bytes.TrimSpace(data), []byte("{")) {
		m.Kind = "JSON Feed"
		return parseJSON(data, base)
	}
	var doc struct {
		XMLName xml.Name
		URLs    []newsURL `xml:"url"`
		Channel *channel  `xml:"channel"`
		Items   []Entry   `xml:"item"`
		Entries []Entry   `xml:"entry"`
		Title   string    `xml:"title"`
	}
	err = decodeXML(data, &doc, m)
	var syntax *xml.SyntaxError
	if m.Kind != "" && errors.As(err, &syntax) && strings.HasPrefix(syntax.Msg, "illegal character code U+00") {
		// Retry feed CDATA only. The strict pass rejects any remaining
		// invalid text, directives and structural errors before unmarshalling.
		err = decodeXML(cleanFeedCDATA(data), &doc, m)
	}
	if err != nil {
		if m.Kind != "" && errors.As(err, &syntax) && syntax.Msg == "invalid UTF-8" {
			return "", nil, ErrEncoding
		}
		return "", nil, err
	}
	items, title := doc.Entries, doc.Title
	switch doc.XMLName.Local {
	case "rss", "RDF":
		if doc.Channel == nil {
			return "", nil, errors.New("missing channel")
		}
		title, items = doc.Channel.Title, doc.Channel.Items
		if doc.XMLName.Local == "RDF" {
			items = doc.Items
		}
	case "urlset":
		if doc.XMLName.Space != "http://www.sitemaps.org/schemas/sitemap/0.9" {
			return "", nil, errors.New("unsupported sitemap")
		}
		var err error
		title, items, err = newsEntries(doc.URLs)
		if err != nil {
			return "", nil, err
		}
	case "feed":
	default:
		return "", nil, errors.New("unsupported feed")
	}
	root, err := url.Parse(base)
	if err != nil {
		return "", nil, err
	}
	var articles []Article
	now := time.Now().Unix()
	for _, e := range items {
		link := ""
		for _, l := range e.Links {
			if l.Rel != "" && l.Rel != "alternate" {
				continue
			}
			raw := first(l.Href, l.Text)
			if raw == "" {
				continue
			}
			resolved, err := root.Parse(raw)
			if err == nil {
				link, _ = Normalize(resolved.String())
			}
			if link != "" {
				break
			}
		}
		var text string
		for _, c := range e.Contents {
			if c.URL == "" && c.Text != "" {
				text = c.Text
				break
			}
		}
		markup := first(e.Encoded, text, e.Description, e.Summary)
		body := Plain(markup, 64000)
		headline := Plain(first(e.Title, body, link), 500)
		if headline == "" && body == "" && link == "" {
			continue
		}
		stamp := now
		for _, layout := range []string{time.RFC3339, time.RFC1123Z, time.RFC1123, time.RFC822Z, time.RFC822, time.RFC850, time.DateOnly} {
			if d, err := time.Parse(layout, first(e.Published, e.PubDate, e.Date, e.Updated)); err == nil {
				stamp = d.Unix()
				break
			}
		}
		id := sha256.Sum256([]byte(first(e.GUID, e.ID, link, headline+"\n"+body)))
		image := feedPreview(e, root, link, markup)
		articles = append(articles, Article{id, headline, link, body, stamp, image, Plain(first(e.Creator, e.Author.Name, e.Author.Text), 300), feedMarkup(markup)})
		if len(articles) >= 500 {
			break
		}
	}
	for i, j := 0, len(articles)-1; i < j; i, j = i+1, j-1 {
		articles[i], articles[j] = articles[j], articles[i]
	}
	sort.SliceStable(articles, func(i, j int) bool { return articles[i].Published < articles[j].Published })
	return Plain(title, 300), articles, nil
}

func parseJSON(data []byte, base string) (string, []Article, error) {
	var f struct {
		Version, Title string
		Items          []struct {
			ID, Title, URL, Content_Text, Content_HTML, Summary, Date_Published, Image string
			Author                                                                     struct{ Name string }
			Authors                                                                    []struct{ Name string }
		}
	}
	if json.Unmarshal(data, &f) != nil || (f.Version != "https://jsonfeed.org/version/1" && f.Version != "https://jsonfeed.org/version/1.1") {
		return "", nil, ErrNoFeed
	}
	root, e := url.Parse(base)
	if e != nil {
		return "", nil, e
	}
	resolve := func(raw string) string {
		if raw == "" {
			return ""
		}
		u, e := root.Parse(raw)
		if e != nil {
			return ""
		}
		s, _ := Normalize(u.String())
		return s
	}
	var out []Article
	for _, i := range f.Items {
		if i.ID == "" {
			continue
		}
		markup := first(html.EscapeString(i.Content_Text), i.Content_HTML, html.EscapeString(i.Summary))
		body := Plain(markup, 64000)
		title := Plain(first(i.Title, body), 500)
		if title == "" {
			continue
		}
		d, e := time.Parse(time.RFC3339, i.Date_Published)
		if e != nil {
			d = time.Now()
		}
		if len(i.Authors) > 0 {
			i.Author.Name = i.Authors[0].Name
		}
		out = append(out, Article{sha256.Sum256([]byte(i.ID)), title, resolve(i.URL), body, d.Unix(), resolve(i.Image), Plain(i.Author.Name, 300), feedMarkup(markup)})
		if len(out) == 500 {
			break
		}
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return Plain(f.Title, 500), out, nil
}

func feedMarkup(s string) string {
	if !strings.Contains(s, "<") {
		return ""
	}
	if len(s) > 256000 {
		s = s[:256000]
	}
	return strings.ToValidUTF8(strings.ReplaceAll(s, "\x00", ""), "")
}
