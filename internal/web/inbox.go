package web

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

type inboxConfig struct {
	Host, User, Password, Folder string
	Port                         int
	Active                       bool
}

func (c inboxConfig) valid() bool {
	return c.Host != "" && len(c.Host) <= 253 && !strings.ContainsAny(c.Host, " /@:\t") && c.Port > 0 && c.Port <= 65535 &&
		c.User != "" && c.Password != "" && c.Folder != "" && len(c.Folder) <= 255 && len(c.User) <= 320 && len(c.Password) <= 2048 && !strings.ContainsAny(c.Host+c.User+c.Password+c.Folder, "\r\n\x00")
}
func managedInbox(owner int64) bool {
	return os.Getenv("RSSPARROW_IMAP_HOST") != "" && os.Getenv("RSSPARROW_IMAP_OWNER") == strconv.FormatInt(owner, 10)
}
func inboxLabel(owner int64) string { return fmt.Sprintf("imap/%d", owner) }
func loadInbox(owner int64, data []byte) (inboxConfig, error) {
	c := inboxConfig{Port: 993, Folder: "INBOX"}
	if managedInbox(owner) {
		if len(data) > 0 && !strings.HasPrefix(string(data), "env:") {
			return c, invalid
		}
		c.Host = os.Getenv("RSSPARROW_IMAP_HOST")
		c.User = os.Getenv("RSSPARROW_IMAP_USER")
		if f := os.Getenv("RSSPARROW_IMAP_FOLDER"); f != "" {
			c.Folder = f
		}
		if p := os.Getenv("RSSPARROW_IMAP_PORT"); p != "" {
			c.Port, _ = strconv.Atoi(p)
		}
		b, e := os.ReadFile(os.Getenv("RSSPARROW_IMAP_PASSWORD_FILE"))
		if e != nil {
			return c, e
		}
		c.Password = strings.TrimRight(string(b), "\r\n")
		c.Active = true
	} else if len(data) > 0 && !strings.HasPrefix(string(data), "env:") {
		if e := readShare(inboxLabel(owner), data, &c); e != nil {
			return c, e
		}
	}
	return c, nil
}

type inboxResult struct {
	Stamp                      int64
	Status                     string
	Imported, Skipped, Invalid int
}

func (s *Server) newsletterInbox(w http.ResponseWriter, r *http.Request, a actor) error {
	ctx := r.Context()
	if r.URL.Path == "/api/v1/newsletter-inbox" {
		return s.raw(w, r, "SELECT json_build_object('active',coalesce(active,false),'history',coalesce(history,'[]')) FROM (SELECT 1) x LEFT JOIN inboxes ON owner=$1", a.ID)
	}
	if a.Role != "Admin" {
		return problem{403, "admin_required"}
	}
	owner := resourceID(r)
	var data []byte
	var history json.RawMessage
	var address string
	var rev int64
	if e := s.db.QueryRowContext(ctx, "SELECT i.config,coalesce(i.history,'[]'),u.newsletter_address,coalesce(i.revision,0) FROM users u LEFT JOIN inboxes i ON i.owner=u.id WHERE u.id=$1 AND u.enabled", owner).Scan(&data, &history, &address, &rev); e != nil {
		return e
	}
	c, e := loadInbox(owner, data)
	if e != nil {
		return problem{503, "imap_config"}
	}
	if r.Method == "GET" {
		stored := c.Password != ""
		c.Password = ""
		return jsonOut(w, map[string]any{"config": c, "stored": stored, "managed": managedInbox(owner), "address": address, "history": history})
	}
	if r.Method == "PATCH" {
		if managedInbox(owner) {
			return problem{409, "managed"}
		}
		var n inboxConfig
		if decode(r, &n) != nil {
			return invalid
		}
		same := n.Host == c.Host && n.User == c.User && n.Port == c.Port
		if same && n.Password == "" {
			n.Password = c.Password
		}
		if !n.valid() {
			return invalid
		}
		enc, e := sealShare(inboxLabel(owner), n)
		if e != nil {
			return problem{503, "app_encryption_key"}
		}
		e = s.db.QueryRowContext(ctx, `INSERT INTO inboxes(owner,config,active) VALUES($1,$2,$3)
 ON CONFLICT(owner) DO UPDATE SET config=$2,active=$3,revision=inboxes.revision+1,
 last_uid=CASE WHEN $4 THEN inboxes.last_uid ELSE 0 END,due=now()
 WHERE inboxes.revision=$5 AND coalesce(inboxes.busy_until<=now(),true) RETURNING owner`, owner, enc, n.Active, same && n.Folder == c.Folder, rev).Scan(&owner)
		if e == sql.ErrNoRows {
			return problem{409, "imap_busy"}
		}
		if e != nil {
			return e
		}
		return ok(w)
	}
	if !c.valid() {
		return invalid
	}
	test := strings.HasSuffix(r.URL.Path, "/test")
	if !test && !c.Active {
		return problem{409, "imap_disabled"}
	}
	result, e := s.runInbox(ctx, owner, test, false)
	if e != nil {
		return e
	}
	return jsonOut(w, result)
}

