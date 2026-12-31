package feeds

import (
	"errors"
	"strings"
	"time"
)

// News sitemaps carry publication metadata but no article body.
type newsURL struct {
	Loc  string `xml:"loc"`
	News struct {
		Name  string `xml:"publication>name"`
		Title string `xml:"title"`
		Date  string `xml:"publication_date"`
	} `xml:"http://www.google.com/schemas/sitemap-news/0.9 news"`
}

func newsEntries(rows []newsURL) (string, []Entry, error) {
	var title string
	var items []Entry
	seen := map[string]bool{}
	for _, row := range rows {
		link, err := Normalize(strings.TrimSpace(row.Loc))
		n := row.News
		date := strings.TrimSpace(n.Date)
		if err != nil || seen[link] || Plain(n.Title, 500) == "" {
			continue
		}
		if _, err = time.Parse(time.RFC3339, date); err != nil {
			if _, err = time.Parse(time.DateOnly, date); err != nil {
				continue
			}
		}
		seen[link] = true
		title = first(title, n.Name)
		items = append(items, Entry{GUID: link, Title: n.Title, Published: date, Links: []entryLink{{Href: link}}})
	}
	if len(items) == 0 {
		return "", nil, errors.New("missing news entries")
	}
	return first(title, "News"), items, nil
}
