package web

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

type noticePlan struct {
	Rules   string `json:"rules"`
	Health  string `json:"health"`
	Briefs  string `json:"briefs,omitempty"` // Accept previous clients during an upgrade.
	Zone    string `json:"zone"`
	Quiet   bool   `json:"quiet"`
	Start   string `json:"start"`
	End     string `json:"end"`
	Clock   string `json:"clock"`
	Weekday int    `json:"weekday"`
}

func (p noticePlan) valid() bool {
	if p.Weekday < 1 || p.Weekday > 7 || p.Quiet && p.Start == p.End || p.Zone == "" || p.Zone == "Local" || len(p.Zone) > 80 || strings.ContainsAny(p.Zone, "\x00.") {
		return false
	}
	if _, err := time.LoadLocation(p.Zone); err != nil {
		return false
	}
	for _, clock := range []string{p.Start, p.End, p.Clock} {
		if _, err := time.Parse("15:04", clock); err != nil || len(clock) != 5 {
			return false
		}
	}
	for _, mode := range []string{p.Rules, p.Health} {
		switch mode {
		case "instant", "daily", "weekly", "inbox":
		default:
			return false
		}
	}
	return true
}

func (s *Server) schedule(w http.ResponseWriter, r *http.Request, a actor) error {
	ctx := r.Context()
	if r.Method == "PUT" {
		var in struct {
			Revision int64
			Config   noticePlan
		}
		if decode(r, &in) != nil || in.Revision < 0 || !in.Config.valid() {
			return invalid
		}
		tx, e := s.db.BeginTx(ctx, nil)
		if e != nil {
			return e
		}
		defer tx.Rollback()
		var valid bool
		if e = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT FROM pg_timezone_names WHERE name=$1)", in.Config.Zone).Scan(&valid); e != nil {
			return e
		}
		if !valid {
			return invalid
		}
		// Historical schemas may still have the briefing trigger during an upgrade.
		in.Config.Briefs = "inbox"
		raw, _ := json.Marshal(in.Config)
		var rev int64
		if in.Revision == 0 {
			e = tx.QueryRowContext(ctx, "INSERT INTO notice_preferences VALUES($1,1,$2) ON CONFLICT DO NOTHING RETURNING revision", a.ID, string(raw)).Scan(&rev)
		} else {
			e = tx.QueryRowContext(ctx, "UPDATE notice_preferences SET revision=revision+1,config=$2 WHERE owner=$1 AND revision=$3 RETURNING revision", a.ID, string(raw), in.Revision).Scan(&rev)
		}
		if e == sql.ErrNoRows {
			return problem{409, "stale_schedule"}
		}
		if e != nil {
			return e
		}
		// Replan outstanding batches only. Never resurrect a dismissed or delivered notice.
		_, e = tx.ExecContext(ctx, `WITH pending AS (
 SELECT id, $2::jsonb->>(CASE kind WHEN 'rule' THEN 'rules' ELSE 'health' END) AS mode
 FROM notices n WHERE owner=$1 AND kind<>'brief' AND NOT seen AND (release_at>now() OR EXISTS(SELECT FROM push_queue q WHERE q.notice=n.id))
 ), changed AS (
 UPDATE notices n SET cadence=p.mode, release_at=notice_slot($2::jsonb,p.mode,now())
 FROM pending p WHERE n.id=p.id RETURNING n.id,n.release_at)
 DELETE FROM push_queue WHERE notice IN (SELECT id FROM changed WHERE release_at IS NULL)`, a.ID, string(raw))
		if e != nil {
			return e
		}
		if e = tx.Commit(); e != nil {
			return e
		}
	}
	return s.raw(w, r, `SELECT json_build_object('revision',coalesce(revision,0),'config',config-'briefs',
 'daily',extract(epoch FROM notice_slot(config,'daily',now()))::bigint,
 'weekly',extract(epoch FROM notice_slot(config,'weekly',now()))::bigint,
 'resume',extract(epoch FROM nullif(notice_allowed_at(config,now()),now()))::bigint)
 FROM (SELECT $1::bigint owner) account LEFT JOIN notice_preferences USING(owner)`, a.ID)
}

// A digest is a view of the original notices, never a copy of private article data.
func (s *Server) digests(w http.ResponseWriter, r *http.Request, a actor) error {
	return s.raw(w, r, `SELECT coalesce(json_agg(t),'[]') FROM (
 SELECT extract(epoch FROM release_at)::bigint slot,release_at>now() pending,
 count(*) total,count(*) FILTER(WHERE NOT seen) unread,
 count(*) FILTER(WHERE kind='rule') rules,count(*) FILTER(WHERE kind IN ('up','down')) health
 FROM notices WHERE owner=$1 AND kind<>'brief' AND cadence IN ('daily','weekly') AND release_at IS NOT NULL
 GROUP BY release_at HAVING release_at<=now() OR bool_or(NOT seen)
 ORDER BY release_at DESC LIMIT 40)t`, a.ID)
}
