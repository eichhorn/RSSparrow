package web

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/eichhorn/rssparrow/internal/feeds"
	"github.com/eichhorn/rssparrow/internal/store"
	"github.com/lib/pq"
)

type portableLibrary struct {
	Version     int
	Preferences json.RawMessage
	Folders     []string
	Feeds       []struct {
		ID                                           int64
		URL, Title, Alias, Priority, Cleanup, Source string
		Muted, Paused, Adaptive                      bool
		Folders                                      []string
	}
	Articles []struct {
		ID, Feed, Published                        int64
		UID, URL, Title, Content                   string
		Read, Starred, Archived, Later, WakeUnread bool
		ReadAt, Wake                               *time.Time
		Labels                                     []string
		Positions                                  []struct {
			Full     bool
			Fraction int
		}
		Activity []struct {
			Bucket  time.Time
			Seconds int
		}
	}
	Styles []struct{ Name, Color, Icon string }
	Rules  []struct {
		store.Rule
		Label string
		Seed  int64
	}
	Searches []savedSearch
}

var retiredFilter = regexp.MustCompile(`(?i)(^|[[:space:](-])label:`)
var idReference = regexp.MustCompile(`\b(feed_id|article_id):[0-9]+\b`)
var uidPattern = regexp.MustCompile("^[0-9a-f]{64}$")

func remapFeedOrder(order map[string][]int64, ids map[int64]int64) {
	for folder, old := range order {
		mapped := old[:0]
		for _, key := range old {
			if id := ids[key]; id != 0 {
				mapped = append(mapped, id)
			}
		}
		if len(mapped) == 0 {
			delete(order, folder)
		} else {
			order[folder] = mapped
		}
	}
}

