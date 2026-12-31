package web

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"github.com/eichhorn/rssparrow/internal/release"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var validLogin = regexp.MustCompile(`^[a-z0-9._@+-]{1,120}$`)

func AddUser(ctx context.Context, db *sql.DB, login, role string, password []byte) error {
	return addLocalUser(ctx, db, login, role, password, "")
}
func addLocalUser(ctx context.Context, db *sql.DB, login, role string, password []byte, email string) error {
	if !validLogin.MatchString(login) || (role != "Admin" && role != "User") || !validNewPassword(string(password)) {
		return errors.New("invalid login, role or password length (15-256 characters)")
	}
	hash, err := hashPassword(password)
	if err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, "INSERT INTO users(login,verifier,role,cache_all,verified_email) VALUES($1,$2,$3,$4,nullif($5,''))", login, hash, role, cacheDefault(), email)
	return err
}

func (s *Server) cookie(w http.ResponseWriter, value string, seconds int) {
	http.SetCookie(w, &http.Cookie{Name: "rssparrow_session", Value: value, Path: s.home(), HttpOnly: true,
		Secure: strings.HasPrefix(s.origin, "https://"), SameSite: http.SameSiteStrictMode, MaxAge: seconds})
}

func (s *loginWindow) allow() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if time.Since(s.window) > time.Minute {
		s.window = time.Now()
		s.attempts = 0
	}
	s.attempts++
	return s.attempts <= 30
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) error {
	if !s.logins.allow() || !s.limit43(r.Context(), "peer/"+peer43(r), 28) {
		return problem{429, "try_later"}
	}
	switch r.URL.Path {
	case "/api/v1/setup":
		return s.firstAdmin(w, r)
	case "/api/v1/recovery":
		return s.recover43(w, r)
	case "/api/v1/register":
		return s.register(w, r)
	case "/api/v1/auth/step":
		var data authInput
		if decode(r, &data) != nil {
			return invalid
		}
		return s.authenticate(w, r, 0, data)
	}
	var body struct{ Login, Password string }
	if err := decode(r, &body); err != nil {
		return err
	}

	if release.Channel() == "demo" && body.Login == "guest" && body.Password == "" {
		var err error
		body.Password, err = initialValue("RSSPARROW_GUEST_PASSWORD")
		if err != nil || body.Password == "" {
			return invalid
		}
	}
	if !s.limit43(r.Context(), "account/"+strings.ToLower(body.Login), 10) {
		return problem{429, "try_later"}
	}
	var id int64
	var hash []byte
	ctx := r.Context()
	err := s.db.QueryRowContext(ctx, "SELECT id,verifier FROM users WHERE login=$1 AND enabled AND issuer IS NULL AND (SELECT local_login FROM settings)", strings.ToLower(body.Login)).Scan(&id, &hash)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if err != nil {
		hash = s.dummy
	}
	if !matchesPassword(hash, body.Password) || id == 0 {
		return problem{401, "invalid_login"}
	}
	// Upgrade only after proof of the password. Never overwrite a concurrent reset.
	if legacyPassword(hash) {
		upgraded, e := hashPassword([]byte(body.Password))
		if e != nil {
			return e
		}
		result, e := s.db.ExecContext(ctx, "UPDATE users SET verifier=$1 WHERE id=$2 AND verifier=$3 AND enabled AND issuer IS NULL", upgraded, id, hash)
		if e != nil {
			return e
		}
		if n, e := result.RowsAffected(); e != nil || n != 1 {
			return problem{401, "invalid_login"}
		}
	}
	return s.authenticate(w, r, id, authInput{})
}
func (s *Server) issue(w http.ResponseWriter, ctx context.Context, id int64) error {
	var err error
	token := make([]byte, 32)
	if _, err = rand.Read(token); err != nil {
		return err
	}
	raw := hex.EncodeToString(token)
	key := sha256.Sum256([]byte(raw))
	_, err = s.db.ExecContext(ctx, "DELETE FROM sessions WHERE expires<=now()")
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, "INSERT INTO sessions VALUES($1,$2,now()+interval '12 hours')", key[:], id)
	if err != nil {
		return err
	}
	s.cookie(w, raw, 43200)
	return nil
}

type actor struct {
	ID   int64
	Role string
	Key  [32]byte
}

func (s *Server) session(r *http.Request) (actor, error) {
	var a actor
	c, err := r.Cookie("rssparrow_session")
	if err != nil {
		return a, problem{401, "login_required"}
	}
	a.Key = sha256.Sum256([]byte(c.Value))
	err = s.db.QueryRowContext(r.Context(), `WITH touch AS (UPDATE sessions SET seen=now(),agent=left($2,160) WHERE digest=$1 AND (agent='' OR seen<now()-interval '1 minute')) SELECT u.id,u.role FROM users u JOIN sessions s ON s.owner=u.id
  WHERE digest=$1 AND expires>now() AND enabled AND (issuer IS NOT NULL OR (SELECT local_login FROM settings))`, a.Key[:], r.UserAgent()).Scan(&a.ID, &a.Role)
	if errors.Is(err, sql.ErrNoRows) {
		err = problem{401, "login_required"}
	}
	return a, err
}

func (s *Server) admin(w http.ResponseWriter, r *http.Request, a actor) error {
	if a.Role != "Admin" {
		return problem{403, "admin_required"}
	}
	ctx := r.Context()
	switch r.Pattern {
	case "GET /api/v1/admin/users":
		return s.raw(w, r, `SELECT coalesce(json_agg(t),'[]') FROM (SELECT id,login,last_login,display_name AS name,role,enabled,issuer IS NOT NULL AS federated FROM users ORDER BY id)t`)
	case "PATCH /api/v1/admin/instance":
		var p struct {
			Title    string
			Interval int
		}
		if err := decode(r, &p); err != nil {
			return err
		}
		p.Title = strings.TrimSpace(p.Title)
		if len(p.Title) < 1 || len([]rune(p.Title)) > 32 || p.Interval < 300 || p.Interval > 86400 {
			return invalid
		}
		if _, err := s.db.ExecContext(ctx, "UPDATE settings SET title=$1,poll_seconds=$2 WHERE id=1", p.Title, p.Interval); err != nil {
			return err
		}
	default:
		id := resourceID(r)
		var p struct {
			Role    string
			Enabled *bool
		}
		if err := decode(r, &p); err != nil {
			return err
		}
		if id == a.ID || p.Enabled == nil || p.Role != "Admin" && p.Role != "User" {
			return invalid
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(61732462)"); err != nil {
			return err
		}
		var permitted bool
		if err = tx.QueryRowContext(ctx, "SELECT enabled AND role='Admin' FROM users WHERE id=$1", a.ID).Scan(&permitted); err != nil {
			return err
		}
		if !permitted {
			return problem{403, "admin_required"}
		}
		if err = tx.QueryRowContext(ctx, "UPDATE users SET role=$1,enabled=$2 WHERE id=$3 AND (issuer IS NULL OR role=$1) RETURNING id", p.Role, *p.Enabled, id).Scan(&id); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "DELETE FROM sessions WHERE owner=$1", id); err != nil {
			return err
		}
		if err = tx.Commit(); err != nil {
			return err
		}
	}
	return ok(w)
}
