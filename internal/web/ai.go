package web

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/eichhorn/rssparrow/internal/ai"
)

type aiSettings struct {
	Audience  string      `json:"audience"`
	Focus     string      `json:"focus"`
	Enabled   bool        `json:"enabled"`
	LocalOnly bool        `json:"localOnly"`
	BYOK      bool        `json:"byok"`
	Limit     int         `json:"limit"`
	Own       bool        `json:"own"`
	Language  string      `json:"language"`
	Style     string      `json:"style"`
	Exclude   []int64     `json:"exclude"`
	Provider  ai.Provider `json:"provider"`
}
type aiState struct {
	Policy, Prefs          aiSettings
	GlobalKey, PersonalKey []byte
	GlobalRev, PersonalRev int64
}

var languages38 = map[string]string{"de": "German", "en": "English", "fr": "French", "es": "Spanish", "it": "Italian", "nl": "Dutch"}

func (s *Server) aiState(ctx context.Context, id int64) (aiState, error) {
	var v aiState
	v.Policy = aiSettings{Limit: 100, Provider: ai.Provider{Kind: "openai", Base: ai.OpenAI}}
	v.Prefs = aiSettings{Style: "short", Language: "de", Provider: ai.Provider{Kind: "openai", Base: ai.OpenAI}}
	var admin, user []byte
	e := s.db.QueryRowContext(ctx, `SELECT p.config,p.credential,p.revision,coalesce(u.config,'{}'),u.credential,coalesce(u.revision,0)
 FROM ai_policy p LEFT JOIN ai_preferences u ON u.owner=$1 WHERE p.id=1`, id).Scan(&admin, &v.GlobalKey, &v.GlobalRev, &user, &v.PersonalKey, &v.PersonalRev)
	if e == nil {
		e = json.Unmarshal(admin, &v.Policy)
	}
	if e == nil {
		e = json.Unmarshal(user, &v.Prefs)
	}
	return v, e
}
func (v aiState) stamp() string { return fmt.Sprintf("%d-%d", v.GlobalRev, v.PersonalRev) }
func (v aiState) active() bool {
	return v.Policy.Enabled && v.Prefs.Enabled && (!v.Prefs.Own || v.allowOwn())
}
func (v aiState) allowOwn() bool { return v.Policy.Enabled && v.Policy.BYOK && !v.Policy.LocalOnly }
func (v aiState) selected() (ai.Provider, []byte) {
	if v.Prefs.Own {
		return v.Prefs.Provider, v.PersonalKey
	}
	return v.Policy.Provider, v.GlobalKey
}
func aiLabel(owner int64, personal bool, p ai.Provider) string {
	if !personal {
		owner = 0
	}
	return fmt.Sprintf("ai/%d/%s/%s", owner, p.Kind, p.Base)
}
func fileKey38(p ai.Provider) bool {
	return os.Getenv("RSSPARROW_AI_KEY_FILE") != "" && p.Base == strings.TrimRight(os.Getenv("RSSPARROW_AI_KEY_URL"), "/")
}
func aiClient(owner int64, personal bool, p ai.Provider, box []byte) (ai.Client, error) {
	c := ai.Client{Provider: p}
	if !personal && fileKey38(p) {
		data, e := os.ReadFile(os.Getenv("RSSPARROW_AI_KEY_FILE"))
		if e != nil {
			return c, invalid
		}
		c.Key = strings.TrimSpace(string(data))
	} else if len(box) > 0 {
		if readShare(aiLabel(owner, personal, p), box, &c.Key) != nil {
			return c, invalid
		}
	}
	if (p.Kind == "openai" || personal) && c.Key == "" {
		return c, invalid
	}
	return c, nil
}
func (s *Server) aiConfig(w http.ResponseWriter, r *http.Request, a actor) error {
	admin := strings.Contains(r.Pattern, " /api/v1/admin/")
	if admin && a.Role != "Admin" {
		return problem{403, "admin_required"}
	}
	ctx := r.Context()
	v, e := s.aiState(ctx, a.ID)
	if e != nil {
		return e
	}
	cfg, box := v.Prefs, v.PersonalKey
	if admin {
		cfg, box = v.Policy, v.GlobalKey
	}
	if r.Method == "GET" || r.Method == "HEAD" {
		var calls, unpriced int
		var tokens int64
		var cost float64
		e = s.db.QueryRowContext(ctx, `SELECT coalesce(sum(calls),0),coalesce(sum(tokens),0),coalesce(sum(cost),0),coalesce(sum(unpriced),0) FROM ai_usage WHERE month=date_trunc('month',now() AT TIME ZONE 'UTC')::date AND ($2 OR owner=$1)`, a.ID, admin).Scan(&calls, &tokens, &cost, &unpriced)
		if e != nil {
			return e
		}
		data := map[string]any{"settings": cfg, "revision": v.stamp(), "saved": len(box) > 0, "calls": calls, "tokens": tokens, "cost": cost, "unpriced": unpriced, "limit": v.Policy.Limit, "available": v.Policy.Enabled, "allowOwn": v.allowOwn(), "active": v.active()}
		if admin {
			data["localURL"] = ai.LocalURL()
			data["fileURL"] = os.Getenv("RSSPARROW_AI_KEY_URL")
			data["file"] = fileKey38(cfg.Provider)
		} else {
			p, _ := v.selected()
			if v.active() {
				data["target"] = p
				data["local"] = p.Local()
			}
			if v.Policy.Enabled {
				data["shared"] = v.Policy.Provider
			}
		}
		return jsonOut(w, data)
	}
	if r.Method == "DELETE" && !admin {
		_, e = s.db.ExecContext(ctx, "DELETE FROM ai_cache WHERE owner=$1", a.ID)
		if e != nil {
			return e
		}
		return ok(w)
	}
	var in struct {
		Settings      aiSettings
		Revision, Key string
		Clear         bool
	}
	if decode(r, &in) != nil || len(in.Key) > 4096 || strings.ContainsAny(in.Key, "\r\n") {
		return invalid
	}
	if in.Revision != v.stamp() {
		return problem{409, "settings_changed"}
	}
	next := in.Settings
	p := next.Provider
	probe := r.Method == "POST"
	if admin {
		if next.Limit < 1 || next.Limit > 100000 {
			return invalid
		}
		if next.LocalOnly {
			next.BYOK = false
		}
		next = aiSettings{Provider: p, Limit: next.Limit, LocalOnly: next.LocalOnly, BYOK: next.BYOK, Enabled: next.Enabled}
	} else {
		if (next.Own || probe) && !v.allowOwn() {
			return problem{403, "personal_provider_disabled"}
		}
		if !validProfile(next) || languages38[next.Language] == "" || !ai.ValidAction(next.Style) || next.Style == "ask" || next.Style == "translate" || len(next.Exclude) > 5000 {
			return invalid
		}
		if !next.Own {
			p = cfg.Provider
			in.Key = ""
		}
		next = aiSettings{Audience: next.Audience, Focus: next.Focus, Provider: p, Enabled: next.Enabled, Own: next.Own, Language: next.Language, Style: next.Style, Exclude: next.Exclude}
	}
	if p.Kind != cfg.Provider.Kind || p.Base != cfg.Provider.Base || in.Clear {
		box = nil
	}
	if in.Key != "" && !(admin && fileKey38(p)) {
		box, e = sealShare(aiLabel(a.ID, !admin, p), strings.TrimSpace(in.Key))
		if e != nil {
			return e
		}
	}
	if admin || next.Own || probe {
		if p.Validate(!admin, admin && next.LocalOnly) != nil {
			return invalid
		}
		if probe || next.Enabled {
			c, e := aiClient(a.ID, !admin, p, box)
			if e != nil {
				return e
			}
			if probe {
				if !admin && !next.Own {
					return invalid
				}
				names, e := c.Models(ctx)
				if e != nil {
					return problem{502, "model_list_failed"}
				}
				return jsonOut(w, map[string]any{"models": names})
			}
			if strings.TrimSpace(p.Model) == "" && strings.TrimSpace(p.Embedding) == "" {
				return invalid
			}
		}
	}
	b, e := json.Marshal(next)
	if e != nil {
		return e
	}
	var result sql.Result
	if admin {
		result, e = s.db.ExecContext(ctx, "UPDATE ai_policy SET config=$1,credential=$2,revision=revision+1 WHERE id=1 AND revision=$3", string(b), box, v.GlobalRev)
	} else {
		result, e = s.db.ExecContext(ctx, `INSERT INTO ai_preferences(owner,config,credential) VALUES($1,$2,$3)
 ON CONFLICT(owner) DO UPDATE SET config=excluded.config,credential=excluded.credential,revision=ai_preferences.revision+1 WHERE ai_preferences.revision=$4`, a.ID, string(b), box, v.PersonalRev)
	}
	if e != nil {
		return e
	}
	if n, _ := result.RowsAffected(); n != 1 {
		return problem{409, "settings_changed"}
	}
	return ok(w)
}

