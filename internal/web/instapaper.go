package web

import (
	"context"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strings"

	"github.com/eichhorn/rssparrow/internal/feeds"
	"golang.org/x/net/publicsuffix"
)

var instapaperBearer = regexp.MustCompile(`^[A-Za-z0-9._~+/-]+=*$`)

type instapaperRelay struct {
	lookup    func(context.Context, string, string) ([]netip.Addr, error)
	transport http.RoundTripper
}

func defaultInstapaperRelay() instapaperRelay {
	return instapaperRelay{net.DefaultResolver.LookupNetIP, feeds.SharingTransport()}
}

// A signed or private link must stay local in its entirety. Stripping its
// signature could turn it into a different article or an unusable login link.
var (
	instapaperSecretKey   = regexp.MustCompile(`(?i)(token|secret|signature|session|password|passwd|credential|(api|auth|access|private)[_.-]?key|authcode|x[_.-]?(amz|goog)[_.-]|(^|[^a-z0-9])(auth|authorization|access|sig|key|policy|jwt|pwd|sid|code|oauth|csrf|nonce|expires|email|ticket|hmac|hash|invite|pass|sso|otp|keypairid)($|[^a-z0-9]))`)
	instapaperPrivatePath = regexp.MustCompile(`(?i)(/(magic[-_]?link|reset[-_]?password|password[-_]?reset|unsubscribe|invite|token|activate|verify[-_]?email)/|[;&?](jsessionid|phpsessid|token|sig|key)=)`)
	instapaperSecretValue = regexp.MustCompile(`(?i)([[:cntrl:]@]|%[a-f0-9]{2}|://|[a-z0-9_+-]{64,}|^eyJ[a-z0-9_-]+\.)`)
)

func instapaperTracking(key string) bool {
	k := strings.ToLower(key)
	switch k {
	case "fbclid", "gclid", "dclid", "msclkid", "gbraid", "wbraid", "igshid", "mc_cid", "mc_eid", "wt_mc", "_gl", "_hsenc", "_hsmi":
		return true
	}
	return strings.HasPrefix(k, "utm_")
}

// instapaperURL is the shared identity for local and remote URLs. Only sending
// requires DNS validation. Importing a library must not contact its publishers.
func instapaperURL(raw string) string {
	address, err := feeds.Normalize(raw)
	if err != nil {
		return ""
	}
	u, err := url.Parse(address)
	if err != nil || !additionalOrigin.MatchString("https://"+u.Hostname()) || instapaperPrivatePath.MatchString(u.Path) {
		return ""
	}
	host := u.Hostname()
	suffix, icann := publicsuffix.PublicSuffix(host)
	if (!icann && !strings.Contains(suffix, ".")) || host == suffix || strings.HasSuffix(host, ".arpa") {
		return ""
	}
	// Normalize already rejected nonstandard ports and stripped fragments.
	u.Host = host
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return ""
	}
	for key, values := range query {
		if instapaperTracking(key) {
			query.Del(key)
			continue
		}
		if key == "" || strings.Contains(key, "%") || instapaperSecretKey.MatchString(key) || instapaperSecretValue.MatchString(key) {
			return ""
		}
		for _, value := range values {
			if instapaperSecretValue.MatchString(value) || strings.ContainsAny(value, "?&=") && instapaperSecretKey.MatchString(value) {
				return ""
			}
		}
	}
	u.RawQuery = query.Encode()
	u.ForceQuery = false
	return u.String()
}

func (relay instapaperRelay) publicBookmark(ctx context.Context, raw string) (string, error) {
	address := instapaperURL(raw)
	if address == "" {
		return "", errInstapaperSkipped
	}
	u, err := url.Parse(address)
	if err != nil {
		return "", errInstapaperSkipped
	}
	ips, err := relay.lookup(ctx, "ip", u.Hostname())
	if err != nil || len(ips) == 0 {
		return "", errInstapaperFailed
	}
	for _, ip := range ips {
		if !feeds.PublicAddress(ip) {
			return "", errInstapaperSkipped
		}
	}
	return address, nil
}
