package web

import (
	"database/sql"
	"errors"
	"net/http"
	"os"
	"regexp"
	"time"
)

func (s *Server) backups(w http.ResponseWriter, r *http.Request, a actor) error {
	if a.Role != "Admin" {
		return problem{403, "admin_required"}
	}
	switch r.Method {
	case "POST":
		return s.raw(w, r, `UPDATE backup_plan SET requested=true WHERE heartbeat>now()-interval '1 minute' AND NOT requested AND NOT EXISTS(SELECT FROM backup_runs WHERE status='running') RETURNING json_build_object('queued',true)`)
	case "PUT":
		var p struct{ Hours, Retain int }
		if decode(r, &p) != nil || p.Retain < 1 || p.Retain > 90 {
			return invalid
		}
		switch p.Hours {
		case 0, 6, 12, 24, 168:
		default:
			return invalid
		}
		return s.raw(w, r, `UPDATE backup_plan SET due=CASE WHEN hours<>$1 THEN now() ELSE due END,hours=$1,retain=$2 RETURNING json_build_object('ok',true)`, p.Hours, p.Retain)
	}
	_, err := os.Stat("/backups")
	return s.raw(w, r, `SELECT json_build_object('mounted',$1::boolean,'recent',EXISTS(SELECT FROM sessions WHERE digest=$2 AND expires>now()+interval '11 hours 50 minutes'),'now',now(),'plan',p,'online',heartbeat>now()-interval '1 minute','schema',(SELECT max(version) FROM schema_versions),'runs',(SELECT coalesce(json_agg(t),'[]') FROM (SELECT * FROM backup_runs ORDER BY id DESC LIMIT 100)t)) FROM backup_plan p WHERE id=1`, err == nil, a.Key[:])
}

var archiveName = regexp.MustCompile(`^rssparrow-[0-9]{8}-[0-9]{6}-v[0-9]+-[a-zA-Z0-9]+[.]dump[.]age$`)

func (s *Server) downloadBackup(w http.ResponseWriter, r *http.Request, a actor) error {
	if a.Role != "Admin" {
		return problem{403, "admin_required"}
	}
	var name string
	var size int64
	var recent bool
	err := s.db.QueryRowContext(r.Context(), `SELECT filename,bytes,EXISTS(SELECT FROM sessions WHERE digest=$2 AND expires>now()+interval '11 hours 50 minutes') FROM backup_runs WHERE id=$1 AND status='verified'`, resourceID(r), a.Key[:]).Scan(&name, &size, &recent)
	if err != nil {
		return err
	}
	if !recent {
		return problem{403, "reauthenticate"}
	}
	return sendArchive(w, r, "/backups", name, size)
}

func sendArchive(w http.ResponseWriter, r *http.Request, dir, name string, size int64) error {
	if !archiveName.MatchString(name) || size <= 0 {
		return sql.ErrNoRows
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return sql.ErrNoRows
	}
	defer root.Close()
	info, err := root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() != size {
		return sql.ErrNoRows
	}
	f, err := root.Open(name)
	if err != nil {
		return sql.ErrNoRows
	}
	defer f.Close()
	if st, e := f.Stat(); e != nil || !os.SameFile(info, st) {
		return sql.ErrNoRows
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Header().Set("Cache-Control", "private, no-store")
	// Allow large archives without extending the server timeout for other requests.
	ctl := http.NewResponseController(w)
	if e := ctl.SetWriteDeadline(time.Now().Add(30 * time.Minute)); e != nil && !errors.Is(e, http.ErrNotSupported) {
		return e
	}
	http.ServeContent(w, r, name, info.ModTime(), f)
	return nil
}
