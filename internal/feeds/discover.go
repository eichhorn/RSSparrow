package feeds

import (
	"bytes"
	"context"
	"errors"
	"net/url"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/html"
)

type documentError struct {
	base *url.URL
	data []byte
}

func (*documentError) Error() string { return "unsupported feed document" }

var ErrNoFeed = errors.New("no readable feed")
var ErrEmpty = errors.New("feed contains no articles")

// PHP endpoints and WordPress sites may select a feed format by query.
func feedFormat(u *url.URL) bool {
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil || len(query["feed"]) != 1 {
		return false
	}
	switch strings.ToLower(query.Get("feed")) {
	case "rss", "rss1", "rss1.0", "rss2", "rss2.0", "atom", "atom1", "atom1.0":
		return true
	}
	return false
}

const maxCandidates = 8

func feedMIME(mime string) bool {
	switch mime {
	case "application/feed+json", "application/rss+xml", "application/atom+xml", "application/rdf+xml":
		return true
	}
	return false
}

func feedAnchor(base, u *url.URL) bool {
	name := strings.ToLower(path.Base(u.Path))
	switch name {
	case "rss", "rss2", "feed", "feeds", "atom", "feed.json", "index.xml",
		"rss-feeds", "rss-feeds.html", "rss.html", "feeds.html":
		return true
	case "rss.php", "atom.php", "feed.php":
		return feedFormat(u)
	}
	if (u.Path == "" || u.Path == "/") && !strings.EqualFold(base.Hostname(), u.Hostname()) {
		prefix, _, _ := strings.Cut(strings.ToLower(u.Hostname()), ".")
		return prefix == "rss" || prefix == "feed" || prefix == "feeds" || prefix == "atom"
	}
	if strings.HasSuffix(name, ".rss") || strings.HasSuffix(name, ".atom") {
		return true
	}
	// Within an RSS directory the final segment may just name a topic.
	// Dedicated feed hosts also publish extensionless /<channel>/index links.
	parent := strings.ToLower(path.Base(path.Dir(strings.TrimSuffix(u.Path, "/"))))
	if (parent == "rss" || parent == "feeds") && (path.Ext(name) == "" || path.Ext(name) == ".xml") {
		return true
	}
	if name == "index" && strings.HasPrefix(strings.ToLower(u.Hostname()), "feeds.") {
		return true
	}
	if strings.HasSuffix(name, ".xml") && (strings.Contains(name, "rss") || strings.Contains(name, "atom") || strings.Contains(name, "feed") || strings.Contains(name, "news") && strings.Contains(name, "sitemap")) {
		return true
	}
	// WordPress sites without pretty permalinks often advertise /?feed=rss2.
	return (u.Path == "/" || u.Path == "") && feedFormat(u)
}

func candidates(base *url.URL, data []byte) []string {
	var advertised, anchors []string
	self := canonicalFeedURL(base.String())
	seen := map[string]bool{self: true}
	resolve := base
	z := html.NewTokenizer(bytes.NewReader(data))
	for len(advertised) < maxCandidates {
		kind := z.Next()
		if kind == html.ErrorToken {
			break
		}
		if kind != html.StartTagToken && kind != html.SelfClosingTagToken {
			continue
		}
		tag := z.Token()
		if tag.Data != "a" && tag.Data != "link" && tag.Data != "base" {
			continue
		}
		if tag.Data == "a" && len(anchors) == maxCandidates {
			continue
		}
		var rel, mime, href string
		for _, a := range tag.Attr {
			switch a.Key {
			case "rel":
				rel = strings.ToLower(a.Val)
			case "type":
				mime = strings.ToLower(strings.TrimSpace(strings.SplitN(a.Val, ";", 2)[0]))
			case "href":
				href = strings.TrimSpace(a.Val)
			}
		}
		if href == "" || strings.HasPrefix(href, "#") {
			continue
		}
		u, err := resolve.Parse(href)
		if err != nil || base.Scheme == "https" && u.Scheme != "https" {
			continue
		}
		if tag.Data == "base" {
			if _, err := Normalize(u.String()); err == nil && resolve == base && strings.EqualFold(u.Host, base.Host) {
				resolve = u
			}
			continue
		}
		if tag.Data == "link" {
			if !feedMIME(mime) || !slices.Contains(strings.Fields(rel), "alternate") {
				continue
			}
		} else if !discoveryHost(base, u) || !(feedMIME(mime) || feedAnchor(base, u)) {
			continue
		}
		raw, err := Normalize(u.String())
		if err != nil {
			continue
		}
		raw = canonicalFeedURL(raw)
		if tag.Data == "link" {
			if raw != self && !slices.Contains(advertised, raw) {
				advertised = append(advertised, raw)
			}
		} else if !seen[raw] {
			anchors = append(anchors, raw)
			seen[raw] = true
		}
	}
	// Prefer explicit feed declarations, even after a long navigation menu.
	for _, raw := range anchors {
		if len(advertised) == maxCandidates {
			break
		}
		if !slices.Contains(advertised, raw) {
			advertised = append(advertised, raw)
		}
	}
	return advertised
}

type Choice struct {
	URL   string `json:"url"`
	Title string `json:"title"`
	Count int    `json:"count"`
}
type Choices struct{ Items []Choice }

func (*Choices) Error() string { return "choose a feed" }

func Discover(ctx context.Context, raw string) (string, Result, error) {
	return discoverWith(ctx, raw, Fetch)
}

type feedFetch func(context.Context, string, string, string) (Result, error)

type discovery struct {
	fetch     feedFetch
	seen      map[string]bool
	resolved  map[string]bool
	remaining int
	choices   Choices
	first     Result
}

