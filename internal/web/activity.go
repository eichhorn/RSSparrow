package web

import (
	"net/http"
	"strings"
	"time"
)

// Aggregate foreground reading independently of read flags and bulk operations.
func (s *Server) insights(w http.ResponseWriter, r *http.Request, a actor) error {
	if r.Method == "POST" {
		var p struct{ Seconds int }
		if decode(r, &p) != nil || p.Seconds < 1 || p.Seconds > 30 {
			return invalid
		}
		result, err := s.db.ExecContext(r.Context(), `INSERT INTO reading_activity(owner,article,bucket,seconds)
  SELECT owner,id,date_bin('15 minutes',now(),timestamptz '2000-01-01 00:00:00+00'),$3 FROM articles WHERE owner=$1 AND id=$2
  ON CONFLICT(owner,bucket,article) DO UPDATE SET seconds=least(900,reading_activity.seconds+excluded.seconds)`, a.ID, resourceID(r), p.Seconds)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			return problem{404, "not_found"}
		}
		return jsonOut(w, map[string]bool{"ok": true})
	}
	zone := r.URL.Query().Get("zone")
	if zone == "" {
		zone = "UTC"
	}
	if len(zone) > 80 || strings.Contains(zone, "..") || strings.HasPrefix(zone, "/") || zone == "Local" {
		return invalid
	}
	if _, err := time.LoadLocation(zone); err != nil {
		return invalid
	}
	// Calendar cells count timed stories once per local day. Source shares
	// use the whole 30-day window, counting each story once across re-reads.
	return s.raw(w, r, `WITH limits AS (
   SELECT (now() AT TIME ZONE $2::text)::date today
 ), days AS (
   SELECT (bucket AT TIME ZONE $2)::date d, article, sum(seconds) seconds
   FROM reading_activity, limits
   WHERE owner=$1 AND bucket>=((today-370)::timestamp AT TIME ZONE $2) AND bucket<=now()
   GROUP BY 1,2
 ), daily AS (
   SELECT d, sum(seconds) seconds, count(*) reads FROM days GROUP BY d
 ), publications AS (
   SELECT (to_timestamp(published) AT TIME ZONE $2)::date d, feed, count(*) n
   FROM articles, limits
   WHERE owner=$1 AND feed IN (SELECT id FROM feed_subscriptions WHERE owner=$1)
     AND published>=extract(epoch FROM ((today-370)::timestamp AT TIME ZONE $2))::bigint
     AND published<=extract(epoch FROM now())
   GROUP BY 1,2
 ), published AS (
   SELECT d, sum(n) posts FROM publications GROUP BY d
 ), sources AS (
   SELECT coalesce(nullif(f.alias,''),f.title) label, count(DISTINCT days.article) n, sum(days.seconds) seconds
   FROM days JOIN articles a ON a.id=days.article AND a.owner=$1
   JOIN feeds f ON f.id=a.feed AND f.owner=a.owner CROSS JOIN limits
   WHERE d>=today-29 GROUP BY f.id
 ), published_sources AS (
   SELECT coalesce(nullif(f.alias,''),f.title) label, sum(p.n) n
   FROM publications p JOIN feeds f ON f.id=p.feed AND f.owner=$1 CROSS JOIN limits
   WHERE d>=today-29 GROUP BY f.id
 )
 SELECT json_build_object('today',today,
   'days',(SELECT coalesce(json_agg(t ORDER BY d),'[]') FROM (SELECT d,seconds,reads,posts FROM daily FULL JOIN published USING(d)) t),
   'sources',(SELECT coalesce(json_agg(s ORDER BY seconds DESC,n DESC,label),'[]') FROM sources s),
   'publishedSources',(SELECT coalesce(json_agg(p ORDER BY n DESC,label),'[]') FROM published_sources p)
 ) FROM limits`, a.ID, zone)
}
