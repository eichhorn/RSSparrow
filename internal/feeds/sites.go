package feeds

import (
	"net/url"
	"regexp"
	"strings"

	"golang.org/x/net/publicsuffix"
)

const golemAll = "https://rss.golem.de/rss.php?feed=RSS2.0"

// Only public repository roots and their release list imply release updates.
// Other paths (including explicit feeds) and query strings keep their meaning.
var repositoryURL = regexp.MustCompile(`^https?://github\.com/([a-zA-Z0-9][a-zA-Z0-9-]{0,38})/([a-zA-Z0-9_.-]{1,100})(/releases)?/?$`)

func releaseFeed(address string) string {
	m := repositoryURL.FindStringSubmatch(address)
	if m == nil {
		return ""
	}
	repo := strings.TrimSuffix(m[2], ".git")
	if repo == "" || repo == "." || repo == ".." || strings.HasSuffix(repo, ".atom") {
		return ""
	}
	return "https://github.com/" + m[1] + "/" + repo + "/releases.atom"
}

// Shorthand is accepted only for discovery. Feed URLs in documents and
// imported subscriptions still go through the ordinary strict URL checks.
func discoveryURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	lower := strings.ToLower(raw)
	if !strings.HasPrefix(lower, "https://") && !strings.HasPrefix(lower, "http://") {
		raw = strings.TrimPrefix(raw, "//")
		host := raw
		if i := strings.IndexAny(raw, "/?#"); i >= 0 {
			host = raw[:i]
		}
		if !strings.Contains(host, ".") || strings.Contains(host, "@") || strings.HasSuffix(host, ":") {
			return "", denied
		}
		raw = "https://" + raw
	}
	return Normalize(raw)
}

// The primary feeds for these homepages can be checked even when an HTML
// consent screen hides navigation. Never apply a hint to a path or a query.
// Discovery still checks the website if the preferred feed stops working.
func homepageFeed(address string) string {
	root := strings.TrimPrefix(strings.TrimPrefix(address, "https://"), "http://")
	switch strings.TrimPrefix(root, "www.") {
	case "golem.de/":
		return golemAll
	case "technologyreview.com/":
		return "https://www.technologyreview.com/feed/"
	case "tagesschau.de/":
		return "https://www.tagesschau.de/xml/rss2/"
	case "spiegel.de/":
		return "https://www.spiegel.de/schlagzeilen/index.rss"
	case "heise.de/":
		return "https://www.heise.de/rss/heise-atom.xml"
	}
	return ""
}

// Ordinary links and directory hops may use www or a dedicated feed host,
// but not arbitrary siblings, unrelated domains or another hosted tenant.
func discoveryHost(base, target *url.URL) bool {
	site := strings.TrimPrefix(strings.ToLower(base.Hostname()), "www.")
	host := strings.ToLower(target.Hostname())
	if host == strings.ToLower(base.Hostname()) {
		return true
	}
	if host != site && host != "www."+site && host != "rss."+site && host != "feeds."+site && host != "feed."+site && host != "atom."+site {
		return false
	}
	domain, err := publicsuffix.EffectiveTLDPlusOne(site)
	other, e := publicsuffix.EffectiveTLDPlusOne(host)
	return err == nil && e == nil && domain == other
}
