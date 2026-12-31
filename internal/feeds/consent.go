package feeds

import (
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

var ErrConsent = errors.New("publisher requires cookie selection")

// Consent is scoped to an exact HTTPS article origin. Never forward a Cookie header on redirects.
type Consent struct {
	Host   string
	Values map[string]string
}

func (c Consent) Valid() bool {
	if len(c.Values) == 0 || len(c.Values) > 3 || c.Host == "" {
		return false
	}
	for name, value := range c.Values {
		if !preferenceName.MatchString(name) || sensitiveName.MatchString(name) || len(name) > 90 {
			return false
		}
		cookie := http.Cookie{Name: name, Value: value}
		if len(value) == 0 || len(value) > 4096 || cookie.Valid() != nil || strings.ContainsAny(value, ",; ") {
			return false
		}
	}
	return true
}

var preferenceName = regexp.MustCompile(`(?i)(consent|privacy|cookie[-_]?(choice|notice|policy|yes|settings|prefs|banner|accepted)|^(cmp|cmplz|optanon|didomi|euconsent|tcf)|[_-]c[0-9]+date$)`)
var sensitiveName = regexp.MustCompile(`(?i)(session|auth|login|password|csrf|jwt|bearer|access|refresh|account|credential|secret|userid|identity|tracking|analytics)`)

func (c Consent) apply(req *http.Request) {
	req.Header.Del("Cookie")
	if req.URL.Scheme != "https" || req.URL.Host != c.Host || !c.Valid() {
		return
	}
	for name, value := range c.Values {
		req.AddCookie(&http.Cookie{Name: name, Value: value})
	}
}

// Check navigation and extracted copy separately. A footer alone is insufficient.
func consentPage(u *url.URL) bool {
	path := strings.ToLower(u.Path)
	return strings.HasPrefix(strings.ToLower(u.Hostname()), "consent.") || strings.Contains(path, "/zustimmung/") || strings.Contains(path, "/consent/") || strings.Contains(path, "/cookie-wall/")
}
func consentCopy(text string) bool {
	text = strings.ToLower(strings.Join(strings.Fields(text), " "))
	if len(text) > 12000 {
		return false
	}
	intro := text[:min(len(text), 520)]
	has := func(haystack string, options ...string) bool {
		for _, part := range options {
			if strings.Contains(haystack, part) {
				return true
			}
		}
		return false
	}
	if !has(intro, "accept cookies", "accept all cookies", "cookies akzeptieren", "cookies zustimmen", "wir verwenden cookies", "we use cookies", "ihre einwilligung", "before you continue", "deine zustimmung", "wir nutzen cookies", "cookie settings", "cookie-einstellungen") {
		return false
	}
	signals := 0
	for _, group := range [][]string{{"privacy policy", "privacy center", "datenschutz"}, {"advertising", "tracking", "werbung", "personalised ads", "personalisierte anzeigen"}, {"reject all", "alle ablehnen", "manage preferences", "einstellungen verwalten", "consent dialog", "cookies must be enabled", "einwilligung widerrufen", "consent at any time", "nur notwendige"}} {
		if has(text, group...) {
			signals++
		}
	}
	return signals >= 2
}

// Only return declared preference names, never cookie values or executable content.
var declaredCookie = regexp.MustCompile(`(?i)["'](?:cookieName|cookieDateName|consentCookieName|cookieConsentName)["']\s*:\s*["']([a-z0-9_.-]{1,90})["']`)

func preferenceHints(page []byte) []string {
	var names []string
	seen := map[string]bool{}
	for _, pair := range declaredCookie.FindAllSubmatch(page, 24) {
		name := string(pair[1])
		if seen[name] || !preferenceName.MatchString(name) || sensitiveName.MatchString(name) {
			continue
		}
		seen[name] = true
		names = append(names, name)
		if len(names) == 3 {
			break
		}
	}
	return names
}