func (s *Server) portable(w http.ResponseWriter, r *http.Request, a actor) error {
	if r.Method == "GET" {
		w.Header().Set("Content-Disposition", `attachment; filename="RSSparrow-library.json"`)
		return s.raw(w, r, `SELECT json_build_object('version',1,'preferences',u.preferences,'folders',u.folders,
 'feeds',(SELECT coalesce(json_agg(t),'[]') FROM (SELECT id,coalesce(nullif(url,$2),'') AS url,CASE WHEN url=$2 THEN 'instapaper' END source,title,alias,folders,priority,cleanup,muted,paused,adaptive FROM feeds WHERE owner=u.id)t),
 'articles',(SELECT coalesce(json_agg(t),'[]') FROM (SELECT id,feed,encode(uid,'hex') uid,title,url,content,published,is_read AS read,read_at AS readat,starred,archived,wake_at IS NOT NULL AS later,
 CASE WHEN isfinite(wake_at) THEN wake_at END AS wake,wake_unread AS wakeunread,
 (SELECT json_agg(json_build_object('full',full_text,'fraction',fraction)) FROM reader_positions WHERE article=a.id) positions,
 (SELECT json_agg(json_build_object('bucket',bucket,'seconds',seconds)) FROM reading_activity WHERE article=a.id AND owner=u.id) activity
 FROM articles a WHERE owner=u.id)t),
 'rules',coalesce((SELECT items FROM rule_sets WHERE owner=u.id),'[]'::jsonb),
 'searches',coalesce((SELECT items FROM saved_searches WHERE owner=u.id),'[]'::jsonb))
 FROM users u WHERE u.id=$1`, a.ID, instapaperSourceURL)
	}
	var data portableLibrary
	if decode(r, &data) != nil || data.Version != 1 || data.Feeds == nil || data.Articles == nil || len(data.Feeds) > 5000 || len(data.Rules) > 24 || len(data.Searches) > 24 {
		return invalid
	}
	ctx := r.Context()
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, "SET LOCAL rssparrow.importing='yes'"); e != nil {
		return e
	}
	var empty bool
	if e = tx.QueryRowContext(ctx, `SELECT NOT EXISTS(SELECT 1 FROM feeds WHERE owner=$1) AND NOT EXISTS(SELECT 1 FROM rule_sets WHERE owner=$1) AND NOT EXISTS(SELECT 1 FROM saved_searches WHERE owner=$1) FROM users WHERE id=$1 FOR UPDATE`, a.ID).Scan(&empty); e != nil {
		return e
	}
	if !empty {
		return problem{409, "empty_library_required"}
	}
	ids, articles := map[int64]int64{}, map[int64]int64{}
	for _, f := range data.Feeds {
		if f.ID <= 0 || ids[f.ID] != 0 || len(f.Title) > 1200 {
			return invalid
		}
		if f.Source == "instapaper" && f.URL == "" {
			id, e := instapaperSource(ctx, tx, a.ID)
			if e != nil {
				return e
			}
			ids[f.ID] = id
			continue
		}
		id, e := subscribe(ctx, tx, a.ID, f.URL, f.Alias, f.Folders)
		if e != nil {
			return invalid
		}
		ids[f.ID] = id
		if _, e = tx.ExecContext(ctx, "UPDATE feeds SET title=$2,priority=$3,cleanup=$4,muted=$5,paused=$6,adaptive=$7 WHERE id=$1", id, f.Title, f.Priority, f.Cleanup, f.Muted, f.Paused, f.Adaptive); e != nil {
			return invalid
		}
	}
	for _, v := range data.Articles {
		if v.ID <= 0 || articles[v.ID] != 0 || ids[v.Feed] == 0 || !uidPattern.MatchString(v.UID) || v.Published < 0 || v.Published > 253402300799 {
			return invalid
		}
		if _, err := feeds.Normalize(v.URL); v.URL != "" && err != nil {
			return invalid
		}
		// Earlier v1 exports carry timed reminders without the later flag.
		var wake any = v.Wake
		if v.Later && v.Wake == nil {
			if v.Archived || v.WakeUnread {
				return invalid
			}
			wake = undatedWake
		}
		var id int64
		e = tx.QueryRowContext(ctx, `INSERT INTO articles(owner,feed,uid,title,url,content,published,is_read,read_at,starred,archived,wake_at,wake_unread)
 VALUES($1,$2,decode($3,'hex'),$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) RETURNING id`, a.ID, ids[v.Feed], v.UID, v.Title, v.URL, v.Content, v.Published, v.Read, v.ReadAt, v.Starred, v.Archived, wake, v.WakeUnread).Scan(&id)
		if e != nil {
			return invalid
		}
		articles[v.ID] = id
		for _, p := range v.Positions {
			if p.Fraction < 0 || p.Fraction > 10000 {
				return invalid
			}
			if _, e = tx.ExecContext(ctx, "INSERT INTO reader_positions(article,full_text,fraction) VALUES($1,$2,$3)", id, p.Full, p.Fraction); e != nil {
				return invalid
			}
		}
		for _, b := range v.Activity {
			if _, e = tx.ExecContext(ctx, "INSERT INTO reading_activity(owner,article,bucket,seconds) VALUES($1,$2,$3,$4)", a.ID, id, b.Bucket, b.Seconds); e != nil {
				return invalid
			}
		}
	}
	remap := func(q string) string {
		return idReference.ReplaceAllStringFunc(q, func(v string) string {
			k, n, _ := strings.Cut(v, ":")
			id, _ := strconv.ParseInt(n, 10, 64)
			dest := ids[id]
			if k == "article_id" {
				dest = articles[id]
			}
			return k + ":" + strconv.FormatInt(dest, 10)
		})
	}
	// Accept v1 exports with retired fields, but never expand an old rule's scope.
	rules := make([]store.Rule, 0, len(data.Rules))
	paused := false
	for i := range data.Rules {
		old := data.Rules[i]
		v := &old.Rule
		if old.Seed != 0 || retiredFilter.MatchString(v.Query) || (old.Label != "" && !v.Alert && !v.Read && !v.Star && !v.Archive && !v.Exclude && v.Snooze == 0 && !v.External() && !v.Offline) {
			paused = paused || (v.Enabled && v.Stop)
			continue
		}
		if paused {
			v.Enabled = false
		}
		if v.External() || v.Offline {
			v.Enabled = false
			v.Mail = ""
			v.Summary = false
			v.Offline = false
			if !v.Alert && !v.Read && !v.Star && !v.Archive && !v.Exclude && v.Snooze == 0 {
				v.Alert = true
			}
		}
		if v.Feed != 0 {
			v.Feed = ids[v.Feed]
			if v.Feed == 0 {
				return invalid
			}
		}
		v.Query = remap(v.Query)
		var args []any
		if _, e = ruleFilter(*v, &args); e != nil {
			return invalid
		}
		rules = append(rules, *v)
	}
	searches := make([]savedSearch, 0, len(data.Searches))
	for i := range data.Searches {
		v := &data.Searches[i]
		if v.Mode != "" {
			if v.Mode == "semantic" {
				v.Mode = "hybrid"
			}
			searches = append(searches, *v)
			if !v.validSmart() {
				return invalid
			}
			continue
		}
		if retiredFilter.MatchString(v.Query) {
			continue
		}
		v.Query = remap(v.Query)
		searches = append(searches, *v)
		if _, e = searchWhere(v.Query, "UTC", func(any) string { return "$1" }); e != nil {
			return invalid
		}
	}
	if len(rules) > 0 {
		b, _ := json.Marshal(rules)
		if _, e = tx.ExecContext(ctx, "INSERT INTO rule_sets(owner,revision,items) VALUES($1,1,$2)", a.ID, string(b)); e != nil {
			return e
		}
	}
	if len(searches) > 0 {
		b, _ := json.Marshal(searches)
		if _, e = tx.ExecContext(ctx, "INSERT INTO saved_searches(owner,revision,items) VALUES($1,1,$2)", a.ID, string(b)); e != nil {
			return e
		}
	}
	if string(data.Preferences) != "{}" {
		var prefs preferences
		if json.Unmarshal(data.Preferences, &prefs) != nil || !prefs.valid() {
			return invalid
		}
		for _, list := range [][]int64{prefs.FullText, prefs.Excerpts} {
			for i, n := range list {
				list[i] = ids[n]
			}
		}
		remapFeedOrder(prefs.FeedOrder, ids)
		delete(prefs.Keys, "budgetView")
		delete(prefs.Keys, "labels")
		data.Preferences, _ = json.Marshal(prefs)
	}
	if _, e = tx.ExecContext(ctx, "UPDATE users SET folders=$1,preferences=$2,revision=revision+1 WHERE id=$3", pq.Array(append([]string{}, data.Folders...)), string(data.Preferences), a.ID); e != nil {
		return e
	}
	if r.URL.Query().Get("preview") == "1" {
		if e = tx.Rollback(); e != nil {
			return e
		}
		return ok(w)
	}
	if e = tx.Commit(); e != nil {
		return e
	}
	return ok(w)
}
