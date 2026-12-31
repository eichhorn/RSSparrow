package web

import (
	"github.com/eichhorn/rssparrow/internal/feeds"
	"github.com/lib/pq"
	"net/http"
	"strings"
)

func (s *Server) catalog(w http.ResponseWriter, r *http.Request, a actor) error {
	if r.Method != "PATCH" {
		return s.raw(w, r, `SELECT json_build_object('ad_policy',ad_policy,'revision',revision,'groups',folders,
 'archived',(SELECT count(*) FROM visible_articles WHERE owner=$1 AND archived),
 'snoozed',(SELECT count(*) FROM visible_articles WHERE owner=$1 AND wake_at IS NOT NULL),
 'items',
   (SELECT coalesce(json_agg(t ORDER BY t.id),'[]') FROM (
    SELECT f.id,coalesce(nullif(f.url,$2),'') AS url,(f.url=$2) AS is_virtual,f.precache,f.paused,f.http_status,f.health_alerts,f.ad_override,f.cleanup,f.access_mode,(SELECT max(access_checked) FROM articles WHERE feed=f.id) AS access_stamp,coalesce(nullif(f.alias,''),f.title) AS name,f.folders AS groups,f.muted,f.priority,f.error,f.checked,f.failures,CASE WHEN f.artwork IS NOT NULL THEN f.artwork_version END AS artwork,
    (SELECT count(*) FROM visible_articles WHERE feed=f.id AND NOT is_read AND NOT archived AND wake_at IS NULL) AS unread,
    (SELECT count(*) FROM visible_articles WHERE feed=f.id AND starred) AS stars
    FROM feeds f WHERE f.owner=$1)t)) FROM users WHERE id=$1`, a.ID, instapaperSourceURL)
	}
	var p struct {
		Revision *int64
		Groups   []string
		Items    []struct {
			ID             int64
			URL, Name      string
			Groups         []string
			Muted, Removed bool
			Precache       *bool
			Cleanup        *string
			AdOverride     *string `json:"ad_override"`
			Priority       *string
			Icon           *string
		}
	}
	if decode(r, &p) != nil || p.Revision == nil || len(p.Items) > 5000 || len(p.Groups) > 5000 {
		return invalid
	}
	for _, item := range p.Items {
		if item.AdOverride != nil && *item.AdOverride != "inherit" && !feeds.ValidPolicy(*item.AdOverride) {
			return invalid
		}
		if item.Cleanup != nil {
			switch *item.Cleanup {
			case "off", "ads", "labels":
			default:
				return invalid
			}
		}
		if item.Priority != nil {
			switch *item.Priority {
			case "auto", "high", "normal", "low":
			default:
				return invalid
			}
		}
	}
	for _, g := range p.Groups {
		if _, err := labels([]string{g}); err != nil {
			return invalid
		}
	}
	ctx := r.Context()
	var first *feeds.Result
	if len(p.Items) == 1 && !p.Items[0].Removed {
		item := &p.Items[0]
		var old string
		if item.ID != 0 {
			if err := s.db.QueryRowContext(ctx, "SELECT url FROM feed_subscriptions WHERE owner=$1 AND id=$2", a.ID, item.ID).Scan(&old); err != nil {
				return err
			}
		}
		if item.ID == 0 || old != item.URL {
			address, out, err := s.initial(ctx, item.URL)
			if err != nil {
				return err
			}
			var exists bool
			if err = s.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM feeds WHERE owner=$1 AND url=$2 AND id<>$3)", a.ID, address, item.ID).Scan(&exists); err != nil {
				return err
			}
			if exists {
				return problem{422, "duplicate_feed"}
			}
			item.URL = address
			first = &out
		}
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var rev int64
	if err = tx.QueryRowContext(ctx, "SELECT revision FROM users WHERE id=$1 FOR UPDATE", a.ID).Scan(&rev); err != nil {
		return err
	}
	if rev != *p.Revision {
		return problem{409, "catalog_changed"}
	}
	if _, err = tx.ExecContext(ctx, "UPDATE users SET folders=$1,revision=revision+1 WHERE id=$2", pq.Array(append([]string{}, p.Groups...)), a.ID); err != nil {
		return err
	}
	var created []int64
	for _, item := range p.Items {
		id := item.ID
		if item.Removed {
			if err = tx.QueryRowContext(ctx, "DELETE FROM feed_subscriptions WHERE owner=$1 AND id=$2 RETURNING id", a.ID, id).Scan(&id); err != nil {
				return err
			}
			continue
		}
		names, e := labels(item.Groups)
		address, e2 := feeds.Normalize(item.URL)
		if e != nil || e2 != nil || len(item.Name) > 1200 {
			return invalid
		}
		if id == 0 {
			id, err = subscribe(ctx, tx, a.ID, address, item.Name, names)
			if err != nil {
				return err
			}
			created = append(created, id)
		}
		if item.Icon != nil {
			image, err := iconBytes(*item.Icon)
			if err != nil || len(image) > 100000 {
				return invalid
			}
			if _, err = tx.ExecContext(ctx, "UPDATE feed_subscriptions SET artwork=$1,artwork_version=artwork_version+1 WHERE owner=$2 AND id=$3", image, a.ID, id); err != nil {
				return err
			}
		}
		err = tx.QueryRowContext(ctx, `UPDATE feed_subscriptions SET alias=$1,folders=$2,muted=$3,priority=coalesce($7,priority),ad_override=coalesce($10,ad_override),cleanup=coalesce($8,cleanup),precache=coalesce($9,precache),
    consent_data=CASE WHEN url=$4 THEN consent_data END,consent_until=CASE WHEN url=$4 THEN consent_until END,
 due=CASE WHEN url<>$4 THEN now() ELSE due END,
    etag=CASE WHEN url=$4 THEN etag END,modified=CASE WHEN url=$4 THEN modified END,
    generation=generation+CASE WHEN url=$4 THEN 0 ELSE 1 END,
    lease=CASE WHEN url=$4 THEN lease END,url=$4 WHERE owner=$5 AND id=$6 AND (url NOT LIKE 'https://newsletter.invalid/%' OR url=$4) RETURNING id`,
			strings.TrimSpace(item.Name), pq.Array(names), item.Muted, address, a.ID, id, item.Priority, item.Cleanup, item.Precache, item.AdOverride).Scan(&id)
		if err != nil {
			return err
		}
	}
	if first != nil {
		id := p.Items[0].ID
		if id == 0 {
			id = created[0]
		}
		if err = seed(ctx, tx, a.ID, id, *first); err != nil {
			return err
		}
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	return jsonOut(w, map[string]any{"created": created})
}