// Check at most eight unique candidates per pass and sixteen overall. The
// order of completed requests must not affect the order of the chooser.
func (s *discovery) check(ctx context.Context, base *url.URL, links []string, directories bool) []string {
	var batch []string
	for _, link := range links {
		if s.remaining == 0 || len(batch) == maxCandidates || ctx.Err() != nil {
			break
		}
		link = canonicalFeedURL(link)
		if !s.seen[link] {
			batch = append(batch, link)
			s.remaining--
			s.seen[link] = true
		}
	}
	results := make([]Result, len(batch))
	next := make([][]string, len(batch))
	var wg sync.WaitGroup
	for worker := 0; worker < min(3, len(batch)); worker++ {
		wg.Add(1)
		go func(start int) {
			defer wg.Done()
			for i := start; i < len(batch) && ctx.Err() == nil; i += 3 {
				child, stop := context.WithTimeout(ctx, 5*time.Second)
				result, err := s.fetch(child, batch[i], "", "")
				stop()
				var page *documentError
				if err == nil {
					results[i] = result
				} else if directories && errors.As(err, &page) && len(page.data) <= Limit && discoveryHost(base, page.base) {
					next[i] = candidates(page.base, page.data)
				}
			}
		}(worker)
	}
	wg.Wait()
	var more []string
	for i, r := range results {
		more = append(more, next[i]...)
		// Different website links often redirect to a single feed. Keep
		// the first published URL and never expose the redirect target.
		target := r.resolved
		if target == "" {
			target = batch[i]
		}
		if len(r.Articles) == 0 || s.resolved[target] {
			continue
		}
		s.resolved[target] = true
		s.seen[target] = true
		if len(s.choices.Items) == 0 {
			s.first = r
		}
		s.choices.Items = append(s.choices.Items, Choice{batch[i], r.Title, len(r.Articles)})
	}
	return more
}

func (s *discovery) page(ctx context.Context, base *url.URL, links []string) {
	more := s.check(ctx, base, links, true)
	if len(more) > 0 {
		s.check(ctx, base, more, false)
	}
}

func discoverWith(ctx context.Context, raw string, fetch feedFetch) (string, Result, error) {
	ctx, cancel := context.WithTimeout(ctx, 22*time.Second)
	defer cancel()
	address, err := discoveryURL(raw)
	if err != nil {
		return "", Result{}, ErrNoFeed
	}
	address = canonicalFeedURL(address)
	// Repository homepages can advertise unrelated activity feeds. Validate
	// the release feed directly and never fall back to the hosting site's root.
	if releases := releaseFeed(address); releases != "" {
		address = releases
		result, err := fetch(ctx, address, "", "")
		if err == nil && len(result.Articles) == 0 {
			err = ErrEmpty
		}
		var page *documentError
		if errors.As(err, &page) {
			err = ErrNoFeed
		}
		return address, result, err
	}
	search := discovery{fetch: fetch, seen: map[string]bool{address: true}, resolved: make(map[string]bool), remaining: 2 * maxCandidates}
	if hint := homepageFeed(address); hint != "" {
		search.seen[hint] = true
		search.remaining--
		child, stop := context.WithTimeout(ctx, 5*time.Second)
		result, e := fetch(child, hint, "", "")
		stop()
		if e == nil && len(result.Articles) > 0 {
			return hint, result, nil
		}
	}
	out, err := fetch(ctx, address, "", "")
	var doc *documentError
	if !errors.As(err, &doc) {
		if err == nil && len(out.Articles) == 0 {
			err = ErrEmpty
		}
		return address, out, err
	}
	if len(doc.data) > Limit {
		return "", Result{}, ErrFeedTooLarge
	}
	original, _ := url.Parse(address)
	base := doc.base
	search.seen[base.String()] = true
	// A redirect to a different site's consent or sign-in page must not
	// subscribe the reader to that site's news or send it guessed paths.
	if discoveryHost(original, base) {
		search.page(ctx, base, candidates(base, doc.data))
	} else {
		base = original
	}
	home := siteRoot(base.String())
	if len(search.choices.Items) == 0 && !search.seen[home] {
		// A pasted article may have no feed metadata of its own. Never carry
		// its path, fragment, or query string into the homepage request.
		if hint := homepageFeed(home); hint != "" {
			search.check(ctx, base, []string{hint}, false)
		}
		if len(search.choices.Items) == 0 {
			links := search.check(ctx, base, []string{home}, true)
			search.page(ctx, base, links)
		}
	}
	if len(search.choices.Items) == 0 && home != "" {
		// Stop after the first successful group. A server may distinguish
		// /feed from /feed/ even if it redirects most other trailing slashes.
		for _, group := range [][]string{
			{"feed/", "feed", "rss.xml", "atom.xml", "feed.xml", "rss", "index.xml", "feed.json"},
			{"?feed=rss2", "feed/atom/", "blog/index.xml", "rss/index.xml", "rss/news/", "topnews.rss", "rss/artikel.feed.xml", "sitemap_news.xml"},
		} {
			var paths []string
			for _, suffix := range group {
				paths = append(paths, home+suffix)
			}
			search.check(ctx, base, paths, false)
			if len(search.choices.Items) != 0 || search.remaining == 0 {
				break
			}
		}
	}
	switch len(search.choices.Items) {
	case 0:
		if ctx.Err() != nil {
			return "", Result{}, ctx.Err()
		}
		return "", Result{}, ErrNoFeed
	case 1:
		return search.choices.Items[0].URL, search.first, nil
	default:
		return "", Result{}, &search.choices
	}
}
