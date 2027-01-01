package feeds

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"github.com/eichhorn/rssparrow/internal/release"
)

// UserAgent identifies reader-originated requests to publishers and catalogues.
var UserAgent = "RSSparrow/" + release.Version

var denied = errors.New("destination not allowed")

func Normalize(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || len(raw) > 2000 || u.Hostname() == "" || u.User != nil || strings.ContainsAny(raw, " \t\r\n\\") || (u.Scheme != "https" && u.Scheme != "http") {
		return "", denied
	}
	port := u.Port()
	if port != "" && !(port == "443" && u.Scheme == "https" || port == "80" && u.Scheme == "http") {
		return "", denied
	}
	host := strings.ToLower(u.Hostname())
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	u.Host = host
	u.Fragment = ""
	if u.Path == "" {
		u.Path = "/"
	}
	if len(u.String()) > 2000 {
		return "", denied
	}
	return u.String(), nil
}

var special = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"), netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"), netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"), netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001::/23"), netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"), netip.MustParsePrefix("3fff::/20"),
}

// PublicAddress applies the same destination policy when sharing a URL without fetching it.
func PublicAddress(ip netip.Addr) bool { return public(ip) }

func public(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.Zone() != "" {
		return false
	}
	if ip.Is6() && !netip.MustParsePrefix("2000::/3").Contains(ip) {
		return false
	}
	for _, prefix := range special {
		if prefix.Contains(ip) {
			return false
		}
	}
	return true
}

func dial(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil || len(ips) == 0 {
		return nil, denied
	}
	for _, ip := range ips {
		if !public(ip) {
			return nil, denied
		}
	}
	d := net.Dialer{Timeout: 6 * time.Second}
	for _, ip := range ips {
		conn, err := d.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if err == nil {
			return conn, nil
		}
	}
	return nil, denied
}

var client = &http.Client{
	Timeout: 25 * time.Second,
	Transport: &http.Transport{DialContext: dial, MaxIdleConns: 16, IdleConnTimeout: 45 * time.Second,
		TLSHandshakeTimeout: 7 * time.Second, ResponseHeaderTimeout: 10 * time.Second, MaxResponseHeaderBytes: 65536},
	CheckRedirect: checkRedirect,
}

func checkRedirect(req *http.Request, via []*http.Request) error {
	previous := via[len(via)-1].URL
	if len(via) > 4 || previous.Scheme == "https" && req.URL.Scheme != "https" {
		return denied
	}
	if req.URL.Host != via[0].URL.Host {
		req.Header.Del("If-None-Match")
		req.Header.Del("If-Modified-Since")
	}
	_, err := Normalize(req.URL.String())
	return err
}

// Some publishers still advertise a legacy HTTP Location from an HTTPS
// feed. Try only its secure equivalent. Never retry over plain HTTP.
func feedRedirect(req *http.Request, via []*http.Request) error {
	if via[len(via)-1].URL.Scheme == "https" && req.URL.Scheme == "http" {
		if req.URL.Port() != "" || req.URL.Hostname() == "" || req.URL.Opaque != "" {
			return denied
		}
		req.URL.Scheme = "https"
	}
	return checkRedirect(req, via)
}

type Result struct {
	Measure               Measurement
	Title, ETag, Modified string
	Articles              []Article
	resolved              string // transient, for discovery deduplication only
}

var ErrInvalidFeed = errors.New("invalid feed document")

// Keep new subscriptions and imported URLs consistent with Discover.
// A feed host alias is also valid when polling an existing subscription.
func canonicalFeedURL(address string) string {
	switch address {
	case "https://rss.golem.de/", "http://rss.golem.de/":
		return golemAll
	}
	return address
}

func fetchMeasured(ctx context.Context, raw, etag, modified string) (Result, error) {
	var out Result
	address, err := Normalize(raw)
	if err != nil {
		return out, err
	}
	address = canonicalFeedURL(address)
	req, err := http.NewRequestWithContext(ctx, "GET", address, nil)
	if err != nil {
		return out, err
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", "application/rss+xml, application/atom+xml, application/feed+json, application/rdf+xml, application/xml, text/xml, text/html;q=0.8, */*;q=0.5")
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	if modified != "" {
		req.Header.Set("If-Modified-Since", modified)
	}
	reader := *client
	reader.CheckRedirect = feedRedirect
	resp, err := reader.Do(req)
	if err != nil {
		return out, err
	}
	defer resp.Body.Close()
	out.Measure.Status = resp.StatusCode
	if resp.Request.URL.String() != address {
		out.Measure.Redirect = resp.Request.URL.Hostname()
	}
	if resp.StatusCode == 304 && (etag != "" || modified != "") {
		out.ETag, out.Modified = etag, modified
		return out, nil
	}
	if resp.StatusCode != 200 {
		return out, errors.New("unsuccessful fetch")
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, Limit+1))
	if err != nil {
		return out, err
	}
	// A large homepage can still advertise feeds in its head. Inspect only
	// the bounded prefix of unmistakable HTML. Never truncate an actual feed.
	if len(data) > Limit && strings.HasPrefix(http.DetectContentType(data), "text/html") {
		return out, &documentError{resp.Request.URL, data[:Limit]}
	}
	out.Title, out.Articles, err = parseFeed(data, resp.Request.URL.String(), resp.Header.Get("Content-Type"), &out.Measure)
	if err != nil {
		// Directory discovery reads the original HTML. An unknown page
		// charset must not prevent discovery of ASCII feed links.
		if errors.Is(err, ErrEncoding) && strings.HasPrefix(http.DetectContentType(data), "text/html") {
			return out, &documentError{resp.Request.URL, data}
		}
		if errors.Is(err, ErrEncoding) || errors.Is(err, ErrFeedTooLarge) {
			return out, err
		}
		// Keep malformed feeds out of HTML discovery. Never follow links
		// from article bodies or return publisher-supplied error text.
		if out.Measure.Kind != "" {
			return out, ErrInvalidFeed
		}
		return out, &documentError{resp.Request.URL, data}
	}
	out.ETag, out.Modified = resp.Header.Get("ETag"), resp.Header.Get("Last-Modified")
	if out.Measure.Redirect != "" {
		out.resolved, _ = Normalize(resp.Request.URL.String())
	}
	return out, err
}

// SharingTransport uses public addresses only. Callers must reject redirects.
func SharingTransport() http.RoundTripper { return client.Transport }
