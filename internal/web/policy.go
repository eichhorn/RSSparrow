package web

import (
	"database/sql"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"
)

type loginPolicy struct {
	Local  bool   `json:"local"`
	Signup bool   `json:"signup"`
	Mode   string `json:"mode"`
}

func (p loginPolicy) valid() bool {
	if !p.Local && p.Signup {
		return false
	}
	switch p.Mode {
	case "optional", "either", "totp", "passkey", "both":
		return true
	}
	return false
}

func (s *Server) securityInfo(w http.ResponseWriter, r *http.Request, a actor) error {
	return s.raw(w, r, `SELECT json_build_object('local',issuer IS NULL,'extra',(SELECT coalesce(json_agg(json_build_object('id',id,'label',label) ORDER BY id),'[]') FROM more_otp WHERE owner=u.id),'label',totp_label,'totp',totp_secret IS NOT NULL,
 'mode',local_policy,'codes',(SELECT count(*) FROM backup_codes WHERE owner=u.id),
 'keys',coalesce((SELECT json_agg(json_build_object('id',id,'label',label,'created',created) ORDER BY id) FROM passkeys WHERE owner=u.id),'[]'))
 FROM users u CROSS JOIN settings WHERE u.id=$1`, a.ID)
}

func (s *Server) policy(w http.ResponseWriter, r *http.Request, a actor) error {
	if a.Role != "Admin" {
		return problem{403, "admin_required"}
	}
	issuer := ""
	if s.idp != nil {
		issuer = s.idp.Issuer
	}
	if r.Method == "GET" || r.Method == "HEAD" {
		return s.raw(w, r, `SELECT json_build_object('ready',$3::boolean,'verify',verify_signup,'local',local_login,'signup',signup,'mode',local_policy,
 'federated',coalesce(issuer=$2,false),'recent',expires>now()+interval '11 hours 50 minutes')
 FROM settings CROSS JOIN users u JOIN sessions ss ON ss.owner=u.id WHERE ss.digest=$1`, a.Key[:], issuer, s.mailReady(r.Context()))
	}
	var p loginPolicy
	if decode(r, &p) != nil || !p.valid() {
		return invalid
	}
	ctx := r.Context()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var old loginPolicy
	if err = tx.QueryRowContext(ctx, "SELECT local_login,signup,local_policy FROM settings FOR UPDATE").Scan(&old.Local, &old.Signup, &old.Mode); err != nil {
		return err
	}
	var oidc, recent bool
	err = tx.QueryRowContext(ctx, `SELECT coalesce(issuer=$2,false),expires>now()+interval '11 hours 50 minutes'
 FROM users u JOIN sessions ss ON ss.owner=u.id WHERE ss.digest=$1 AND u.enabled AND u.role='Admin' FOR UPDATE`, a.Key[:], issuer).Scan(&oidc, &recent)
	if err != nil || !recent {
		return problem{403, "reauthenticate"}
	}
	if !p.Local && (!oidc || s.idp == nil) {
		return problem{403, "oidc_admin_required"}
	}
	origin, _ := url.Parse(s.origin)
	if (p.Mode == "passkey" || p.Mode == "both") && net.ParseIP(origin.Hostname()) != nil {
		return problem{400, "passkey_origin"}
	}
	if p.Mode == "totp" || p.Mode == "both" {
		if _, err = appEncryptionKey(); err != nil {
			return problem{503, "storage_key"}
		}
	}
	if _, err = tx.ExecContext(ctx, "UPDATE settings SET local_login=$1,signup=$2,local_policy=$3 WHERE id=1", p.Local, p.Signup, p.Mode); err != nil {
		return err
	}
	reset := old.Local != p.Local || old.Mode != p.Mode
	if reset {
		for _, q := range []string{"DELETE FROM auth_steps", "DELETE FROM sessions WHERE owner IN (SELECT id FROM users WHERE issuer IS NULL)", "DELETE FROM sync_devices WHERE owner IN (SELECT id FROM users WHERE issuer IS NULL)"} {
			if _, err = tx.ExecContext(ctx, q); err != nil {
				return err
			}
		}
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	return jsonOut(w, map[string]bool{"reauth": reset && !oidc})
}

func validDisplayName(name string) bool {
	return name != "" && utf8.RuneCountInString(name) <= 80 && strings.IndexFunc(name, unicode.IsControl) < 0
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) error {
	var body struct{ Login, Password, Name, Token, Email string }
	if decode(r, &body) != nil {
		return invalid
	}
	name := strings.ToLower(strings.TrimSpace(body.Login))
	if !validLogin.MatchString(name) || !validNewPassword(body.Password) {
		return invalid
	}
	var allowed bool
	ctx := r.Context()
	if err := s.db.QueryRowContext(ctx, "SELECT local_login AND (signup OR invitations) AND EXISTS(SELECT FROM users WHERE role='Admin') FROM settings").Scan(&allowed); err != nil {
		return err
	}
	if !allowed {
		return problem{403, "registration_closed"}
	}
	body.Name = strings.TrimSpace(body.Name)
	if !validDisplayName(body.Name) {
		return invalid
	}
	hash, err := hashPassword([]byte(body.Password))
	if err != nil {
		return invalid
	}
	_, ready, mailErr := s.signupMail(ctx)
	var id int64
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var signup, verify, invites bool
	if tx.QueryRow("SELECT signup,verify_signup,invitations FROM settings WHERE local_login AND EXISTS(SELECT FROM users WHERE role='Admin') FOR SHARE").Scan(&signup, &verify, &invites) != nil {
		return invalid
	}
	var email, pending string
	if body.Token != "" {
		if tx.QueryRow("DELETE FROM access_links WHERE digest=$1 AND expires>now() AND ((kind='invite' AND $2) OR (kind='signup' AND $3)) RETURNING address", deviceHash(body.Token), invites, signup).Scan(&email) != nil {
			return invalid
		}
	} else if !signup || verify || ready || mailErr != nil {
		return problem{403, "verification_required"}
	} else {
		pending = strings.ToLower(strings.TrimSpace(body.Email))
		if !addressOK(pending) {
			return invalid
		}
	}
	err = tx.QueryRow("INSERT INTO users(login,verifier,role,display_name,verified_email,cache_all,pending_email) VALUES($1,$2,'User',$3,nullif($4,''),$5,nullif($6,'')) ON CONFLICT DO NOTHING RETURNING id", name, hash, body.Name, email, cacheDefault(), pending).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return problem{409, "registration_unavailable"}
	}
	if err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	return s.authenticate(w, r, id, authInput{})
}
