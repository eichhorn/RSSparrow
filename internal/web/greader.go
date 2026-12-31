package web

import (
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/lib/pq"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	readerState = "user/-/state/com.google/"
	readingList = readerState + "reading-list"
	readTag     = readerState + "read"
	starTag     = readerState + "starred"
	folderTag   = "user/-/label/"
	itemPrefix  = "tag:google.com,2005:reader/item/"
)

var readerDenied = problem{401, "BadAuthentication"}

type readerObject map[string]any

func (s *Server) googleReader(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if err := s.readerRequest(w, r); err != nil {
		p := problem{500, "sync_failed"}
		errors.As(err, &p)
		http.Error(w, "Error="+p.code, p.status)
	}
}

func (s *Server) readerRequest(w http.ResponseWriter, r *http.Request) (result error) {
	if r.Method != "GET" && r.Method != "POST" {
		return problem{405, "method"}
	}
	if r.Method == "POST" && r.Header.Get("Content-Type") == "" {
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if r.ParseForm() != nil {
		return invalid
	}
	path := strings.Trim(strings.TrimPrefix(r.URL.Path, readerBase), "/")
	if path == "accounts/ClientLogin" {
		return s.readerLogin(w, r)
	}
	if !strings.HasPrefix(path, "reader/api/0/") {
		return invalid
	}
	action := strings.TrimPrefix(path, "reader/api/0/")
	token, found := strings.CutPrefix(r.Header.Get("Authorization"), "GoogleLogin auth=")
	if !found || len(token) != 64 {
		return readerDenied
	}
	var owner, device int64
	var access, username string
	var rich, stale, failed bool
	ctx := r.Context()
	err := s.db.QueryRowContext(ctx, `SELECT d.owner,d.id,d.access_level,u.reader_username,d.rich,
 d.last_sync IS NULL OR d.last_sync<now()-interval '30 seconds',coalesce(d.error_at>d.last_sync,false)
 FROM sync_devices d JOIN users u ON u.id=d.owner WHERE d.token_hash=$1 AND u.enabled AND (d.expires_at IS NULL OR d.expires_at>now())
 AND (u.issuer IS NOT NULL OR (SELECT local_login FROM settings))`, deviceHash(token)).Scan(&owner, &device, &access, &username, &rich, &stale, &failed)
	if errors.Is(err, sql.ErrNoRows) {
		return readerDenied
	}
	if err != nil {
		return err
	}
	// Store only fixed error codes. Never persist URLs, credentials or form bodies.
	defer func() {
		if result != nil {
			p := problem{500, "sync_failed"}
			errors.As(result, &p)
			_, _ = s.db.ExecContext(ctx, `UPDATE sync_devices SET last_used=now(),last_error=$2,error_at=now() WHERE id=$1`, device, p.code)
		} else if strings.HasPrefix(action, "stream/") && (stale || failed) {
			_, _ = s.db.ExecContext(ctx, `UPDATE sync_devices SET last_used=now(),last_sync=now() WHERE id=$1`, device)
		}
	}()
	user := fmt.Sprint(owner)
	writeToken := hex.EncodeToString(deviceHash("write:" + token))
	switch action {
	case "user-info":
		return jsonOut(w, readerObject{"userId": user, "userName": username, "userProfileId": user, "userEmail": username})
	case "token":
		w.Header().Set("Content-Type", "text/plain")
		_, err = fmt.Fprint(w, writeToken)
		return err
	case "subscription/list":
		return s.raw(w, r, `SELECT json_build_object('subscriptions',coalesce(json_agg(json_build_object(
 'id','feed/'||id,'title',coalesce(nullif(alias,''),title),'url',url,'htmlUrl',split_part(url,'/',1)||'//'||split_part(url,'/',3)||'/',
 'categories',coalesce((SELECT json_agg(json_build_object('id','user/-/label/'||g,'label',g)) FROM unnest(folders) g),'[]')
 ) ORDER BY id),'[]')) FROM feed_subscriptions WHERE owner=$1`, owner)
	case "tag/list":
		return s.raw(w, r, `SELECT json_build_object('tags',json_agg(json_build_object('id',tag,'type',kind) ORDER BY tag))
 FROM (SELECT 'user/-/state/com.google/starred' tag,'state' kind UNION SELECT 'user/-/state/com.google/reading-list','state' UNION
 SELECT 'user/-/label/'||unnest(folders),'folder' FROM users WHERE id=$1 UNION
 SELECT 'user/-/label/'||unnest(folders),'folder' FROM feed_subscriptions WHERE owner=$1) f`, owner)
	case "unread-count":
		return s.raw(w, r, `WITH counts AS (SELECT f.id,f.folders,count(a.id) n,coalesce(max(a.crawled),to_timestamp(0)) latest,
 count(a.id) FILTER (WHERE a.starred) stars FROM feed_subscriptions f LEFT JOIN visible_articles a ON a.owner=f.owner AND a.feed=f.id
 AND NOT a.is_read AND NOT a.archived AND a.wake_at IS NULL WHERE f.owner=$1 GROUP BY f.id,f.folders),
 streams AS (SELECT 'feed/'||id k,n,latest FROM counts UNION ALL SELECT 'user/-/label/'||g,sum(n),max(latest) FROM counts,unnest(folders) g GROUP BY g
 UNION ALL SELECT 'user/-/state/com.google/reading-list',coalesce(sum(n),0),max(latest) FROM counts
 UNION ALL SELECT 'user/-/state/com.google/starred',coalesce(sum(stars),0),max(latest) FROM counts)
 SELECT json_build_object('max',2147483647,'unreadcounts',json_agg(json_build_object('id',k,'count',n,
 'newestItemTimestampUsec',coalesce((extract(epoch from latest)*1000000)::bigint,0)::text))) FROM streams`, owner)
	case "edit-tag", "mark-all-as-read", "subscription/edit", "subscription/quickadd", "rename-tag", "disable-tag":
		// Native clients authenticate every write by header. Reeder may send a placeholder T.
		if r.Method != "POST" {
			return problem{405, "method"}
		}
		if v := r.PostForm.Get("T"); v != "" && v != "x" && v != writeToken {
			return readerDenied
		}
		if access == "read" {
			return problem{403, "read_only"}
		}
		if action != "edit-tag" && action != "mark-all-as-read" {
			if access != "manage" {
				return problem{403, "manage_required"}
			}
			return s.readerCatalog(w, r, owner, device, action)
		}
		return s.readerWrite(w, r, owner, action)
	case "stream/items/ids", "stream/items/contents", "stream/contents":
		return s.readerPage(w, r, owner, action, rich)
	default:
		if strings.HasPrefix(action, "stream/contents/") {
			return s.readerPage(w, r, owner, action, rich)
		}
		return problem{404, "unsupported"}
	}
}

func readerIDs(values []string) ([]int64, error) {
	if len(values) == 0 || len(values) > 10000 {
		return nil, invalid
	}
	ids := make([]int64, 0, len(values))
	for _, v := range values {
		base := 10
		if strings.HasPrefix(v, itemPrefix) || len(v) == 16 && strings.HasPrefix(v, "0") {
			base = 16
			v = strings.TrimPrefix(v, itemPrefix)
		}
		id, err := strconv.ParseInt(v, base, 64)
		if err != nil || id < 1 {
			return nil, invalid
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// Only known stream selectors can contribute SQL, including for bulk writes.
func readerFilter(stream string, args *[]any) (string, error) {
	stream = strings.Replace(stream, fmt.Sprintf("user/%v/", (*args)[0]), "user/-/", 1)
	switch stream {
	case readingList:
		return "true", nil
	case starTag:
		return "a.starred", nil
	case readTag:
		return "a.is_read", nil
	case readerState + "unread":
		return "NOT a.is_read", nil
	}
	if name, ok := strings.CutPrefix(stream, folderTag); ok && name != "" {
		*args = append(*args, name)
		return fmt.Sprintf("$%d=ANY(f.folders)", len(*args)), nil
	}
	if v, ok := strings.CutPrefix(stream, "feed/"); ok {
		id, err := strconv.ParseInt(v, 10, 64)
		if err == nil && id > 0 {
			*args = append(*args, id)
			return fmt.Sprintf("a.feed=$%d", len(*args)), nil
		}
	}
	return "", invalid
}

func (s *Server) readerWrite(w http.ResponseWriter, r *http.Request, owner int64, action string) error {
	p := r.PostForm
	args := []any{owner}
	var query string
	if action == "edit-tag" {
		ids, err := readerIDs(p["i"])
		if err != nil {
			return err
		}
		var read, star *bool
		for _, op := range []string{"a", "r"} {
			for _, tag := range p[op] {
				value := op == "a"
				switch strings.Replace(tag, fmt.Sprintf("user/%d/", owner), "user/-/", 1) {
				case readTag:
					read = &value
				case starTag:
					star = &value
				case readerState + "tracking-kept-unread":
					continue
				default:
					return invalid
				}
			}
		}
		if read == nil && star == nil {
			return invalid
		}
		query = `UPDATE articles SET
 read_at=CASE WHEN $3::boolean AND NOT is_read THEN now() WHEN NOT $3::boolean THEN NULL ELSE read_at END,
 read_op=CASE WHEN $3::boolean IS NULL THEN read_op END,
 star_op=CASE WHEN $4::boolean IS NULL THEN star_op END,
 is_read=coalesce($3,is_read),starred=coalesce($4,starred)
 WHERE owner=$1 AND id=ANY($2::bigint[])`
		args = append(args, pq.Array(ids), read, star)
		if p.Has("ifRevision") {
			v, e := strconv.ParseInt(p.Get("ifRevision"), 10, 64)
			if e != nil || v < 1 || len(ids) != 1 {
				return invalid
			}
			args = append(args, v)
			query += " AND sync_version=$5"
		}
	} else {
		if len(p["s"]) != 1 || len(p["ts"]) > 1 {
			return invalid
		}
		scope, err := readerFilter(p.Get("s"), &args)
		if err != nil {
			return err
		}
		query = `UPDATE articles a SET is_read=true,read_op=NULL FROM feed_subscriptions f
 WHERE (f.access_mode<>'hide' OR a.access_state<>'premium') AND f.id=a.feed AND f.owner=a.owner AND a.owner=$1 AND NOT a.is_read AND NOT a.archived AND a.wake_at IS NULL AND ` + scope
		if v := p.Get("ts"); v != "" && v != "0" {
			ts, err := strconv.ParseInt(v, 10, 64)
			if err != nil || ts <= 0 {
				return invalid
			}
			if ts > 1e17 {
				ts /= 1000
			}
			args = append(args, time.UnixMicro(ts))
			query += fmt.Sprintf(" AND a.crawled <= $%d", len(args))
		}
	}
	res, err := s.db.ExecContext(r.Context(), query, args...)
	if err != nil {
		return err
	}
	if action == "edit-tag" && p.Has("ifRevision") {
		n, e := res.RowsAffected()
		if e != nil {
			return e
		}
		if n != 1 {
			return problem{409, "stale_revision"}
		}
	}
	_, err = fmt.Fprint(w, "OK")
	return err
}
