package web

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/eichhorn/rssparrow/internal/feeds"
	"github.com/golang-jwt/jwt/v5"
)

func pushKey(ctx context.Context, db *sql.DB) (*ecdsa.PrivateKey, error) {
	var sealed []byte
	if e := db.QueryRowContext(ctx, "SELECT push_key FROM settings WHERE id=1").Scan(&sealed); e != nil {
		return nil, e
	}
	if len(sealed) == 0 {
		k, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if e != nil {
			return nil, e
		}
		raw, e := x509.MarshalECPrivateKey(k)
		if e != nil {
			return nil, e
		}
		box, e := sealShare("push-vapid", raw)
		if e != nil {
			return nil, e
		}
		if e = db.QueryRowContext(ctx, "UPDATE settings SET push_key=coalesce(push_key,$1) WHERE id=1 RETURNING push_key", box).Scan(&sealed); e != nil {
			return nil, e
		}
	}
	var raw []byte
	if e := readShare("push-vapid", sealed, &raw); e != nil {
		return nil, e
	}
	return x509.ParseECPrivateKey(raw)
}

func pushPublic(k *ecdsa.PrivateKey) string {
	return base64.RawURLEncoding.EncodeToString(elliptic.Marshal(k.Curve, k.X, k.Y))
}

// Restrict delivery to known browser push services, with no redirects or private addresses.
func pushURL(raw string) bool {
	u, e := url.Parse(raw)
	if e != nil || len(raw) > 4096 || u.Scheme != "https" || u.User != nil || u.Fragment != "" || u.Port() != "" || u.Host != u.Hostname() || len(u.Path) < 8 || strings.Contains(u.Path, "..") {
		return false
	}
	switch u.Host {
	case "fcm.googleapis.com":
		return strings.HasPrefix(u.Path, "/fcm/send/") || strings.HasPrefix(u.Path, "/wp/")
	case "updates.push.services.mozilla.com":
		return strings.HasPrefix(u.Path, "/wpush/")
	case "web.push.apple.com":
		return true
	}
	return strings.HasSuffix(u.Host, ".notify.windows.com") && strings.HasPrefix(u.Path, "/w/")
}

func pushLabel(id int64) string { return fmt.Sprintf("push/%d", id) }

func (s *Server) push(w http.ResponseWriter, r *http.Request, a actor) error {
	ctx := r.Context()
	if r.Method == "DELETE" {
		_, e := s.db.ExecContext(ctx, "DELETE FROM push_devices WHERE session_key=$1", a.Key[:])
		if e != nil {
			return e
		}
		return ok(w)
	}
	k, e := pushKey(ctx, s.db)
	if e != nil {
		return problem{503, "push_unavailable"}
	}
	if r.Method == "GET" {
		return s.raw(w, r, `SELECT json_build_object('key',$1::text,'device',(
 SELECT json_build_object('rules',rules,'health',health,'status',status,'attempts',attempts,
 'pending',(SELECT count(*) FROM push_queue q JOIN notices n ON n.id=q.notice WHERE q.device=$2 AND n.kind<>'brief'))
 FROM push_devices WHERE session_key=$2))`, pushPublic(k), a.Key[:])
	}
	var p struct {
		Endpoint      string
		Rules, Health bool
		Briefs        bool // Accept previous clients' payloads without enabling this retired category.
	}
	if decode(r, &p) != nil || !pushURL(p.Endpoint) || !(p.Rules || p.Health) {
		return invalid
	}
	sealed, e := sealShare(pushLabel(a.ID), p.Endpoint)
	if e != nil {
		return e
	}
	token := sha256.Sum256([]byte(p.Endpoint))
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, "DELETE FROM push_devices WHERE session_key=$1 AND token<>$2", a.Key[:], token[:]); e != nil {
		return e
	}
	var saved []byte
	e = tx.QueryRowContext(ctx, `WITH revised AS (
 UPDATE push_devices SET rules=$4,health=$5,briefs=false WHERE session_key=$1 AND token=$2 RETURNING session_key
 ), added AS (
 INSERT INTO push_devices(session_key,token,endpoint,rules,health,briefs)
 SELECT digest,$2,$3,$4,$5,false FROM sessions WHERE digest=$1 AND owner=$6 AND expires>now() AND NOT EXISTS(SELECT FROM revised)
 ON CONFLICT DO NOTHING RETURNING session_key)
 SELECT session_key FROM revised UNION ALL SELECT session_key FROM added`, a.Key[:], token[:], sealed, p.Rules, p.Health, a.ID).Scan(&saved)
	if e == sql.ErrNoRows {
		return problem{409, "device_in_use"}
	}
	if e != nil {
		return e
	}
	if _, e = tx.ExecContext(ctx, `DELETE FROM push_queue q USING notices n WHERE q.device=$1 AND q.notice=n.id
 AND NOT CASE n.kind WHEN 'rule' THEN $2::boolean WHEN 'brief' THEN false ELSE $3::boolean END`, a.Key[:], p.Rules, p.Health); e != nil {
		return e
	}
	if e = tx.Commit(); e != nil {
		return e
	}
	return ok(w)
}

// The browser displays a generic local message. No feed data travels via the relay.
func relayPush(ctx context.Context, tr http.RoundTripper, k *ecdsa.PrivateKey, origin, endpoint string) int {
	if !pushURL(endpoint) {
		return 400
	}
	req, e := http.NewRequestWithContext(ctx, "POST", endpoint, nil)
	if e != nil {
		return 400
	}
	claims := jwt.MapClaims{"aud": "https://" + req.URL.Host, "exp": time.Now().Add(time.Hour).Unix()}
	if strings.HasPrefix(origin, "https://") {
		claims["sub"] = origin
	}
	signed, e := jwt.NewWithClaims(jwt.SigningMethodES256, claims).SignedString(k)
	if e != nil {
		return 0
	}
	req.Header.Set("Authorization", "vapid t="+signed+", k="+pushPublic(k))
	req.Header.Set("TTL", "600")
	req.Header.Set("Urgency", "normal")
	res, e := tr.RoundTrip(req)
	if e != nil {
		return 0
	}
	res.Body.Close()
	return res.StatusCode
}

