package feeds

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"

	dom "golang.org/x/net/html"
)

// Interpret a bounded, non-executable subset of ABP. Never inject CSS or JS.
var FilterURLs = [...]string{
	"https://easylist.to/easylist/easylist.txt",
	"https://easylist.to/easylistgermany/easylistgermany.txt",
	"https://easylist.to/easylist/easyprivacy.txt",
}

type FilterRules struct {
	hosts        map[string]bool
	hide, except map[string]map[string]bool
	Count        int
}

var lists [3]atomic.Pointer[FilterRules]

func InstallRules(i int, r *FilterRules) { lists[i].Store(r) }

var simpleHost = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]*\.[a-z]{2,}$`)
var simpleSelector = regexp.MustCompile(`^[.#][a-zA-Z_-][a-zA-Z_0-9-]{0,100}$`)

func CompileRules(data []byte) *FilterRules {
	r := &FilterRules{map[string]bool{}, map[string]map[string]bool{}, map[string]map[string]bool{}, 0}
	for raw := range strings.SplitSeq(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || line[0] == '!' || len(line) > 512 {
			continue
		}
		entry, allow := strings.CutPrefix(line, "@@")
		if strings.HasPrefix(entry, "||") {
			host, opts, ok := strings.Cut(entry[2:], "^")
			if ok && simpleHost.MatchString(host) && (opts == "" || opts == "$image") {
				if prev, seen := r.hosts[host]; !seen || prev {
					r.hosts[host] = !allow
				}
				r.Count++
			}
			continue
		}
		sites, sel, ok := strings.Cut(line, "##")
		dst := r.hide
		if !ok {
			sites, sel, ok = strings.Cut(line, "#@#")
			dst = r.except
		}
		if !ok || !simpleSelector.MatchString(sel) {
			continue
		}
		if dst[sel] == nil {
			dst[sel] = map[string]bool{}
		}
		for site := range strings.SplitSeq(sites, ",") {
			if site == "" && sites == "" || simpleHost.MatchString(site) {
				dst[sel][site] = true
				r.Count++
			}
		}
	}
	return r
}
func DownloadRules(ctx context.Context, i int) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", FilterURLs[i], nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20+1))
	if err != nil || resp.StatusCode != 200 || len(b) > 8<<20 || !bytes.HasPrefix(b, []byte("[Adblock Plus ")) || bytes.IndexByte(b, 0) >= 0 {
		return nil, errors.New("invalid filter list")
	}
	return b, nil
}

type filterSet struct {
	level, site string
	rules       []*FilterRules
}

func ValidPolicy(s string) bool {
	if s == "off" {
		return true
	}
	level, bits, ok := strings.Cut(s, ":")
	return ok && (level == "light" || level == "standard" || level == "strict") && len(bits) == 1 && bits[0] >= '0' && bits[0] <= '7'
}
func policy(mode, raw string) filterSet {
	var f filterSet
	if !ValidPolicy(mode) || mode == "off" {
		return f
	}
	level, s, _ := strings.Cut(mode, ":")
	f.level = level
	if u, err := url.Parse(raw); err == nil {
		f.site = strings.ToLower(u.Hostname())
	}
	bits, _ := strconv.Atoi(s)
	for i := range lists {
		if bits&(1<<i) != 0 {
			if r := lists[i].Load(); r != nil {
				f.rules = append(f.rules, r)
			}
		}
	}
	return f
}
func (f filterSet) blocked(src string) bool {
	if len(f.rules) == 0 || src == "" {
		return false
	}
	u, e := url.Parse(src)
	if e != nil {
		return false
	}
	hit := false
	for h := strings.TrimSuffix(strings.ToLower(u.Hostname()), "."); h != ""; {
		for _, r := range f.rules {
			if block, ok := r.hosts[h]; ok {
				if !block {
					return false
				}
				hit = true
			}
		}
		_, h, _ = strings.Cut(h, ".")
	}
	return hit
}
func (f filterSet) cosmetic(key string) bool {
	hit := false
	for _, r := range f.rules {
		if r.hide[key] == nil && r.except[key] == nil {
			continue
		}
		for h := f.site; ; {
			if r.except[key][h] {
				return false
			}
			if r.hide[key][h] {
				hit = true
			}
			if h == "" {
				break
			}
			_, h, _ = strings.Cut(h, ".")
		}
	}
	return hit
}
func (f filterSet) remove(n *dom.Node) bool {
	if f.level == "" {
		return false
	}
	for _, a := range n.Attr {
		switch a.Key {
		case "src", "data-src", "data-original", "poster":
			if f.blocked(a.Val) {
				return true
			}
		case "srcset", "data-srcset":
			for src := range strings.SplitSeq(a.Val, ",") {
				if parts := strings.Fields(src); len(parts) > 0 && f.blocked(parts[0]) {
					return true
				}
			}
		case "class", "id":
			if f.level == "light" {
				continue
			}
			prefix := "."
			if a.Key == "id" {
				prefix = "#"
			}
			for _, key := range strings.Fields(a.Val) {
				if f.cosmetic(prefix + key) {
					return true
				}
			}
		}
	}
	return false
}
func BlockedImage(mode, src string) bool { return policy(mode, "").blocked(src) }

// Return nil for an unchanged body. Feed markup is never returned to a client.
func FilterFeed(mode, site, markup, plain string) (*string, bool) {
	if !ValidPolicy(mode) || mode == "off" {
		return nil, false
	}
	var cleaned string
	if strings.Contains(markup, "<") {
		root, err := dom.Parse(strings.NewReader(markup))
		if err != nil {
			return nil, false
		}
		c := Cleanup{Mode: mode}
		c.filter(root, site)
		if c.Removed == 0 {
			return nil, false
		}
		var buf bytes.Buffer
		if dom.Render(&buf, root) != nil {
			return nil, false
		}
		cleaned = Plain(buf.String(), 64000)
	} else if strings.HasPrefix(mode, "strict:") {
		var lines []string
		for line := range strings.SplitSeq(plain, "\n") {
			if !adLabel(line) && !legacyPromotion(line) {
				lines = append(lines, line)
			}
		}
		cleaned = strings.Join(lines, "\n")
	} else {
		return nil, false
	}
	if cleaned == plain {
		return nil, false
	}
	return &cleaned, true
}
