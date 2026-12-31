package web

import (
	"context"
	"crypto/rand"
	"database/sql"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"
)

func (s *Server) audit(who int64, event string, target int64, success bool) {
	_, _ = s.db.Exec("INSERT INTO access_log(principal,event,target,success) VALUES(nullif($1::bigint,0),$2,nullif($3::bigint,0),$4)", who, event, target, success)
}
func (s *Server) limit43(ctx context.Context, key string, limit int) bool {
	var n int
	err := s.db.QueryRowContext(ctx, `INSERT INTO request_limits VALUES($1,1,now()+interval '1 minute') ON CONFLICT(bucket) DO UPDATE SET attempts=CASE WHEN request_limits.until_at<now() THEN 1 ELSE request_limits.attempts+1 END,until_at=CASE WHEN request_limits.until_at<now() THEN excluded.until_at ELSE request_limits.until_at END RETURNING attempts`, deviceHash(key)).Scan(&n)
	return err == nil && n <= limit
}
func (s *Server) sessionList(w http.ResponseWriter, r *http.Request, a actor) error {
	if r.Method == "DELETE" {
		id := resourceID(r)
		if id < 1 && r.PathValue("id") != "others" {
			return invalid
		}
		return s.raw(w, r, `WITH gone AS (DELETE FROM sessions WHERE owner=$1 AND digest<>$2 AND (sid=$3 OR $4) RETURNING sid) SELECT json_build_object('removed',count(*)) FROM gone`, a.ID, a.Key[:], id, r.PathValue("id") == "others")
	}
	return s.raw(w, r, `SELECT json_build_object('email',verified_email,'pendingEmail',pending_email,'local',issuer IS NULL,'items',(SELECT coalesce(json_agg(t),'[]') FROM (SELECT sid,agent,seen,expires,digest=$2 AS current_session FROM sessions WHERE owner=$1 AND expires>now() ORDER BY seen DESC)t)) FROM users WHERE id=$1`, a.ID, a.Key[:])
}
func (s *Server) accessAdmin(w http.ResponseWriter, r *http.Request, a actor) error {
	if a.Role != "Admin" {
		return problem{403, "admin_required"}
	}
	if r.Method == "GET" || r.Method == "HEAD" {
		return s.raw(w, r, `SELECT json_build_object('ready',$1::boolean,'verify',verify_signup,'invites',invitations,'days',audit_days,'open',signup,'local',local_login,
 'pending',(SELECT coalesce(json_agg(l),'[]') FROM (SELECT id,address,expires FROM access_links WHERE kind='invite' AND expires>now() ORDER BY id DESC LIMIT 100)l),
 'events',(SELECT coalesce(json_agg(e),'[]') FROM (SELECT at,coalesce(u.login,'—') AS actor,event,target,success FROM access_log LEFT JOIN users u ON principal=u.id WHERE at>now()-make_interval(days=>audit_days) ORDER BY access_log.id DESC LIMIT 300)e)) FROM settings`, s.mailReady(r.Context()))
	}
	var p struct {
		Verify, Invites bool
		Days            int
		Email           string
		Revoke          int64
	}
	if decode(r, &p) != nil {
		return invalid
	}
	var fresh bool
	if s.db.QueryRow("SELECT expires>now()+interval '11 hours 50 minutes' FROM sessions WHERE digest=$1", a.Key[:]).Scan(&fresh) != nil || !fresh {
		return problem{403, "reauthenticate"}
	}
	if p.Email != "" {
		return s.sendLink(w, r, "invite", p.Email, 0)
	}
	if p.Revoke > 0 {
		return s.raw(w, r, "DELETE FROM access_links WHERE id=$1 AND kind='invite' RETURNING json_build_object('ok',true)", p.Revoke)
	}
	if p.Days < 1 || p.Days > 365 {
		return invalid
	}
	if p.Invites {
		m, _, e := s.mailSettings(r.Context())
		if e != nil || !m.Enabled || !m.valid() {
			return problem{409, "mail_unavailable"}
		}
	}
	return s.raw(w, r, `UPDATE settings SET verify_signup=$1,invitations=$2,audit_days=$3 WHERE id=1 RETURNING json_build_object('ok',true)`, p.Verify, p.Invites, p.Days)
}
func (s *Server) linkExisting(w http.ResponseWriter, r *http.Request, a actor) error {
	var p struct{ Email, Password string }
	if decode(r, &p) != nil || !s.limit43(r.Context(), "verify/"+string(a.Key[:]), 5) {
		return invalid
	}
	var hash []byte
	if s.db.QueryRow("SELECT verifier FROM users WHERE id=$1 AND issuer IS NULL AND verified_email IS NULL", a.ID).Scan(&hash) != nil || !matchesPassword(hash, p.Password) {
		return problem{403, "invalid_password"}
	}
	return s.sendLink(w, r, "link", p.Email, a.ID)
}
func (s *Server) sendLink(w http.ResponseWriter, r *http.Request, kind, email string, id int64) error {
	email = strings.ToLower(strings.TrimSpace(email))
	if !addressOK(email) || !strings.HasPrefix(s.origin, "https://") {
		return invalid
	}
	ctx := r.Context()
	if !s.limit43(ctx, "mail/"+email, 3) {
		return problem{429, "try_later"}
	}
	m, _, e := s.mailSettings(ctx)
	if e != nil || !m.Enabled || !m.valid() {
		return problem{503, "mail_unavailable"}
	}
	token := rand.Text()
	var allowed bool
	e = s.db.QueryRowContext(ctx, `SELECT local_login AND CASE $1::text WHEN 'signup' THEN signup AND verify_signup AND EXISTS(SELECT FROM users WHERE role='Admin') WHEN 'invite' THEN invitations ELSE true END FROM settings`, kind).Scan(&allowed)
	if e != nil || !allowed {
		return invalid
	}
	send := func() error {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		if kind == "reset" && s.db.QueryRowContext(ctx, "SELECT id FROM users WHERE verified_email=$1 AND enabled AND issuer IS NULL", email).Scan(&id) != nil {
			return nil
		}
		minutes := 30
		if kind == "invite" {
			minutes = 1440
		}
		res, err := s.db.ExecContext(ctx, `INSERT INTO access_links(digest,kind,address,account,expires) VALUES($1,$2,$3,nullif($4::bigint,0),now()+make_interval(mins=>$5)) ON CONFLICT(kind,address) DO UPDATE SET digest=excluded.digest,expires=excluded.expires,account=excluded.account WHERE access_links.account IS NOT DISTINCT FROM excluded.account OR access_links.expires<=now()`, deviceHash(token), kind, email, id, minutes)
		if err == nil {
			if n, _ := res.RowsAffected(); n != 1 {
				return invalid
			}
		}
		if err == nil {
			title := map[string]string{"invite": "Einladung", "signup": "E-Mail bestätigen", "link": "Adresse verknüpfen", "reset": "Passwort zurücksetzen"}[kind]
			err = m.submit(ctx, &envelope{To: email, Subject: "RSSparrow · " + title, Body: title + "\n\n" + s.origin + s.home() + "#account=" + kind + "." + token + "\n\nEinmaliger Link. Falls du diese Nachricht nicht erwartet hast, ignoriere sie."}, nil)
		}
		if err != nil {
			_, _ = s.db.Exec("DELETE FROM access_links WHERE digest=$1", deviceHash(token))
		}
		s.audit(id, "mail/"+kind, 0, err == nil)
		return err
	}
	if kind == "invite" {
		if send() != nil {
			return problem{502, "delivery_failed"}
		}
	} else {
		go send()
	}
	return ok(w)
}
func (s *Server) recover43(w http.ResponseWriter, r *http.Request) error {
	var p struct{ Kind, Email, Token, Password, Challenge, Code string }
	if decode(r, &p) != nil {
		return invalid
	}
	if p.Kind == "signup" {
		return s.sendSignupCode(w, r, p.Email)
	}
	if p.Kind == "verify" {
		token, e := s.redeemSignupCode(r.Context(), p.Challenge, p.Code)
		if e != nil {
			return e
		}
		return jsonOut(w, map[string]string{"ticket": token})
	}
	if p.Token == "" && p.Kind == "reset" {
		return s.sendLink(w, r, p.Kind, p.Email, 0)
	}
	if p.Kind != "link" && p.Kind != "reset" {
		return invalid
	}
	tx, e := s.db.BeginTx(r.Context(), nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var id int64
	var email string
	if tx.QueryRow("DELETE FROM access_links WHERE digest=$1 AND kind=$2 AND expires>now() AND (SELECT local_login FROM settings) RETURNING account,address", deviceHash(p.Token), p.Kind).Scan(&id, &email) != nil {
		return invalid
	}
	if p.Kind == "link" {
		a, err := s.session(r)
		if err != nil || a.ID != id {
			return invalid
		}
		if tx.QueryRow("UPDATE users SET verified_email=$1,pending_email=NULL WHERE id=$2 AND enabled AND issuer IS NULL AND verified_email IS NULL RETURNING id", email, id).Scan(&id) != nil {
			return invalid
		}
	} else {
		if !validNewPassword(p.Password) {
			return invalid
		}
		hash, err := hashPassword([]byte(p.Password))
		if err != nil {
			return invalid
		}
		if tx.QueryRow("UPDATE users SET verifier=$1,factor_version=factor_version+1 WHERE id=$2 AND issuer IS NULL AND enabled AND verified_email=$3 RETURNING id", hash, id, email).Scan(&id) != nil {
			return invalid
		}
		for _, table := range []string{"sessions", "auth_steps", "sync_devices"} {
			if _, e = tx.Exec("DELETE FROM "+table+" WHERE owner=$1", id); e != nil {
				return e
			}
		}
	}
	if e = tx.Commit(); e != nil {
		return e
	}
	s.audit(id, p.Kind, 0, true)
	return ok(w)
}
func peer43(r *http.Request) string { host, _, _ := net.SplitHostPort(r.RemoteAddr); return host }

func extra43(tx *sql.Tx, id int64, code string) (bool, error) {
	rows, err := tx.Query("SELECT id,secret,last_step FROM more_otp WHERE owner=$1", id)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	var key, step int64
	for rows.Next() {
		var raw []byte
		var last int64
		var secret string
		if err = rows.Scan(&key, &raw, &last); err != nil {
			return false, err
		}
		if err = readShare(fmt.Sprintf("totp/%d", id), raw, &secret); err != nil {
			return false, err
		}
		var ok bool
		if step, ok = stepNumber(secret, code, time.Now(), last); ok {
			rows.Close()
			err = tx.QueryRow("UPDATE more_otp SET last_step=$1 WHERE id=$2 AND owner=$3 AND last_step<$1 RETURNING id", step, key, id).Scan(&key)
			return err == nil, err
		}
	}
	return false, rows.Err()
}
