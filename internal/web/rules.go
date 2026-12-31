package web

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/eichhorn/rssparrow/internal/store"
)

var invalidRule = problem{422, "invalid_rule"}

func ruleFilter(rule store.Rule, args *[]any) (string, error) {
	pred, err := rule.Predicate(args)
	if err == store.ErrRule {
		return "", invalidRule
	}
	if err != nil {
		return "", badSearch
	}
	return pred, nil
}

func (s *Server) previewRule(w http.ResponseWriter, r *http.Request, a actor) error {
	var rule store.Rule
	if decode(r, &rule) != nil {
		return invalid
	}
	args := []any{a.ID}
	pred, err := ruleFilter(rule, &args)
	if err != nil {
		return err
	}
	return s.raw(w, r, `SELECT json_build_object('total',coalesce(max(n),0),'items',coalesce(json_agg(json_build_object('title',title,'source',source) ORDER BY id DESC),'[]')) FROM (
 SELECT a.id,a.title,coalesce(nullif(f.alias,''),f.title) source,count(*) OVER() n
 FROM articles a JOIN feeds f ON a.feed=f.id WHERE a.owner=$1 AND `+pred+` ORDER BY a.id DESC LIMIT 8) sample`, args...)
}

func (s *Server) alerts(w http.ResponseWriter, r *http.Request, a actor) error {
	if r.Method == "POST" {
		var p struct{ Through int64 }
		if decode(r, &p) != nil || p.Through <= 0 {
			return invalid
		}
		if _, err := s.db.ExecContext(r.Context(), "UPDATE rule_events SET seen=true WHERE owner=$1 AND alert AND NOT seen AND id<=$2", a.ID, p.Through); err != nil {
			return err
		}
	}
	return s.raw(w, r, `SELECT json_build_object('count',count(*),'latest',coalesce(max(id),0)) FROM rule_events WHERE owner=$1 AND alert AND NOT seen`, a.ID)
}

func (s *Server) rules(w http.ResponseWriter, r *http.Request, a actor) error {
	if r.Method != "PUT" {
		return s.raw(w, r, `SELECT json_build_object('revision',coalesce(rs.revision,0),'items',coalesce(rs.items,'[]'::jsonb),
 'history',coalesce((SELECT json_agg(ev ORDER BY ev.id DESC) FROM (
 SELECT e.id,e.name,e.article,e.mark_read AS read,e.star,e.archive,e.snooze,e.alert,e.seen,extract(epoch from e.occurred)::bigint AS stamp,
 a.title,coalesce(nullif(f.alias,''),f.title) source FROM rule_events e JOIN articles a ON a.id=e.article AND a.owner=e.owner JOIN feeds f ON f.id=a.feed
 WHERE e.owner=$1 ORDER BY e.id DESC LIMIT 500) ev),'[]'::json))
 FROM users u LEFT JOIN rule_sets rs ON rs.owner=u.id WHERE u.id=$1`, a.ID)
	}
	var list struct {
		Revision int64
		Items    []store.Rule
	}
	if decode(r, &list) != nil || list.Items == nil || len(list.Items) > 24 || list.Revision < 0 {
		return invalidRule
	}
	names := map[string]bool{}
	for i := range list.Items {
		v := &list.Items[i]
		v.Name = strings.TrimSpace(v.Name)
		if v.Mail != "" && !addressOK(v.Mail) {
			return invalidRule
		}
		v.Query = strings.TrimSpace(v.Query)
		key := strings.ToLower(v.Name)
		if key == "" || names[key] || len(v.Name) > 160 || strings.ContainsRune(v.Name, 0) || (!v.External() && !v.Offline && !v.Read && !v.Star && !v.Alert && !v.Archive && !v.Exclude && v.Snooze == 0) {
			return invalidRule
		}
		names[key] = true
		var args []any
		if _, err := ruleFilter(*v, &args); err != nil {
			return err
		}
	}
	data, err := json.Marshal(list.Items)
	if err != nil {
		return err
	}
	var res sql.Result
	if list.Revision == 0 {
		res, err = s.db.ExecContext(r.Context(), "INSERT INTO rule_sets(owner,revision,items) VALUES($1,1,$2) ON CONFLICT DO NOTHING", a.ID, string(data))
	} else {
		res, err = s.db.ExecContext(r.Context(), "UPDATE rule_sets SET revision=revision+1,items=$3 WHERE owner=$1 AND revision=$2", a.ID, list.Revision, string(data))
	}
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return problem{409, "stale_rules"}
	}
	return ok(w)
}
