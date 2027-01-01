package web

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

const instapaperService = "instapaper-v2"

type instapaperClient struct {
	ClientID, ClientSecret string
	Revision               int64 `json:"-"`
}

type instapaperLink struct {
	ID              int64
	Username, Token string
	Revision        int64  `json:"-"`
	Ciphertext      []byte `json:"-"`
}

// The service, owner and application revision are authenticated together.
// Tokens never enter preferences, portable exports, or browser storage.
func instapaperLabel(owner, revision int64) string {
	return fmt.Sprintf("%s/link/%d/%d", instapaperService, owner, revision)
}

func (s *Server) setInstapaperApp(ctx context.Context, clientID, secret string) error {
	enc, err := sealShare(instapaperService+"/client", instapaperClient{ClientID: clientID, ClientSecret: secret})
	if err != nil {
		return problem{503, "storage_key"}
	}
	res, err := s.db.ExecContext(ctx, "INSERT INTO sharing_apps(service,config) VALUES($1,$2) ON CONFLICT DO NOTHING", instapaperService, enc)
	if err != nil {
		return err
	}
	if count, err := res.RowsAffected(); err != nil || count != 1 {
		return problem{409, "already_configured"}
	}
	return nil
}

func (s *Server) instapaperApp(ctx context.Context) (instapaperClient, error) {
	var app instapaperClient
	var enc []byte
	err := s.db.QueryRowContext(ctx, "SELECT revision,config FROM sharing_apps WHERE service=$1", instapaperService).Scan(&app.Revision, &enc)
	if err == nil {
		err = readShare(instapaperService+"/client", enc, &app)
	}
	return app, err
}

func (s *Server) instapaperLink(ctx context.Context, owner int64) (instapaperLink, error) {
	var link instapaperLink
	err := s.db.QueryRowContext(ctx, `SELECT a.revision,l.credential FROM sharing_apps a
 JOIN sharing_links l ON l.app=a.revision JOIN users u ON u.id=l.owner
 WHERE a.service=$1 AND l.owner=$2 AND u.enabled`, instapaperService, owner).Scan(&link.Revision, &link.Ciphertext)
	if err == nil {
		err = readShare(instapaperLabel(owner, link.Revision), link.Ciphertext, &link)
	}
	return link, err
}

func writeInstapaperLink(ctx context.Context, tx *sql.Tx, owner int64, link instapaperLink) error {
	ciphertext, err := sealShare(instapaperLabel(owner, link.Revision), link)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO sharing_links(owner,app,credential) VALUES($1,$2,$3)
 ON CONFLICT(owner,app) DO UPDATE SET credential=excluded.credential,connected=now()`, owner, link.Revision, ciphertext)
	if err != nil {
		return err
	}
	// A new grant may be for a different account. Never carry pending saves over.
	if _, err = tx.ExecContext(ctx, "DELETE FROM instapaper_sync WHERE owner=$1", owner); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO instapaper_sync(owner,app) VALUES($1,$2)", owner, link.Revision)
	return err
}

// A delayed 401 must never clear credentials from a newer connection.
func (s *Server) expireInstapaper(ctx context.Context, owner int64, link instapaperLink) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM sharing_links WHERE owner=$1 AND app=$2 AND credential=$3", owner, link.Revision, link.Ciphertext)
	return err
}

func (s *Server) configureInstapaper(w http.ResponseWriter, r *http.Request, a actor) error {
	if a.Role != "Admin" {
		return problem{403, "admin_required"}
	}
	if r.Method == http.MethodDelete {
		var p struct{ Revision int64 }
		if decode(r, &p) != nil || p.Revision <= 0 {
			return invalid
		}
		// The foreign keys invalidate all outstanding flows and grants for this revision.
		res, err := s.db.ExecContext(r.Context(), "DELETE FROM sharing_apps WHERE service=$1 AND revision=$2", instapaperService, p.Revision)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n != 1 {
			return problem{409, "configuration_changed"}
		}
		return ok(w)
	}
	var p struct{ ClientID, ClientSecret string }
	if decode(r, &p) != nil {
		return invalid
	}
	p.ClientID = strings.TrimSpace(p.ClientID)
	p.ClientSecret = strings.TrimSpace(p.ClientSecret)
	for _, value := range []string{p.ClientID, p.ClientSecret} {
		if len(value) == 0 || len(value) > 1024 || strings.ContainsAny(value, " \t\r\n\x00") {
			return invalid
		}
	}
	if err := s.setInstapaperApp(r.Context(), p.ClientID, p.ClientSecret); err != nil {
		return err
	}
	return ok(w)
}

func (s *Server) instapaperStatus(w http.ResponseWriter, r *http.Request, a actor) error {
	ctx := r.Context()
	_, keyErr := appEncryptionKey()
	app, err := s.instapaperApp(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) && app.Revision == 0 {
		return err
	}
	storage := keyErr == nil && (err == nil || errors.Is(err, sql.ErrNoRows))
	out := map[string]any{"configured": app.Revision != 0, "connected": false, "username": "", "storage": storage,
		"admin": a.Role == "Admin", "callback": s.instapaperReturnURL()}
	if a.Role == "Admin" {
		var n int
		if app.Revision != 0 {
			if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM sharing_links WHERE app=$1", app.Revision).Scan(&n); err != nil {
				return err
			}
		}
		out["revision"], out["connections"] = app.Revision, n
	}
	if app.Revision != 0 {
		link, err := s.instapaperLink(ctx, a.ID)
		if err == nil && link.Revision == app.Revision {
			out["connected"], out["username"] = true, link.Username
			status, e := s.instapaperProgress(ctx, a.ID)
			if e != nil {
				return e
			}
			out["sync"] = status
		} else if err != nil && !errors.Is(err, sql.ErrNoRows) {
			if link.Revision == 0 {
				return err
			}
			// Preserve the ability to disconnect even if the storage key was lost.
			out["connected"], out["storage"] = true, false
		}
	}
	return jsonOut(w, out)
}

func (s *Server) disconnectInstapaper(w http.ResponseWriter, r *http.Request, a actor) error {
	ctx := r.Context()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Serialize with the final token write. Deleting the flow also cancels a
	// code exchange that is currently waiting for an upstream response.
	for _, q := range []string{
		"DELETE FROM sharing_flows WHERE owner=$1 AND app=(SELECT revision FROM sharing_apps WHERE service=$2)",
		"DELETE FROM sharing_links WHERE owner=$1 AND app=(SELECT revision FROM sharing_apps WHERE service=$2)",
	} {
		if _, err = tx.ExecContext(ctx, q, a.ID, instapaperService); err != nil {
			return err
		}
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	return ok(w)
}
