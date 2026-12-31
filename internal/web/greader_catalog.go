package web

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/eichhorn/rssparrow/internal/feeds"
	"github.com/lib/pq"
)

func readerFolder(owner int64, tag string) (string, error) {
	tag = strings.TrimPrefix(tag, fmt.Sprintf("user/%d/label/", owner))
	// Do not accept another user's labels or state tags as folder names.
	if strings.HasPrefix(tag, folderTag) {
		tag = strings.TrimPrefix(tag, folderTag)
	} else if strings.HasPrefix(tag, "user/") {
		return "", invalid
	}
	v, err := labels([]string{tag})
	if err != nil || strings.ContainsAny(tag, "\r\n") {
		return "", invalid
	}
	return v[0], nil
}

func (s *Server) readerCatalog(w http.ResponseWriter, r *http.Request, owner, device int64, action string) error {
	p := r.PostForm
	ctx := r.Context()
	if len(p["s"]) > 1 || len(p["ac"]) > 1 || len(p["t"]) > 1 || len(p["a"])+len(p["r"]) > 100 {
		return invalid
	}
	op := p.Get("ac")
	target := strings.TrimPrefix(p.Get("s"), "feed/")
	if action == "subscription/quickadd" {
		op = "subscribe"
		target = p.Get("quickadd")
	}
	title := strings.TrimSpace(p.Get("t"))
	if len(title) > 1200 || strings.ContainsAny(title, "\x00\r\n") {
		return invalid
	}
	var first feeds.Result
	var address string
	var err error
	if op == "subscribe" && strings.HasPrefix(action, "subscription/") {
		if !s.limit43(ctx, fmt.Sprintf("subscribe:%d", owner), 30) {
			return problem{429, "subscription_limit"}
		}
		// Do not hold database locks while contacting a publisher.
		address, first, err = s.initial(ctx, target)
		if err != nil {
			var choices *feeds.Choices
			if errors.As(err, &choices) {
				return problem{422, "choose_feed"}
			}
			return err
		}
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var folders pq.StringArray
	if err = tx.QueryRowContext(ctx, "SELECT folders FROM users WHERE id=$1 FOR UPDATE", owner).Scan(&folders); err != nil {
		return err
	}
	var active bool
	if err = tx.QueryRowContext(ctx, `SELECT true FROM sync_devices WHERE owner=$1 AND id=$2 AND access_level='manage' AND (expires_at IS NULL OR expires_at>now()) FOR SHARE`, owner, device).Scan(&active); err != nil {
		return readerDenied
	}
	var id int64
	if action == "rename-tag" || action == "disable-tag" {
		old, e := readerFolder(owner, p.Get("s"))
		if e != nil {
			return e
		}
		name := ""
		if action == "rename-tag" {
			name, e = readerFolder(owner, p.Get("dest"))
			if e != nil {
				return e
			}
		}
		// Removing a folder never deletes subscriptions. Deduplicate on merge.
		for _, q := range []string{
			`UPDATE feed_subscriptions SET folders=ARRAY(SELECT DISTINCT CASE WHEN g=$2 THEN $3 ELSE g END AS label FROM unnest(folders) g WHERE g<>$2 OR $3<>'' ORDER BY label) WHERE owner=$1 AND $2=ANY(folders)`,
			`UPDATE users SET revision=revision+1,folders=ARRAY(SELECT DISTINCT CASE WHEN g=$2 THEN $3 ELSE g END AS label FROM unnest(folders) g WHERE g<>$2 OR $3<>'' ORDER BY label) WHERE id=$1 AND $2=ANY(folders)`,
		} {
			if _, err = tx.ExecContext(ctx, q, owner, old, name); err != nil {
				return err
			}
		}
	} else {
		var groups pq.StringArray
		switch op {
		case "subscribe":
			id, err = subscribe(ctx, tx, owner, address, title, nil)
			if err != nil {
				return err
			}
			if err = seed(ctx, tx, owner, id, first); err != nil {
				return err
			}
		case "edit", "unsubscribe":
			id, err = strconv.ParseInt(target, 10, 64)
			if err != nil || id < 1 || !strings.HasPrefix(p.Get("s"), "feed/") {
				return invalid
			}
		default:
			return invalid
		}
		err = tx.QueryRowContext(ctx, "SELECT folders FROM feed_subscriptions WHERE owner=$1 AND id=$2 FOR UPDATE", owner, id).Scan(&groups)
		if errors.Is(err, sql.ErrNoRows) {
			return problem{404, "feed_missing"}
		}
		if err != nil {
			return err
		}
		if op == "unsubscribe" {
			_, err = tx.ExecContext(ctx, "DELETE FROM feed_subscriptions WHERE owner=$1 AND id=$2", owner, id)
		} else {
			for _, tag := range p["r"] {
				g, e := readerFolder(owner, tag)
				if e != nil {
					return e
				}
				for i, v := range groups {
					if v == g {
						groups = append(groups[:i], groups[i+1:]...)
						break
					}
				}
			}
			for _, tag := range p["a"] {
				g, e := readerFolder(owner, tag)
				if e != nil {
					return e
				}
				groups = append(groups, g)
			}
			names, e := labels(groups)
			if e != nil {
				return e
			}
			_, err = tx.ExecContext(ctx, "UPDATE feed_subscriptions SET folders=$3,alias=CASE WHEN $4 THEN $5 ELSE alias END WHERE owner=$1 AND id=$2", owner, id, pq.Array(names), p.Has("t"), title)
		}
		if err != nil {
			return err
		}
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	s.audit(owner, "reader."+action, device, true)
	if action == "subscription/quickadd" {
		return jsonOut(w, readerObject{"numResults": 1, "streamId": fmt.Sprintf("feed/%d", id), "query": target})
	}
	_, err = fmt.Fprint(w, "OK")
	return err
}
