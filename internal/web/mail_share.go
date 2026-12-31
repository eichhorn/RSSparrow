package web

import (
	"context"
	"errors"
	"fmt"
	"html"
	"io"
	"mime/multipart"
	"mime/quotedprintable"
	"net/http"
	"net/textproto"
	"strings"
	"time"
)

type mailOptions struct {
	Personal  bool   `json:"personal"`
	Signature string `json:"signature"`
}

func (s *Server) mailProfile(w http.ResponseWriter, r *http.Request, a actor) error {
	var o mailOptions
	if decode(r, &o) != nil || len(o.Signature) > 1000 || strings.ContainsRune(o.Signature, 0) {
		return invalid
	}
	if _, e := s.db.ExecContext(r.Context(), "UPDATE users SET mail_personal=$2,mail_signature=$3 WHERE id=$1", a.ID, o.Personal, strings.TrimSpace(o.Signature)); e != nil {
		return e
	}
	return ok(w)
}
func eventKey(owner, id int64, kind string) string {
	return fmt.Sprintf("mail/%d/%d/%s", owner, id, kind)
}
func (s *Server) mailStatus(w http.ResponseWriter, r *http.Request, a actor, ready bool, reason string) error {
	var out struct {
		mailOptions
		Enabled    bool     `json:"enabled"`
		Reason     string   `json:"reason"`
		Reply      string   `json:"reply"`
		Recipients []string `json:"recipients"`
	}
	out.Enabled = ready
	out.Reason = reason
	if e := s.db.QueryRowContext(r.Context(), "SELECT mail_personal,mail_signature,coalesce(verified_email,'') FROM users WHERE id=$1", a.ID).Scan(&out.Personal, &out.Signature, &out.Reply); e != nil {
		return e
	}
	rows, e := s.db.QueryContext(r.Context(), "SELECT id,recipient FROM sharing_events WHERE owner=$1 AND service='mail' AND recipient IS NOT NULL AND status='accepted' ORDER BY id DESC LIMIT 50", a.ID)
	if e != nil {
		return e
	}
	defer rows.Close()
	seen := map[string]bool{}
	for rows.Next() {
		var id int64
		var b []byte
		var v string
		if e := rows.Scan(&id, &b); e != nil {
			return e
		}
		if readShare(eventKey(a.ID, id, "to"), b, &v) == nil && !seen[v] {
			out.Recipients = append(out.Recipients, v)
			seen[v] = true
		}
	}
	if e := rows.Err(); e != nil {
		return e
	}
	return jsonOut(w, out)
}
func (s *Server) retryMail(w http.ResponseWriter, r *http.Request, a actor) error {
	var b []byte
	var article int64
	var msg envelope
	id := resourceID(r)
	if err := s.db.QueryRowContext(r.Context(), `SELECT e.retry,e.article FROM sharing_events e JOIN articles a ON a.id=e.article AND a.owner=e.owner
 WHERE e.id=$1 AND e.owner=$2 AND e.service='mail' AND e.retry IS NOT NULL AND e.created>now()-interval '24 hours'`, id, a.ID).Scan(&b, &article); err != nil {
		return err
	}
	if readShare(eventKey(a.ID, id, "retry"), b, &msg) != nil {
		return invalid
	}
	return jsonOut(w, map[string]any{"article": article, "message": msg})
}
func (s *Server) sendArticle(ctx context.Context, owner, event int64, m mailConfig, msg envelope) error {
	var personal bool
	var name, signature, email string
	if e := s.db.QueryRowContext(ctx, "SELECT mail_personal,display_name,mail_signature,coalesce(verified_email,'') FROM users WHERE id=$1", owner).Scan(&personal, &name, &signature, &email); e != nil {
		return e
	}
	if personal {
		if name != "" && !strings.ContainsAny(name, "\r\n") {
			m.Name = name + " · " + m.Name
		}
		if addressOK(email) {
			m.Reply = email
		}
	}
	draft := msg
	if signature != "" {
		msg.Body += "\n\n—\n" + signature
	}
	err := m.submitType(ctx, &msg, nil, "alternative")
	status, code := "accepted", ""
	var retry, recipient []byte
	if err != nil {
		code = smtpCode(err)
		status = "rejected"
		var stage *smtpFailure
		if errors.As(err, &stage) && stage.stage == "data" {
			status = "unknown"
		}
		retry, _ = sealShare(eventKey(owner, event, "retry"), draft)
	} else {
		recipient, _ = sealShare(eventKey(owner, event, "to"), msg.To)
	}
	finish, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, e := s.db.ExecContext(finish, "UPDATE sharing_events SET status=$2,failure=$3,recipient=$4,retry=$5 WHERE id=$1", event, status, code, recipient, retry)
	if err != nil {
		return problem{502, code}
	}
	return e
}
func articleMIME(dst io.Writer, msg *envelope) error {
	return writeAlternative(dst, msg, false)
}
func writeAlternative(dst io.Writer, msg *envelope, verification bool) error {
	multi := multipart.NewWriter(dst)
	if _, e := fmt.Fprintf(dst, "MIME-Version: 1.0\r\nContent-Type: multipart/alternative; boundary=%q\r\n\r\n", multi.Boundary()); e != nil {
		return e
	}
	for _, kind := range []string{"plain", "html"} {
		if kind == "html" && verification {
			if err := writeBrandedHTML(multi, msg); err != nil {
				return err
			}
			continue
		}
		part, e := multi.CreatePart(textproto.MIMEHeader{"Content-Type": {"text/" + kind + "; charset=UTF-8"}, "Content-Transfer-Encoding": {"quoted-printable"}})
		if e != nil {
			return e
		}
		body := msg.Body
		if kind == "html" {
			lines := strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
			for i, line := range lines {
				safe := html.EscapeString(line)
				if (strings.HasPrefix(line, "https://") || strings.HasPrefix(line, "http://")) && !strings.ContainsAny(line, " \t\r") {
					safe = `<a style="color:#1763ae" href="` + safe + `">` + safe + `</a>`
				}
				lines[i] = safe
			}
			body = `<!doctype html><html><head><meta name="viewport" content="width=device-width, initial-scale=1"></head><body style="margin:0;background:#f2f5f8;color:#182538;font:16px/1.6 system-ui,sans-serif"><main style="max-width:600px;margin:20px auto;background:white;padding:6%;overflow-wrap:anywhere"><strong style="color:#1763ae">RSSparrow</strong><h1 style="font-size:23px;line-height:1.3">` + html.EscapeString(msg.Subject) + `</h1>` + strings.Join(lines, "<br>") + `</main></body></html>`
		}
		enc := quotedprintable.NewWriter(part)
		if _, e = io.WriteString(enc, body); e != nil {
			return e
		}
		if e = enc.Close(); e != nil {
			return e
		}
	}
	return multi.Close()
}
