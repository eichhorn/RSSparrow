package search

import (
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode"
)

var badSearch = errors.New("invalid search")

// Values always go through bind. Only fixed SQL fragments leave the parser.
type searchParser struct {
	zone   string
	tokens []string
	bind   func(any) string
}

func Where(q, zone string, bind func(any) string) (string, error) {
	if len(q) > 600 || strings.ContainsRune(q, 0) {
		return "", badSearch
	}
	p := searchParser{bind: bind, zone: zone}
	var word strings.Builder
	flush := func() {
		if word.Len() > 0 {
			p.tokens = append(p.tokens, word.String())
			word.Reset()
		}
	}
	quote, escape := false, false
	for _, c := range q {
		switch {
		case escape:
			word.WriteRune(c)
			escape = false
		case quote && c == '\\':
			escape = true
		case c == '"':
			quote = !quote
			word.WriteRune(c)
		case quote:
			word.WriteRune(c)
		case unicode.IsSpace(c):
			flush()
		case c == '(' || c == ')' || c == '-' && word.Len() == 0:
			flush()
			p.tokens = append(p.tokens, string(c))
		default:
			word.WriteRune(c)
		}
	}
	flush()
	if quote || len(p.tokens) > 64 {
		return "", badSearch
	}
	sql, err := p.expr()
	if err != nil || len(p.tokens) > 0 {
		return "", badSearch
	}
	return "(" + sql + ")", nil
}

func (p *searchParser) take(token string) bool {
	if len(p.tokens) == 0 || p.tokens[0] != token {
		return false
	}
	p.tokens = p.tokens[1:]
	return true
}

// Alternatives contain implicit or explicit conjunctions. NOT binds most tightly.
func (p *searchParser) expr() (string, error) {
	var parts []string
	for {
		var group []string
		for {
			negate := p.take("-") || p.take("NOT")
			var term string
			var err error
			if p.take("(") {
				term, err = p.expr()
				if !p.take(")") {
					return "", badSearch
				}
				term = "(" + term + ")"
			} else {
				if len(p.tokens) == 0 || p.take(")") || p.take("AND") || p.take("OR") || p.take("-") || p.take("NOT") {
					return "", badSearch
				}
				term, err = p.atom(p.tokens[0])
				p.tokens = p.tokens[1:]
			}
			if err != nil {
				return "", err
			}
			if negate {
				term = "NOT (" + term + ")"
			}
			group = append(group, term)
			if len(p.tokens) == 0 || p.tokens[0] == ")" || p.tokens[0] == "OR" {
				break
			}
			p.take("AND")
		}
		parts = append(parts, strings.Join(group, " AND "))
		if !p.take("OR") {
			return strings.Join(parts, " OR "), nil
		}
	}
}

func (p *searchParser) atom(token string) (string, error) {
	field, v, has := strings.Cut(token, ":")
	if !has || strings.HasPrefix(token, `"`) {
		field, v = "", token
	}
	field = strings.ToLower(field)
	fn := "plainto_tsquery"
	if len(v) >= 2 && v[0] == '"' && v[len(v)-1] == '"' {
		v = v[1 : len(v)-1]
		fn = "phraseto_tsquery"
	}
	if strings.TrimSpace(v) == "" {
		return "", badSearch
	}
	switch field {
	case "", "title", "body", "content":
		col := "a.search"
		if field != "" {
			if field == "body" {
				field = "content"
			}
			col = "to_tsvector('simple',a." + field + ")"
		}
		return col + " @@ " + fn + "('simple'," + p.bind(v) + ")", nil
	case "feed":
		return "strpos(lower(coalesce(nullif(f.alias,''),f.title)),lower(" + p.bind(v) + "))>0", nil
	case "feed_id", "article_id":
		n, err := strconv.ParseInt(v, 10, 64)
		if err == nil && n > 0 {
			if field == "article_id" {
				return "a.id=" + p.bind(n), nil
			}
			return "a.feed=" + p.bind(n), nil
		}
	case "folder", "tag":
		return "EXISTS (SELECT FROM unnest(f.folders) AS folder(name) WHERE lower(folder.name)=lower(" + p.bind(v) + "))", nil
	case "is", "has":
		if sql, ok := map[string]string{"is:archived": "a.archived", "is:later": "a.wake_at IS NOT NULL", "is:snoozed": "a.wake_at IS NOT NULL", "is:unread": "NOT a.is_read", "is:read": "a.is_read", "is:starred": "a.starred", "is:updated": "a.updated_at IS NOT NULL", "is:recent": "a.read_at IS NOT NULL", "is:unfiled": "cardinality(f.folders)=0", "has:image": "a.thumbnail<>''"}[field+":"+strings.ToLower(v)]; ok {
			return sql, nil
		}
	case "after", "before", "published":
		op := ">="
		if field == "before" {
			op = "<"
		}
		if field == "published" {
			op = ""
			for _, cmp := range []string{">=", "<=", ">", "<"} {
				if strings.HasPrefix(v, cmp) {
					op = cmp
					v = v[len(cmp):]
					break
				}
			}
			if op == "" {
				return "", badSearch
			}
		}
		if strings.HasPrefix(v, "now-") && len(v) > 5 {
			unit := map[byte]int64{'h': 3600, 'd': 86400, 'w': 604800}[v[len(v)-1]]
			n, err := strconv.Atoi(v[4 : len(v)-1])
			if unit > 0 && err == nil && n > 0 && n <= 10000 {
				return "a.published" + op + "(extract(epoch from now())::bigint-" + p.bind(int64(n)*unit) + "::bigint)", nil
			}
		}
		if len(p.zone) > 80 || strings.Contains(p.zone, "..") || strings.HasPrefix(p.zone, "/") || p.zone == "Local" {
			return "", badSearch
		}
		loc, err := time.LoadLocation(p.zone)
		if err != nil {
			return "", badSearch
		}
		d, err := time.ParseInLocation("2006-01-02", v, loc)
		if err == nil {
			return "a.published" + op + p.bind(d.Unix()), nil
		}
	case "reading-time":
		for _, cmp := range []string{"<=", ">=", "<", ">", "="} {
			if strings.HasPrefix(v, cmp) {
				n, err := strconv.Atoi(v[len(cmp):])
				if err == nil && n > 0 && n <= 1440 {
					return `((cardinality(regexp_split_to_array(trim(a.content), '\s+'))+219)/220)` + cmp + p.bind(n), nil
				}
				break
			}
		}
	}
	return "", badSearch
}
