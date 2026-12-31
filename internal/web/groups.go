package web

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/lib/pq"
	"regexp"
	"strings"
)

// Only the newest ready representatives participate. Never embed on a read.
type report42 struct {
	ID, Feed      int64
	Title, Source string
	Published     int64
	vector        pq.Float32Array
	terms         map[string]bool
	numbers       string
	isolated      bool
}

func (s *Server) reports42(ctx context.Context, owner int64, days int) ([]report42, error) {
	v, err := s.aiState(ctx, owner)
	if err != nil || !v.active() {
		return nil, err
	}
	var gen int64
	err = s.db.QueryRowContext(ctx, "SELECT generation FROM search_jobs WHERE owner=$1 AND stamp=$2", owner, v.searchStamp()).Scan(&gen)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, candidates40+`SELECT c.id,a.feed,left(a.title,300),c.source,c.published,v.embedding,
 i.event_id=i.article AND NOT EXISTS(SELECT FROM copy_index m WHERE m.owner=$1 AND m.article<>i.article AND (m.anchor=i.article OR m.event_id=i.article))
 FROM candidates c JOIN search_vectors v ON `+ready40+`
 JOIN articles a ON a.id=c.id JOIN copy_index i ON i.article=c.id
 WHERE i.anchor=i.article AND NOT i.separate AND i.event_id IS NOT NULL
 AND c.published BETWEEN extract(epoch FROM now())::bigint-86400*$3::int AND extract(epoch FROM now())::bigint
 ORDER BY c.published DESC,c.id DESC LIMIT 256`, owner, gen, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []report42
	for rows.Next() {
		var x report42
		if err = rows.Scan(&x.ID, &x.Feed, &x.Title, &x.Source, &x.Published, &x.vector, &x.isolated); err != nil {
			return nil, err
		}
		x.describe()
		out = append(out, x)
	}
	return out, rows.Err()
}

var groupWords = regexp.MustCompile(`[\pL\pN]+(?:-[\pL\pN]+)*`)
var genericTerms = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(`
 ab aber about after aktuell aktuellste aktuellsten all alle allen alles als am an
 and andere are as at auch auf aus bald be before bei beim bekommen
 bericht besser best besten billion bis bleibt bringen bringt by can could da dabei
 dafür dann darum darüber das dass dazu dem den der des die diese diesen
 dieser dieses do doch dollar drei du durch ein eine einem einen einer eines
 einfach endlich er erhält erklärt erste ersten es etwa etwas euch euro first for
 from für ganz gegen geht gets gibt haben has hat have heute hier hinter
 how if ihr im immer in ins into is ist it its jahr jahre
 jahren jetzt just kann kein keine kommen kommt können könnte könnten lassen launches laut
 lesen lässt macht man mehr mehrere meldung milliarden million millionen mit more muss my
 nach neu neue neuen neuer neues new news nicht no noch not now nun
 nur ob oder of ohne on or out over per pro release review reviews
 says schließt schon sehr sein seine seit selbst should sich sie sind so sofort
 soll sollen startet statt steht stellt test tests than that the their these they
 this tipps to too trotzdem um und unter up update updates us verfügbar version
 video videos viel viele vom von vor vorerst warum was we weil weiter wenn
 werden what when which who why wie wieder will wir wird wirklich with wo
 would year years you your zeigt zu zum zur zurück zwei über`) {
		m[w] = true
	}
	return m
}()

func (x *report42) describe() {
	x.terms = map[string]bool{}
	for _, w := range groupWords.FindAllString(strings.ToLower(x.Title), 32) {
		if strings.ContainsAny(w, "0123456789") {
			x.numbers += " " + w
		}
		if len([]rune(w)) >= 3 && !genericTerms[w] {
			x.terms[w] = true
		}
	}
}

// Return a direct match to a seed. Shared entities alone cannot establish a copy.
func (x report42) match(y report42) (float32, bool) {
	if len(x.vector) == 0 || len(x.vector) != len(y.vector) || x.numbers != y.numbers {
		return 0, false
	}
	shared := 0
	for t := range x.terms {
		if y.terms[t] {
			shared++
		}
	}
	if shared == 0 {
		return 0, false
	}
	var score float32
	for i, z := range x.vector {
		score += z * y.vector[i]
	}
	if score >= .94 && shared >= 3 && 4*shared >= 3*max(len(x.terms), len(y.terms)) {
		return score, true
	}
	if x.Feed != y.Feed && ((score >= .76 && shared >= 2) || score >= .84) {
		return score, false
	}
	return 0, false
}

type link42 struct {
	Article, Anchor, Event int64
	Reason                 string
}

// Input is newest first. Match only leaders, never a chain of related reports.
func groups42(items []report42, copies, events bool) []link42 {
	var groups [][]report42
	var links []link42
	for _, x := range items {
		if !x.isolated {
			continue
		}
		best := -1
		var high float32
		dup := false
		for i, g := range groups {
			seed := g[0]
			age := seed.Published - x.Published
			if age > 7*86400 {
				continue
			}
			score, same := seed.match(x)
			if score == 0 || same && !copies || !same && (!events || age > 36*3600) {
				continue
			}
			if !same {
				used := false
				for _, story := range g {
					if story.Feed == x.Feed {
						used = true
						break
					}
				}
				if used {
					continue
				}
			}
			if (same && !dup) || (same == dup && score > high) {
				high, best, dup = score, i, same
			}
		}
		if best < 0 {
			groups = append(groups, []report42{x})
			continue
		}
		leader := groups[best][0].ID
		if dup {
			links = append(links, link42{x.ID, leader, leader, "semantic"})
		} else {
			groups[best] = append(groups[best], x)
			links = append(links, link42{x.ID, x.ID, leader, "related"})
		}
	}
	return links
}

// Shadow the metadata relation for this statement only, including expansion
// and bulk operations. Existing groups and manual splits always take priority.
func (s *Server) overlay42(ctx context.Context, owner int64, copies, events bool, bind func(any) string) (string, error) {
	items, err := s.reports42(ctx, owner, 7)
	if err != nil {
		return "", err
	}
	links := groups42(items, copies, events)
	if len(links) == 0 {
		return "", nil
	}
	raw, err := json.Marshal(links)
	if err != nil {
		return "", err
	}
	return `copy_index AS MATERIALIZED (
 SELECT i.article,i.owner,i.separate,coalesce(m."Anchor",i.anchor) anchor,
 coalesce(m."Event",i.event_id) event_id,coalesce(m."Reason",i.reason) reason
 FROM copy_index i LEFT JOIN jsonb_to_recordset(` + bind(string(raw)) + `::jsonb)
 AS m("Article" bigint,"Anchor" bigint,"Event" bigint,"Reason" text)
 ON i.article=m."Article" AND i.anchor=i.article AND i.event_id=i.article AND NOT i.separate
 WHERE i.owner=$1) `, nil
}
