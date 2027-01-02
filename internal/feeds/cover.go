package feeds

import (
	"net/url"
	"regexp"
	"strings"
)

var wordpressSize = regexp.MustCompile(`(?i)-[1-9][0-9]{1,4}x[1-9][0-9]{1,4}(\.(?:png|jpe?g|webp|gif|avif))$`)
var imageDimension = regexp.MustCompile(`^[1-9][0-9]{0,4}$`)

// coverKey is for comparison only. Never fetch or sign this URL.
func coverKey(address string) string {
	u, err := url.Parse(address)
	if err != nil {
		return address
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return address
	}
	if strings.Contains(u.Path, "/wp-content/uploads/") && u.RawPath == "" {
		u.Path = wordpressSize.ReplaceAllString(u.Path, "$1")
	}
	for _, name := range []string{"w", "h", "width", "height"} {
		if values := q[name]; len(values) == 1 && imageDimension.MatchString(values[0]) {
			q.Del(name)
		}
	}
	u.RawQuery = q.Encode()
	return u.String()
}
