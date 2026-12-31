package web

import (
	"database/sql"
	"encoding/json"
	"github.com/eichhorn/rssparrow/internal/search"
	"net/http"
	"strconv"
	"strings"
)

var badSearch = problem{422, "invalid_search"}

func searchWhere(q, zone string, bind func(any) string) (string, error) {
	pred, err := search.Where(q, zone, bind)
	if err != nil {
		return "", badSearch
	}
	return pred, nil
}

type savedSearch struct {
	Mode    string  `json:"mode,omitempty"`
	Minimum float64 `json:"minimum,omitempty"`
	Natural bool    `json:"natural,omitempty"`
	Name    string  `json:"name"`
	Query   string  `json:"query"`
	Icon    string  `json:"icon"`
}

func (s savedSearch) validSmart() bool {
	return (s.Mode == "hybrid" || s.Mode == "semantic") && s.Minimum >= 0 && s.Minimum <= 1 && strings.TrimSpace(s.Query) != "" && len(s.Query) <= 600 && !strings.ContainsRune(s.Query, 0)
}

type searchList struct {
	Revision int64         `json:"revision"`
	Items    []savedSearch `json:"items"`
}

func excludeMuted(q string) bool {
	// Scoped saved views start with the source followed by a grouped query.
	field, _, _ := strings.Cut(strings.ToLower(q), " ")
	return !strings.HasPrefix(field, "article_id:") && !strings.HasPrefix(field, "feed_id:") && field != "is:starred" && field != "is:later" && field != "is:snoozed"
}

func (s *Server) searches(w http.ResponseWriter, r *http.Request, a actor) error {
	var list searchList
	ctx := r.Context()
	var raw []byte
	if r.Method == "PUT" {
		if decode(r, &list) != nil || list.Items == nil || len(list.Items) > 24 || list.Revision < 0 {
			return invalid
		}
	} else {
		err := s.db.QueryRowContext(ctx, `SELECT coalesce(max(revision),0),coalesce((jsonb_agg(items)->0),'[]'::jsonb) FROM saved_searches WHERE owner=$1`, a.ID).Scan(&list.Revision, &raw)
		if err != nil {
			return err
		}
		if err = json.Unmarshal(raw, &list.Items); err != nil {
			return err
		}
	}
	args := []any{a.ID}
	bind := func(v any) string { args = append(args, v); return "$" + strconv.Itoa(len(args)) }
	var counts []string
	seen := map[string]bool{}
	for i, item := range list.Items {
		name := strings.TrimSpace(item.Name)
		if name == "" || len(name) > 160 || len(item.Icon) > 32 || seen[strings.ToLower(name)] || strings.ContainsRune(name+item.Icon, 0) {
			return invalid
		}
		list.Items[i].Name = name
		seen[strings.ToLower(name)] = true
		if item.Mode != "" {
			list.Items[i].Mode = "hybrid"
			if !item.validSmart() {
				return invalid
			}
			// Opening a saved smart query must never issue a provider call on refresh.
			counts = append(counts, "count(*) FILTER (WHERE false)")
			continue
		}
		pred, err := searchWhere(strings.TrimSpace(item.Query), r.URL.Query().Get("zone"), bind)
		if err != nil {
			return err
		}
		if excludeMuted(strings.TrimSpace(item.Query)) {
			pred = "NOT f.muted AND " + pred
		}
		counts = append(counts, "count(*) FILTER (WHERE "+pred+")")
	}
	if r.Method == "PUT" {
		payload, err := json.Marshal(list.Items)
		if err != nil {
			return err
		}
		var res sql.Result
		if list.Revision == 0 {
			res, err = s.db.ExecContext(ctx, "INSERT INTO saved_searches(owner,revision,items) VALUES($1,1,$2) ON CONFLICT DO NOTHING", a.ID, string(payload))
		} else {
			res, err = s.db.ExecContext(ctx, "UPDATE saved_searches SET revision=revision+1,items=$3 WHERE owner=$1 AND revision=$2", a.ID, list.Revision, string(payload))
		}
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return problem{409, "stale_searches"}
		}
		return ok(w)
	}
	unread := []byte("[]")
	if len(counts) > 0 {
		err := s.db.QueryRowContext(ctx, "SELECT json_build_array("+strings.Join(counts, ",")+") FROM visible_articles a JOIN feeds f ON f.id=a.feed WHERE a.owner=$1 AND NOT a.is_read", args...).Scan(&unread)
		if err != nil {
			return err
		}
	}
	return jsonOut(w, map[string]any{"revision": list.Revision, "items": list.Items, "unread": json.RawMessage(unread)})
}