func PollInboxes(ctx context.Context, db *sql.DB) {
	s := Server{db: db}
	_, _ = db.ExecContext(ctx, "UPDATE inboxes SET active=false WHERE substring(config from 1 for 4)='env:'::bytea")
	if id, e := strconv.ParseInt(os.Getenv("RSSPARROW_IMAP_OWNER"), 10, 64); e == nil && managedInbox(id) {
		// A change of operator-managed folder resets the cursor without storing credentials.
		c, e := loadInbox(id, nil)
		if e == nil && c.valid() {
			key := []byte(fmt.Sprintf("env:%x", sha256.Sum256([]byte(fmt.Sprintf("%s:%d\x00%s\x00%s", c.Host, c.Port, c.User, c.Folder)))))
			_, _ = db.ExecContext(ctx, `INSERT INTO inboxes(owner,config,active) SELECT id,$2,true FROM users WHERE id=$1
 ON CONFLICT(owner) DO UPDATE SET active=true,last_uid=CASE WHEN inboxes.config=$2 THEN inboxes.last_uid ELSE 0 END, config=$2 WHERE substring(inboxes.config from 1 for 4)='env:'::bytea`, id, key)
		}
	}
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	var clean time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if time.Now().After(clean) {
				_, _ = db.ExecContext(ctx, "UPDATE sharing_events SET retry=NULL WHERE retry IS NOT NULL AND created<=now()-interval '24 hours'")
				clean = time.Now().Add(time.Hour)
			}
			var owner int64
			if db.QueryRowContext(ctx, "SELECT owner FROM inboxes JOIN users ON users.id=owner WHERE active AND enabled AND due<=now() AND coalesce(busy_until<=now(),true) ORDER BY due LIMIT 1").Scan(&owner) == nil {
				_, _ = s.runInbox(ctx, owner, false, true)
			}
		}
	}
}
func (s *Server) runInbox(parent context.Context, owner int64, test, scheduled bool) (inboxResult, error) {
	ctx, cancel := context.WithTimeout(parent, 18*time.Second)
	defer cancel()
	res := inboxResult{Stamp: time.Now().Unix(), Status: "config"}
	var data []byte
	var uid, validity uint32
	var address string
	e := s.db.QueryRowContext(ctx, `UPDATE inboxes i SET busy_until=now()+interval '45 seconds'
 FROM users u WHERE u.id=i.owner AND u.enabled AND i.owner=$1 AND (i.active OR $2) AND (i.due<=now() OR NOT $3)
 AND coalesce(i.busy_until<=now(),true) RETURNING i.config,i.last_uid,i.validity,u.newsletter_address`, owner, test, scheduled).Scan(&data, &uid, &validity, &address)
	if e == sql.ErrNoRows {
		return res, problem{409, "imap_busy"}
	}
	if e != nil {
		return res, e
	}
	c, e := loadInbox(owner, data)
	if e == nil && c.valid() {
		res.Status = "connect"
		conn, e := (&tls.Dialer{Config: &tls.Config{ServerName: c.Host, MinVersion: tls.VersionTLS12}}).DialContext(ctx, "tcp", net.JoinHostPort(c.Host, strconv.Itoa(c.Port)))
		if e == nil {
			stop := context.AfterFunc(ctx, func() { conn.Close() })
			res.Status = readInbox(conn, c, test, &uid, &validity, func(b []byte) bool {
				in, e := parseLetter(b, address)
				if e != nil {
					res.Invalid++
					return true
				}
				if in.Subject == "" {
					res.Skipped++
					return true
				}
				saved, e := s.saveLetter(ctx, owner, in)
				if e != nil {
					return false
				}
				if saved {
					res.Imported++
				} else {
					res.Skipped++
				}
				return true
			})
			stop()
		}
	}
	b, _ := json.Marshal(res)
	finish, done := context.WithTimeout(context.Background(), 4*time.Second)
	defer done()
	_, e = s.db.ExecContext(finish, `UPDATE inboxes SET busy_until=NULL,due=CASE WHEN $5 THEN due ELSE now()+interval '5 minutes' END,
 last_uid=$2,validity=$3,history=jsonb_build_array($4::jsonb)||(history-19) WHERE owner=$1`, owner, uid, validity, string(b), test)
	return res, e
}

func readInbox(conn net.Conn, c inboxConfig, test bool, last, validity *uint32, consume func([]byte) bool) string {
	client := imapclient.New(conn, nil)
	defer client.Close()
	if client.Login(c.User, c.Password).Wait() != nil {
		return "login"
	}
	box, e := client.Select(c.Folder, &imap.SelectOptions{ReadOnly: true}).Wait()
	if e != nil || box.UIDValidity == 0 {
		return "folder"
	}
	if test {
		return "tested"
	}
	if box.UIDValidity != *validity {
		*last = 0
		*validity = box.UIDValidity
	}
	if box.NumMessages == 0 || box.UIDNext != 0 && uint64(box.UIDNext) <= uint64(*last)+1 {
		return "ok"
	}
	var seq imap.SeqSet
	start := uint32(1)
	if *last == 0 && box.NumMessages > 25 {
		start = box.NumMessages - 24
	}
	seq.AddRange(start, box.NumMessages)
	criteria := imap.SearchCriteria{SeqNum: []imap.SeqSet{seq}}
	if *last > 0 {
		var ids imap.UIDSet
		ids.AddRange(imap.UID(*last)+1, 0)
		criteria.UID = []imap.UIDSet{ids}
	}
	matches, e := client.UIDSearch(&criteria, nil).Wait()
	if e != nil {
		return "search"
	}
	ids := matches.AllUIDs()
	for _, id := range ids[:min(25, len(ids))] {
		if uint32(id) <= *last {
			continue
		}
		part := &imap.FetchItemBodySection{Peek: true, Partial: &imap.SectionPartial{Size: 2000001}}
		items, e := client.Fetch(imap.UIDSetNum(id), &imap.FetchOptions{UID: true, BodySection: []*imap.FetchItemBodySection{part}}).Collect()
		if e != nil || len(items) != 1 || items[0].UID != id {
			return "fetch"
		}
		raw := items[0].FindBodySection(part)
		if raw == nil {
			return "fetch"
		}
		if len(raw) > 2000000 {
			raw = nil
		}
		if !consume(raw) {
			return "store"
		}
		*last = uint32(id)
	}
	return "ok"
}