var generating38 sync.Map

func (s *Server) aiArticle(w http.ResponseWriter, r *http.Request, a actor) error {
	ctx := r.Context()
	id := resourceID(r)
	var in articleInput
	if decode(r, &in) != nil || !ai.ValidAction(in.Action) || len(in.Full) > 256000 || len(in.Question) > 1000 || in.Action == "ask" && strings.TrimSpace(in.Question) == "" {
		return invalid
	}
	if in.Action != "ask" {
		in.Question = ""
	}
	return s.articleAnswer(ctx, a, id, in, func(out any) error { return jsonOut(w, out) })
}

type articleInput struct{ Action, Question, Revision, Full string }

func (s *Server) articleAnswer(ctx context.Context, a actor, id int64, in articleInput, report func(any) error) error {
	v, e := s.aiState(ctx, a.ID)
	if e != nil {
		return e
	}
	if !v.active() {
		return problem{403, "ai_disabled"}
	}
	if in.Revision != v.stamp() {
		return problem{409, "settings_changed"}
	}
	var title, body string
	var feed, edition int64
	e = s.db.QueryRowContext(ctx, `SELECT a.title,a.content,a.feed,a.edition FROM visible_articles a JOIN feeds f ON f.id=a.feed WHERE a.owner=$1 AND a.id=$2 AND a.access_state<>'premium' AND f.access_mode<>'subscriber'`, a.ID, id).Scan(&title, &body, &feed, &edition)
	if e != nil {
		return e
	}
	for _, f := range v.Prefs.Exclude {
		if feed == f {
			return problem{403, "feed_excluded"}
		}
	}
	if in.Full != "" {
		body = in.Full
	}
	if strings.TrimSpace(body) == "" {
		return invalid
	}
	text := []rune(body)
	shortened := len(text) > 24000
	if shortened {
		body = string(text[:24000])
	}
	p, _ := v.selected()
	if p.Validate(v.Prefs.Own, v.Policy.LocalOnly) != nil {
		return invalid
	}
	key, _ := json.Marshal([]any{"v1", in.Revision, id, edition, in.Action, in.Question, title, body})
	digest := deviceHash(string(key))
	answer, cached, e := s.infer(ctx, a.ID, v, id, digest, true, in.Action, languages38[v.Prefs.Language], title, body, in.Question)
	if e != nil {
		return e
	}
	return report(map[string]any{"answer": answer, "cached": cached, "shortened": shortened})
}

