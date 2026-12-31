package store

import (
	"context"
	"database/sql"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/lib/pq"
)

// Ignore frequent headline filler. Replacements describe the event, never a publisher.
var eventVocabulary = func() map[string]string {
	d := map[string]string{}
	for _, w := range strings.Fields("der die das den dem des ein eine eines einer einem einen und oder wie was wer warum jetzt schon mehr auch sind soll wird werden haben kann ist mit ohne von aus für bei als über nach unter durch seine ihrer dieser diese neues neue neuen neuer neu erste erstmals endlich bald heute gibt kommt zeigt bringt macht geht laut zum zur vor bis auf sich nicht wieder noch hier alle alles gibt mal the and that this from now its new with for after over will has how first more out about are into next just not your here says") {
		d[w] = ""
	}
	for tag, list := range map[string]string{
		"release":       "release releases erscheint erschienen veröffentlicht veröffentlichen veröffentlichtes verfügbar startet launches introduces launched unveils announces veröffentlicht vorgestellt stellt präsentiert angekündigt kündigt",
		"patch":         "schließt schließen schliesst behoben behebt patch patches patcht fixes patched",
		"vulnerability": "sicherheitslücke sicherheitslücken schwachstelle schwachstellen lücke lücken vulnerability vulnerabilities flaw flaws",
		"outage":        "ausfall störung ausgefallen outage outages downtime down",
		"acquisition":   "übernimmt übernahme kauft acquires acquisition buys",
		"price":         "preis preise preiserhöhung teurer günstiger price pricing prices",
		"recall":        "rückruf zurückgerufen recalls recall",
		"delay":         "verschiebt verschoben verschiebung delays delayed",
		"update":        "updates update aktualisierung",
	} {
		for _, w := range strings.Fields(list) {
			d[w] = tag
		}
	}
	return d
}()

type eventText struct {
	title, lead   map[string]bool
	terms, digits []string
}

func eventTokens(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range words(s) {
		if v, ok := eventVocabulary[w]; ok {
			w = v
		}
		if utf8.RuneCountInString(w) >= 3 || strings.IndexFunc(w, unicode.IsNumber) >= 0 {
			m[w] = true
		}
	}
	return m
}
func describe(title, body string) eventText {
	e := eventText{title: eventTokens(title), lead: eventTokens(body), digits: numbers(title)}
	for w := range e.title {
		e.terms = append(e.terms, w)
	}
	slices.Sort(e.terms)
	slices.Sort(e.digits)
	return e
}
func eventAction(s string) bool {
	switch s {
	case "release", "patch", "outage", "acquisition", "price", "recall", "delay":
		return true
	}
	return false
}
func eventScore(a, b eventText) int {
	if len(a.digits) > 0 && len(b.digits) > 0 && !slices.Equal(a.digits, b.digits) {
		return 0
	}
	common, specific, support := 0, 0, 0
	var actionA, actionB, sharedAction bool
	for w := range a.title {
		if eventAction(w) {
			actionA = true
		}
		if !b.title[w] {
			continue
		}
		common++
		if eventAction(w) {
			sharedAction = true
		} else if w != "update" && w != "vulnerability" && w != "security" && w != "test" && w != "version" && w != "software" && w != "system" {
			specific++
		}
	}
	for w := range b.title {
		if eventAction(w) {
			actionB = true
		}
	}
	if actionA && actionB && !sharedAction {
		return 0
	}
	for w := range a.lead {
		if !a.title[w] && !b.title[w] && b.lead[w] && len(w) >= 5 {
			support++
		}
	}
	// Two shared topical words alone are insufficient. Demand corroboration.
	if specific < 1 || common < 2 {
		return 0
	}
	if common == 2 && (specific < 2 || support < 3) {
		return 0
	}
	if specific == 1 && support < 3 {
		return 0
	}
	coverage := 200 * common / (len(a.title) + len(b.title))
	if coverage < 42 || coverage < 60 && support < 2 {
		return 0
	}
	return coverage + min(5, support)*5 + common*3
}

type eventArticle struct {
	id, owner, feed, stamp int64
	title, lead            string
}

func assignEvent(ctx context.Context, tx *sql.Tx, a eventArticle) error {
	e := describe(a.title, a.lead)
	leader, best := a.id, 0
	if len(e.terms) >= 2 {
		// Restrict both the seed distance and the total span. No transitive chains.
		rows, err := tx.QueryContext(ctx, `SELECT i.article,b.title,left(b.content,650)
 FROM copy_index i JOIN articles b ON b.id=i.article
 WHERE i.owner=$1 AND i.event_id=i.article AND i.event_terms && $2::text[]
 AND b.feed<>$3 AND b.published BETWEEN $4::bigint-129600 AND $4::bigint+129600
 AND NOT EXISTS(SELECT 1 FROM copy_index m JOIN articles c ON c.id=m.article
   WHERE m.event_id=i.article AND (c.feed=$3 OR c.published NOT BETWEEN $4::bigint-129600 AND $4::bigint+129600))
 ORDER BY abs(b.published-$4),i.article LIMIT 64`, a.owner, pq.Array(e.terms), a.feed, a.stamp)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id int64
			var title, lead string
			if err = rows.Scan(&id, &title, &lead); err != nil {
				return err
			}
			if score := eventScore(e, describe(title, lead)); score > best {
				leader, best = id, score
			}
		}
		if err = rows.Err(); err != nil {
			return err
		}
	}
	_, err := tx.ExecContext(ctx, "UPDATE copy_index SET event_id=$2,event_terms=$3 WHERE article=$1", a.id, leader, pq.Array(e.terms))
	return err
}

// IndexEvents also backfills articles indexed before the migration.
func IndexEvents(ctx context.Context, db *sql.DB) (int, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var locked bool
	if err = tx.QueryRowContext(ctx, "SELECT pg_try_advisory_xact_lock(61732463)").Scan(&locked); err != nil || !locked {
		return 0, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT a.id,a.owner,a.feed,a.published,a.title,left(a.content,650)
 FROM copy_index i JOIN articles a ON a.id=i.article
 WHERE i.anchor=i.article AND i.event_id IS NULL ORDER BY i.article LIMIT 32 FOR UPDATE OF i SKIP LOCKED`)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var batch []eventArticle
	for rows.Next() {
		var a eventArticle
		if err = rows.Scan(&a.id, &a.owner, &a.feed, &a.stamp, &a.title, &a.lead); err != nil {
			return 0, err
		}
		batch = append(batch, a)
	}
	if err = rows.Err(); err != nil {
		return 0, err
	}
	for _, a := range batch {
		if err = assignEvent(ctx, tx, a); err != nil {
			return 0, err
		}
	}
	return len(batch), tx.Commit()
}