func deliverPush(ctx context.Context, db *sql.DB, tr http.RoundTripper, origin string) (bool, error) {
	var device, token, box []byte
	var owner int64
	var attempts int
	var ids string
	e := db.QueryRowContext(ctx, `WITH ready AS MATERIALIZED (
 SELECT q.device,string_agg(q.notice::text,',') ids FROM push_queue q JOIN notices n ON n.id=q.notice
 WHERE n.kind<>'brief' AND NOT n.seen AND n.release_at<=now() AND n.release_at>now()-interval '1 hour' GROUP BY q.device
 ),candidate AS (
 SELECT d.session_key,s.owner,r.ids FROM push_devices d JOIN ready r ON r.device=d.session_key JOIN sessions s ON s.digest=d.session_key JOIN users u ON u.id=s.owner
 LEFT JOIN notice_preferences p ON p.owner=s.owner
 WHERE s.expires>now() AND u.enabled AND d.due<=now() AND notice_allowed_at(p.config,now())<=now()
 ORDER BY d.due LIMIT 1 FOR UPDATE OF d SKIP LOCKED)
 UPDATE push_devices d SET due=now()+interval '60 seconds'
 FROM candidate c WHERE d.session_key=c.session_key RETURNING d.session_key,d.token,d.endpoint,c.owner,d.attempts,c.ids`).Scan(&device, &token, &box, &owner, &attempts, &ids)
	if errors.Is(e, sql.ErrNoRows) {
		return false, nil
	}
	if e != nil {
		return false, e
	}
	k, e := pushKey(ctx, db)
	if e != nil {
		return false, e
	}
	var endpoint string
	if e = readShare(pushLabel(owner), box, &endpoint); e != nil {
		return false, e
	}
	code := relayPush(ctx, tr, k, origin, endpoint)
	if code == 404 || code == 410 {
		_, e = db.ExecContext(ctx, "DELETE FROM push_devices WHERE session_key=$1 AND token=$2", device, token)
		return true, e
	}
	// Acknowledge only the batch claimed before the outbound request.
	if code >= 200 && code < 300 || attempts >= 4 || code >= 400 && code < 500 && code != 429 && code != 408 {
		_, e = db.ExecContext(ctx, `DELETE FROM push_queue WHERE device=$1 AND notice=ANY(string_to_array($2,',')::bigint[])`, device, ids)
		if e != nil {
			return false, e
		}
		attempts = 0
	} else {
		attempts++
	}
	_, e = db.ExecContext(ctx, `UPDATE push_devices SET attempts=$3,status=$4,due=now()+make_interval(secs=>$5) WHERE session_key=$1 AND token=$2`, device, token, attempts, code, 30<<attempts)
	return true, e
}

func SchedulePush(ctx context.Context, db *sql.DB, origin string) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	var next time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			if now.After(next) {
				next = now.Add(time.Hour)
				for _, q := range []string{
					"DELETE FROM notices WHERE occurred<now()-interval '30 days'",
					"DELETE FROM push_queue WHERE notice IN (SELECT id FROM notices WHERE kind='brief' OR seen OR release_at IS NULL OR release_at<now()-interval '1 hour')",
					"DELETE FROM push_devices WHERE session_key IN (SELECT digest FROM sessions WHERE expires<=now())",
				} {
					if _, e := db.ExecContext(ctx, q); e != nil {
						log.Print("notification cleanup failed")
					}
				}
			}
			for i := 0; i < 16; i++ {
				job, cancel := context.WithTimeout(ctx, 10*time.Second)
				more, e := deliverPush(job, db, feeds.SharingTransport(), origin)
				cancel()
				if e != nil {
					log.Print("push delivery deferred")
					break
				}
				if !more {
					break
				}
			}
		}
	}
}

func (s *Server) testPush(w http.ResponseWriter, r *http.Request, a actor) error {
	if !s.limit43(r.Context(), pushLabel(a.ID), 1) {
		return problem{429, "push_test_wait"}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	var box []byte
	err := s.db.QueryRowContext(ctx, `UPDATE push_devices SET tested=now() WHERE session_key=$1 AND (tested IS NULL OR tested<now()-interval '1 minute') RETURNING endpoint`, a.Key[:]).Scan(&box)
	if errors.Is(err, sql.ErrNoRows) {
		return problem{429, "push_test_wait"}
	}
	if err != nil {
		return err
	}
	var endpoint string
	if err = readShare(pushLabel(a.ID), box, &endpoint); err != nil {
		return err
	}
	key, err := pushKey(ctx, s.db)
	if err != nil {
		return err
	}
	code := relayPush(ctx, feeds.SharingTransport(), key, s.origin, endpoint)
	if code == 404 || code == 410 {
		_, err = s.db.ExecContext(ctx, "DELETE FROM push_devices WHERE session_key=$1 AND endpoint=$2", a.Key[:], box)
	} else {
		_, err = s.db.ExecContext(ctx, "UPDATE push_devices SET status=$2 WHERE session_key=$1 AND endpoint=$3", a.Key[:], code, box)
	}
	if err != nil {
		return err
	}
	return jsonOut(w, map[string]int{"status": code})
}
