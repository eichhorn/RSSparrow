package web

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

const readerBase = "/api/greader.php"

func deviceHash(value string) []byte {
	h := sha256.Sum256([]byte(value))
	return h[:]
}

func (s *Server) devices(w http.ResponseWriter, r *http.Request, a actor) error {
	ctx := r.Context()
	switch r.Method {
	case "POST", "PATCH":
		var data struct {
			Name, Client, Access string
			Days                 int
			Rich                 bool
		}
		if decode(r, &data) != nil {
			return invalid
		}
		name := strings.TrimSpace(data.Name)
		if name == "" || len(name) > 120 || strings.ContainsAny(name, "\r\n\x00") {
			return invalid
		}
		if data.Client == "" {
			data.Client = "other"
		}
		switch data.Client {
		case "other", "reeder", "netnewswire", "readkit":
		default:
			return invalid
		}
		if data.Access == "" && r.Method == "POST" {
			data.Access = "flags"
		}
		switch data.Access {
		case "read", "flags", "manage":
		default:
			return invalid
		}
		if data.Days < 0 || data.Days > 3650 {
			return invalid
		}
		if r.Method == "PATCH" {
			if data.Days != 0 {
				return invalid
			}
			var id int64
			err := s.db.QueryRowContext(ctx, `UPDATE sync_devices SET name=$3,client=$4,access_level=$5,rich=$6
   WHERE owner=$1 AND id=$2 AND (expires_at IS NULL OR expires_at>now()) RETURNING id`, a.ID, resourceID(r), name, data.Client, data.Access, data.Rich).Scan(&id)
			if errors.Is(err, sql.ErrNoRows) {
				return problem{404, "device_missing"}
			}
			if err != nil {
				return err
			}
			s.audit(a.ID, "reader.update", id, true)
			return ok(w)
		}
		password := hex.EncodeToString(randomDeviceBytes())
		token := readerToken(password)
		var id int64
		err := s.db.QueryRowContext(ctx, `INSERT INTO sync_devices(owner,name,verifier,token_hash,client,access_level,rich,expires_at)
 SELECT id,$2,$3,$4,$5,$6,$7,now()+nullif($8::int,0)*interval '1 day' FROM users WHERE id=$1 AND enabled AND (issuer IS NOT NULL OR (SELECT local_login FROM settings)) AND (SELECT count(*) FROM sync_devices WHERE owner=$1)<32 RETURNING id`, a.ID, name, deviceHash(password), deviceHash(token), data.Client, data.Access, data.Rich, data.Days).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return problem{409, "device_limit"}
		}
		if err != nil {
			return err
		}
		s.audit(a.ID, "reader.create", id, true)
		w.Header().Set("Cache-Control", "no-store")
		return jsonOut(w, map[string]any{"id": id, "password": password})
	case "DELETE":
		res, err := s.db.ExecContext(ctx, "DELETE FROM sync_devices WHERE owner=$1 AND id=$2", a.ID, resourceID(r))
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			s.audit(a.ID, "reader.revoke", resourceID(r), true)
		}
		return ok(w)
	default:
		return s.raw(w, r, `SELECT json_build_object('url',$2::text,'username',(SELECT reader_username FROM users WHERE id=$1),'cache',(SELECT cache_all FROM users WHERE id=$1),
 'devices',coalesce(json_agg(json_build_object('id',id,'name',name,'created',created,'used',last_used,'client',client,'access',access_level,'rich',rich,
 'expires',expires_at,'expired',coalesce(expires_at<=now(),false),'sync',last_sync,'error',last_error,'failed',error_at) ORDER BY id DESC),'[]'))
 FROM sync_devices WHERE owner=$1`, a.ID, s.baseURL()+readerBase)
	}
}

func randomDeviceBytes() []byte {
	b := make([]byte, 32)
	rand.Read(b)
	return b
}

func readerToken(password string) string {
	return hex.EncodeToString(deviceHash("reader-token:" + password))
}

func (s *Server) readerLogin(w http.ResponseWriter, r *http.Request) error {
	if r.Method != "POST" || r.URL.Query().Has("Passwd") {
		return invalid
	}
	password := r.PostForm.Get("Passwd")
	username := strings.ToLower(r.PostForm.Get("Email"))
	var id int64
	if len(password) != 64 {
		return readerDenied
	}
	err := s.db.QueryRowContext(r.Context(), `UPDATE sync_devices d SET last_used=now()
 FROM users u WHERE u.id=d.owner AND u.enabled AND (u.issuer IS NOT NULL OR (SELECT local_login FROM settings)) AND u.reader_username=$1 AND d.verifier=$2 AND (d.expires_at IS NULL OR d.expires_at>now()) RETURNING d.id`, username, deviceHash(password)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return readerDenied
	}
	if err != nil {
		return err
	}
	token := readerToken(password)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, err = fmt.Fprintf(w, "SID=%s\nLSID=null\nAuth=%s\n", token, token)
	return err
}
