package web

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"os"
	"strings"
)

func initialValue(key string) (string, error) {
	if f := os.Getenv(key + "_FILE"); f != "" {
		b, e := os.ReadFile(f)
		if os.IsNotExist(e) {
			return "", nil
		}
		if e != nil {
			return "", errors.New("cannot read initial admin file")
		}
		return strings.TrimRight(string(b), "\r\n"), nil
	}
	return os.Getenv(key), nil
}

func setupOpen(ctx context.Context, db interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}) (bool, error) {
	var open bool
	err := db.QueryRowContext(ctx, "SELECT NOT setup_closed AND local_login AND NOT EXISTS(SELECT FROM users WHERE role='Admin') FROM settings WHERE id=1").Scan(&open)
	return open, err
}

func (s *Server) initAdmin(ctx context.Context) error {
	switch os.Getenv("RSSPARROW_FIRST_RUN") {
	case "false":
		return nil
	case "", "true":
		// Fresh installations enter setup by default on the primary origin.
	default:
		return errors.New("invalid RSSPARROW_FIRST_RUN")
	}
	open, e := setupOpen(ctx, s.db)
	if e != nil || !open {
		return e
	}
	login, e := initialValue("RSSPARROW_ADMIN_USER")
	if e != nil {
		return e
	}
	password, e := initialValue("RSSPARROW_ADMIN_PASSWORD")
	if e != nil {
		return e
	}
	login = strings.ToLower(strings.TrimSpace(login))
	if validLogin.MatchString(login) && validNewPassword(password) {
		_, e = s.createFirst(ctx, login, password, "")
		if errors.Is(e, sql.ErrNoRows) {
			return nil
		}
		return e
	}
	s.setup = true
	return nil
}

func (s *Server) createFirst(ctx context.Context, login, password, name string) (int64, error) {
	hash, e := hashPassword([]byte(password))
	if e != nil {
		return 0, e
	}
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return 0, e
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, "LOCK TABLE users IN SHARE ROW EXCLUSIVE MODE"); e != nil {
		return 0, e
	}
	var id int64
	e = tx.QueryRowContext(ctx, `INSERT INTO users(login,verifier,role,display_name,cache_all)
 SELECT $1,$2,'Admin',$3,$4 FROM settings WHERE id=1 AND local_login AND NOT setup_closed
 AND NOT EXISTS(SELECT FROM users WHERE role='Admin') ON CONFLICT DO NOTHING RETURNING id`, login, hash, name, cacheDefault()).Scan(&id)
	if errors.Is(e, sql.ErrNoRows) {
		open, err := setupOpen(ctx, tx)
		if err != nil {
			return 0, err
		}
		if open {
			return 0, problem{409, "registration_unavailable"}
		}
	}
	if e != nil {
		return 0, e
	}
	return id, tx.Commit()
}

func (s *Server) firstAdmin(w http.ResponseWriter, r *http.Request) error {
	if !s.setup {
		return problem{403, "registration_closed"}
	}
	var p struct{ Login, Password, Name, Code string }
	if decode(r, &p) != nil {
		return invalid
	}
	p.Login = strings.ToLower(strings.TrimSpace(p.Login))
	p.Name = strings.TrimSpace(p.Name)
	if !validLogin.MatchString(p.Login) || !validDisplayName(p.Name) || !validNewPassword(p.Password) {
		return invalid
	}
	open, e := setupOpen(r.Context(), s.db)
	if e != nil {
		return e
	}
	if !open {
		return problem{403, "registration_closed"}
	}
	if s.setupCodeRequired() {
		code, e := initialValue("RSSPARROW_SETUP_CODE")
		if e != nil || len(code) < 24 || code != p.Code {
			return problem{403, "setup_code"}
		}
	}
	id, e := s.createFirst(r.Context(), p.Login, p.Password, p.Name)
	if errors.Is(e, sql.ErrNoRows) {
		return problem{403, "registration_closed"}
	}
	if e != nil {
		return e
	}
	return s.authenticate(w, r, id, authInput{})
}
func (s *Server) setupCodeRequired() bool {
	return os.Getenv("RSSPARROW_SETUP_LOOPBACK") != "127.0.0.1" || !(strings.HasPrefix(s.origin, "http://127.0.0.1:") || strings.HasPrefix(s.origin, "http://localhost:"))
}

func (s *Server) libraryOptions(w http.ResponseWriter, r *http.Request, a actor) error {
	ctx := r.Context()
	if r.Method == "GET" {
		return s.raw(w, r, `SELECT json_build_object('bytes',(SELECT coalesce(sum(octet_length(x.payload)),0) FROM article_extracts x JOIN feeds f ON f.id=x.feed WHERE f.owner=$1),'cache',cache_all,'perFeed',cache_per_feed,'address',newsletter_address,'legacy',EXISTS(SELECT FROM feeds WHERE owner=$1 AND precache)) FROM users WHERE id=$1`, a.ID)
	}
	var p struct {
		Cache   *bool
		PerFeed *int
		Address *string
	}
	if decode(r, &p) != nil || (p.Cache == nil) == (p.Address == nil) || p.PerFeed != nil && (p.Cache == nil || *p.PerFeed < 0 || *p.PerFeed > 2147483647) {
		return invalid
	}
	if p.Address != nil {
		address := strings.TrimSpace(*p.Address)
		if address != "" && !addressOK(address) {
			return invalid
		}
		if _, e := s.db.ExecContext(ctx, "UPDATE users SET newsletter_address=$1 WHERE id=$2", address, a.ID); e != nil {
			return e
		}
	} else {
		tx, e := s.db.BeginTx(ctx, nil)
		if e != nil {
			return e
		}
		defer tx.Rollback()
		if _, e = tx.ExecContext(ctx, "UPDATE users SET cache_all=$1,cache_per_feed=coalesce($3,cache_per_feed),revision=revision+1 WHERE id=$2", *p.Cache, a.ID, p.PerFeed); e != nil {
			return e
		}
		if _, e = tx.ExecContext(ctx, "UPDATE feed_subscriptions SET precache=$1 WHERE owner=$2 AND precache<>$1", *p.Cache, a.ID); e != nil {
			return e
		}
		if _, e = tx.ExecContext(ctx, `DELETE FROM article_extracts x USING feeds f WHERE x.feed=f.id AND f.owner=$1 AND NOT EXISTS (SELECT FROM preload_targets t WHERE t.id=x.article)`, a.ID); e != nil {
			return e
		}
		if e = tx.Commit(); e != nil {
			return e
		}
	}
	return ok(w)
}

func cacheDefault() bool {
	return defaultOn("RSSPARROW_PRECACHE_DEFAULT")
}
func defaultOn(key string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(key))) {
	case "false", "off", "0":
		return false
	}
	return true
}
func (s *Server) clearExtracts(w http.ResponseWriter, r *http.Request, a actor) error {
	if _, err := s.db.ExecContext(r.Context(), "DELETE FROM article_extracts x USING feeds f WHERE f.id=x.feed AND f.owner=$1", a.ID); err != nil {
		return err
	}
	return ok(w)
}