func (s *Server) infer(ctx context.Context, owner int64, v aiState, id int64, digest []byte, cache bool, action, language, title, body, question string) (ai.Answer, bool, error) {
	p, box := v.selected()
	if strings.TrimSpace(p.Model) == "" {
		return ai.Answer{}, false, problem{409, "text_model_required"}
	}
	if _, busy := generating38.LoadOrStore(owner, true); busy {
		return ai.Answer{}, false, problem{409, "busy"}
	}
	defer generating38.Delete(owner)
	var answer ai.Answer
	var raw []byte
	var e error
	err := sql.ErrNoRows
	if cache {
		err = s.db.QueryRowContext(ctx, "SELECT answer FROM ai_cache WHERE owner=$1 AND signature=$2 AND created>now()-interval '7 days'", owner, digest).Scan(&raw)
	}
	cached := err == nil
	if cached {
		if e = json.Unmarshal(raw, &answer); e != nil {
			return ai.Answer{}, false, e
		}
	} else {
		if err != sql.ErrNoRows {
			return ai.Answer{}, false, err
		}
		client, e := aiClient(owner, v.Prefs.Own, p, box)
		if e != nil {
			return ai.Answer{}, false, e
		}
		month := time.Now().UTC().Format("2006-01") + "-01"
		var calls int
		e = s.db.QueryRowContext(ctx, `INSERT INTO ai_usage(owner,month,calls) VALUES($1,$2,1) ON CONFLICT(owner,month) DO UPDATE SET calls=ai_usage.calls+1 WHERE ai_usage.calls<$3 RETURNING calls`, owner, month, v.Policy.Limit).Scan(&calls)
		if e == sql.ErrNoRows {
			return ai.Answer{}, false, problem{429, "monthly_limit"}
		}
		if e != nil {
			return ai.Answer{}, false, e
		}
		answer, e = client.Generate(ctx, action, language, title, body, question, profilePrompt(v.Prefs, action))
		saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 4*time.Second)
		defer cancel()
		if e != nil {
			_, _ = s.db.ExecContext(saveCtx, "UPDATE ai_usage SET unpriced=unpriced+1 WHERE owner=$1 AND month=$2", owner, month)
			return ai.Answer{}, false, problem{502, "provider_failed"}
		}
		cost := (float64(answer.Input)*p.Input + float64(answer.Output)*p.Output) / 1000000
		unpriced := 0
		if answer.Input+answer.Output == 0 || p.Input == 0 && p.Output == 0 {
			unpriced = 1
		}
		_, e = s.db.ExecContext(saveCtx, "UPDATE ai_usage SET tokens=tokens+$3,cost=cost+$4,unpriced=unpriced+$5 WHERE owner=$1 AND month=$2", owner, month, answer.Input+answer.Output, cost, unpriced)
		if e != nil {
			return ai.Answer{}, false, e
		}
		if !cache {
			return answer, false, nil
		}
		raw, e = json.Marshal(answer)
		if e != nil {
			return ai.Answer{}, false, e
		}
		_, e = s.db.ExecContext(saveCtx, `INSERT INTO ai_cache(owner,article,signature,answer) VALUES($1,$2,$3,$4)
 ON CONFLICT(owner,signature) DO UPDATE SET created=now(),answer=excluded.answer`, owner, id, digest, string(raw))
		if e != nil {
			return ai.Answer{}, false, e
		}
	}
	return answer, cached, nil
}

var audiences63 = map[string]string{"": "", "simple": "Explain unfamiliar terms in everyday language.", "expert": "Use precise technical terminology and retain relevant implementation details."}
var focuses63 = map[string]string{"": "", "practical": "Emphasize practical consequences and explicitly supported next steps.", "security": "Highlight reported risks, affected versions and mitigations only where stated.", "evidence": "Emphasize evidence, numerical results and limitations."}

func validProfile(c aiSettings) bool {
	_, a := audiences63[c.Audience]
	_, b := focuses63[c.Focus]
	return a && b
}
func profilePrompt(c aiSettings, action string) string {
	if action == "translate" || !validProfile(c) {
		return ""
	}
	return strings.TrimSpace(audiences63[c.Audience] + " " + focuses63[c.Focus])
}
