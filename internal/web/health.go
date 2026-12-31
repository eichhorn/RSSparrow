package web

import (
	"database/sql"
	"errors"
	"net/http"
	"net/url"
	"strconv"

	"github.com/eichhorn/rssparrow/internal/feeds"
)

func (s *Server) healthOverview(w http.ResponseWriter, r *http.Request, a actor) error {
	return s.raw(w, r, `SELECT coalesce(json_object_agg(t.id,t),'{}') FROM (
 SELECT d.id,d.state,d.latency,m.uptime,m.avg_ms
 FROM feed_diagnostics d JOIN feed_subscriptions f ON f.id=d.id CROSS JOIN LATERAL (
 SELECT round(100.0*sum(successes)/sum(attempts),1) uptime,round(sum(elapsed)/sum(attempts)) avg_ms
 FROM feed_hours WHERE feed=d.id AND bucket>=date_trunc('hour',now(),'UTC')-interval '167 hours') m
 WHERE d.owner=$1)t`, a.ID)
}

func (s *Server) feedHealth(w http.ResponseWriter, r *http.Request, a actor) error {
	ctx := r.Context()
	id := resourceID(r)
	w.Header().Set("Cache-Control", "no-store")
	if r.Method == "PUT" {
		var cfg struct{ Paused, Adaptive, Alerts *bool }
		if decode(r, &cfg) != nil || cfg.Paused == nil && cfg.Adaptive == nil && cfg.Alerts == nil {
			return invalid
		}
		return s.raw(w, r, `UPDATE feed_subscriptions SET paused=coalesce($3,paused),adaptive=coalesce($4,adaptive),
 health_alerts=coalesce($5,health_alerts),
 generation=generation+CASE WHEN $3 IS DISTINCT FROM paused AND $3 IS NOT NULL THEN 1 ELSE 0 END,
 lease=CASE WHEN $3 IS NULL OR $3=paused THEN lease END,
 due=CASE WHEN $3=false AND paused THEN now() WHEN $4=false AND adaptive AND failures=0 THEN least(due,now()+make_interval(secs=>(SELECT poll_seconds FROM settings WHERE id=1))) ELSE due END
 WHERE owner=$1 AND id=$2 RETURNING json_build_object('ok',true)`, a.ID, id, cfg.Paused, cfg.Adaptive, cfg.Alerts)
	}
	if r.Method == "POST" {
		var raw string
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			return problem{429, "feed_busy"}
		}
		err := s.db.QueryRowContext(ctx, `UPDATE feed_subscriptions SET diagnosis_at=now() WHERE owner=$1 AND id=$2 AND (diagnosis_at IS NULL OR diagnosis_at<now()-interval '10 seconds') RETURNING url`, a.ID, id).Scan(&raw)
		if errors.Is(err, sql.ErrNoRows) {
			if e := s.db.QueryRowContext(ctx, "SELECT url FROM feed_subscriptions WHERE owner=$1 AND id=$2", a.ID, id).Scan(&raw); e != nil {
				return e
			}
			return problem{429, "health_cooldown"}
		}
		if err != nil {
			return err
		}
		if r.URL.Query().Get("repair") == "1" {
			root, err := url.Parse(raw)
			if err != nil {
				return invalid
			}
			address, out, e := s.discover(ctx, root.Scheme+"://"+root.Host+"/")
			var choices *feeds.Choices
			if errors.As(e, &choices) {
				return jsonOut(w, map[string]any{"choices": choices.Items})
			}
			if e != nil {
				return problem{422, "no_feed"}
			}
			return jsonOut(w, map[string]any{"choices": []feeds.Choice{{URL: address, Title: out.Title, Count: len(out.Articles)}}})
		}
		out, e := feeds.Fetch(ctx, raw, "", "")
		return jsonOut(w, map[string]any{"ok": e == nil, "measurement": out.Measure, "count": len(out.Articles)})
	}
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	if days == 0 && r.URL.Query().Get("days") == "" {
		days = 7
	}
	if days != 1 && days != 7 && days != 30 && days != 90 {
		return invalid
	}
	return s.raw(w, r, `WITH bounds AS (
 SELECT CASE WHEN $3::int=1 THEN 3600 ELSE 86400 END step,
 CASE WHEN $3=1 THEN 24 ELSE $3 END bins
 ), series AS (
 SELECT generate_series((extract(epoch from now())::bigint/step-bins+1)*step,extract(epoch from now())::bigint,step::bigint) stamp,step FROM bounds
 ), stats AS (
 SELECT s.stamp,coalesce(sum(h.attempts),0) n,coalesce(sum(h.successes),0) ok,
 coalesce(sum(h.elapsed),0) ms,max(h.slowest) peak
 FROM series s LEFT JOIN feed_hours h ON h.feed=$2 AND h.bucket>=to_timestamp(s.stamp) AND h.bucket<to_timestamp(s.stamp+s.step)
 GROUP BY s.stamp
 )
 SELECT json_build_object('feed',d,
 'series',(SELECT json_agg(stats ORDER BY stamp) FROM stats),
 'errors',(SELECT coalesce(json_agg(e),'[]') FROM (SELECT error_at,last_error,attempts-successes AS failures FROM feed_hours WHERE feed=$2 AND error_at IS NOT NULL AND bucket>=to_timestamp((SELECT min(stamp) FROM series)) ORDER BY bucket DESC LIMIT 20)e),
 'cache',(SELECT json_build_object('enabled',f.precache,'ready',count(x.saved) FILTER(WHERE x.saved>now()-interval '24 hours'),'failed',count(x.issue),'last',max(x.saved),'bytes',coalesce(sum(octet_length(x.payload)),0)) FROM feed_subscriptions f LEFT JOIN article_extracts x ON x.feed=f.id LEFT JOIN articles a ON a.id=x.article WHERE f.id=d.id GROUP BY f.precache),
 'paid',(SELECT count(*) FROM articles WHERE feed=d.id AND access_state='premium'),
 'poll',(SELECT poll_seconds FROM settings WHERE id=1))
 FROM feed_diagnostics d JOIN feed_subscriptions s ON s.id=d.id WHERE d.id=$2 AND d.owner=$1`, a.ID, id, days)
}