// Priority-only edits must preserve a feed's alias, artwork, URL and folders.
func (s *Server) priorities(w http.ResponseWriter, r *http.Request, a actor) error {
	if r.Method == "GET" {
		return s.raw(w, r, `SELECT json_build_object('revision',revision,'items',(
 SELECT coalesce(json_agg(t ORDER BY t.volume DESC,t.id),'[]') FROM (
 SELECT f.id,f.priority,coalesce(nullif(f.alias,''),f.title) AS name,f.muted,
 (SELECT count(*) FROM visible_articles x WHERE x.owner=$1 AND x.feed=f.id AND x.published BETWEEN floor(extract(epoch FROM now()))::bigint-86400 AND floor(extract(epoch FROM now()))::bigint) volume
 FROM feed_subscriptions f WHERE f.owner=$1)t)) FROM users WHERE id=$1`, a.ID)
	}
	var p struct {
		Revision *int64
		Items    []struct {
			ID       int64
			Priority string
		}
	}
	if decode(r, &p) != nil || p.Revision == nil || len(p.Items) < 1 || len(p.Items) > 5000 {
		return invalid
	}
	ctx := r.Context()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, "UPDATE users SET revision=revision+1 WHERE id=$1 AND revision=$2", a.ID, *p.Revision)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return problem{409, "catalog_changed"}
	}
	for _, item := range p.Items {
		switch item.Priority {
		case "auto", "high", "normal", "low":
		default:
			return invalid
		}
		res, err = tx.ExecContext(ctx, "UPDATE feed_subscriptions SET priority=$3 WHERE owner=$1 AND id=$2", a.ID, item.ID, item.Priority)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return problem{409, "catalog_changed"}
		}
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	return ok(w)
}
