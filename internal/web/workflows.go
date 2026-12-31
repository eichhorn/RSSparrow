package web

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/eichhorn/rssparrow/internal/store"
)

func (s *Server) runRule(w http.ResponseWriter, r *http.Request, a actor) error {
	var in struct {
		Revision int64
		Name     string
	}
	if decode(r, &in) != nil || in.Name == "" {
		return invalid
	}
	ctx := r.Context()
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var raw []byte
	e = tx.QueryRowContext(ctx, "SELECT items FROM rule_sets WHERE owner=$1 AND revision=$2 FOR UPDATE", a.ID, in.Revision).Scan(&raw)
	if e == sql.ErrNoRows {
		return problem{409, "stale_rules"}
	}
	if e != nil {
		return e
	}
	var rules []store.Rule
	if e = json.Unmarshal(raw, &rules); e != nil {
		return e
	}
	for _, v := range rules {
		if v.Name != in.Name || !v.Enabled {
			continue
		}
		n, e := store.RunSaved(ctx, tx, a.ID, v)
		if e != nil {
			return e
		}
		if e = tx.Commit(); e != nil {
			return e
		}
		return jsonOut(w, map[string]int{"count": n})
	}
	return invalidRule
}

func (s *Server) tasks(w http.ResponseWriter, r *http.Request, a actor) error {
	if r.Method == "POST" {
		result, e := s.db.ExecContext(r.Context(), `UPDATE workflow_tasks t SET status='queued',due=now()
 FROM workflow_runs w WHERE w.id=t.run AND w.owner=$1 AND t.id=$2 AND t.status IN ('failed','unknown','limited','expired','rejected')`, a.ID, resourceID(r))
		if e != nil {
			return e
		}
		if n, _ := result.RowsAffected(); n != 1 {
			return problem{409, "not_retryable"}
		}
		return ok(w)
	}
	return s.raw(w, r, `SELECT coalesce(json_agg(t),'[]') FROM (
 SELECT j.id,j.kind,j.attempts,j.status,w.name,w.article,left(a.title,180) title,extract(epoch FROM w.created)::bigint stamp
 FROM workflow_runs w JOIN workflow_tasks j ON j.run=w.id JOIN articles a ON a.id=w.article
 WHERE w.owner=$1 ORDER BY j.id DESC LIMIT 200)t`, a.ID)
}

type workflowJob struct {
	id, owner, article, edition int64
	attempts                    int
	kind, title, url            string
	rule                        store.Rule
}

func ScheduleWorkflows(ctx context.Context, db *sql.DB, origin string) {
	s := Server{db: db, origin: origin}
	t := time.NewTicker(4 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		for i := 0; i < 32; i++ {
			if e := store.ResumeRules(ctx, db); e != nil {
				if e != sql.ErrNoRows && ctx.Err() == nil {
					log.Print("workflow evaluation failed")
				}
				break
			}
		}
		for i := 0; i < 12; i++ {
			if e := s.workOne(ctx); e != nil {
				if e != sql.ErrNoRows && ctx.Err() == nil {
					log.Print("workflow dispatch failed")
				}
				break
			}
		}
	}
}

func (s *Server) workOne(ctx context.Context) error {
	var j workflowJob
	var raw, list []byte
	var previous string
	err := s.db.QueryRowContext(ctx, `WITH pick AS (
 SELECT id,status FROM workflow_tasks WHERE status IN ('queued','running') AND due<=now() ORDER BY due,id LIMIT 1 FOR UPDATE SKIP LOCKED)
 UPDATE workflow_tasks t SET status='running',due=now()+interval '5 minutes',attempts=t.attempts+1
 FROM pick p,workflow_runs w JOIN articles a ON a.id=w.article AND a.owner=w.owner JOIN users u ON u.id=w.owner
 LEFT JOIN rule_sets rs ON rs.owner=w.owner AND u.enabled AND a.edition=w.edition
 WHERE t.id=p.id AND t.run=w.id
 RETURNING t.id,t.kind,t.attempts,w.owner,w.article,w.edition,w.definition,rs.items,a.title,a.url,p.status`).Scan(&j.id, &j.kind, &j.attempts, &j.owner, &j.article, &j.edition, &raw, &list, &j.title, &j.url, &previous)
	if err != nil {
		return err
	}
	status := "cancelled"
	var rules []store.Rule
	if previous == "running" {
		status = "unknown"
	} else if json.Unmarshal(list, &rules) == nil {
		for _, v := range rules {
			if v.Enabled && bytes.Equal(v.Fingerprint(), raw) {
				j.rule = v
				jobCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
				status = s.executeWorkflow(jobCtx, j)
				cancel()
				break
			}
		}
	}
	if status == "limited" && j.attempts < 4 {
		status = "queued"
	}
	_, err = s.db.ExecContext(ctx, "UPDATE workflow_tasks SET status=$2,due=now()+interval '1 minute'*attempts*attempts WHERE id=$1 AND status='running' AND attempts=$3", j.id, status, j.attempts)
	return err
}

func (s *Server) executeWorkflow(ctx context.Context, j workflowJob) string {
	a := actor{ID: j.owner}
	if j.kind == "summary" {
		v, e := s.aiState(ctx, j.owner)
		if e != nil {
			return "failed"
		}
		e = s.articleAnswer(ctx, a, j.article, articleInput{Action: "short", Revision: v.stamp()}, func(any) error { return nil })
		if e == nil {
			return "accepted"
		}
		if e == (problem{409, "busy"}) {
			return "limited"
		}
		return "failed"
	}
	if !strings.HasPrefix(j.url, "https://") && !strings.HasPrefix(j.url, "http://") {
		return "failed"
	}
	body := j.title + "\n" + j.url
	switch j.kind {
	case "mail":
		m, _, e := s.mailSettings(ctx)
		if e != nil || !m.Enabled || !m.valid() || !addressOK(j.rule.Mail) {
			return "failed"
		}
		if e = s.mailAllowance(ctx, j.owner); e != nil {
			return "limited"
		}
		if e = m.submit(ctx, &envelope{To: j.rule.Mail, Subject: "RSSparrow · " + strings.Join(strings.Fields(string([]rune(j.title)[:min(100, len([]rune(j.title)))])), " "), Body: body}, nil); e != nil {
			return "unknown"
		}
		return "accepted"
	}
	return "failed"
}
