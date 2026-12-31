package web

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"fmt"
	"html"
	"io"
	"math/big"
	"mime/multipart"
	"mime/quotedprintable"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"strings"
	"time"
)

func (s *Server) signupMail(ctx context.Context) (mailConfig, bool, error) {
	m, _, e := s.mailSettings(ctx)
	if e != nil {
		return m, false, e
	}
	if !m.Enabled {
		return m, false, nil
	}
	if !m.valid() || !strings.HasPrefix(s.origin, "https://") {
		return m, false, problem{503, "mail_unavailable"}
	}
	return m, true, nil
}
func (s *Server) mailReady(ctx context.Context) bool {
	_, ready, _ := s.signupMail(ctx)
	return ready
}

func signupDigest(challenge, code string) []byte {
	return deviceHash("signup-code/" + challenge + "/" + code)
}

func (s *Server) sendSignupCode(w http.ResponseWriter, r *http.Request, address string) error {
	ctx := r.Context()
	email := strings.ToLower(strings.TrimSpace(address))
	if !addressOK(email) {
		return invalid
	}
	var open bool
	if e := s.db.QueryRowContext(ctx, "SELECT local_login AND signup AND EXISTS(SELECT FROM users WHERE role='Admin') FROM settings").Scan(&open); e != nil || !open {
		return problem{403, "registration_closed"}
	}
	m, ready, e := s.signupMail(ctx)
	if e != nil || !ready {
		return problem{503, "mail_unavailable"}
	}
	if !s.limit43(ctx, "signup-peer/"+peer43(r), 5) || !s.limit43(ctx, "mail/"+email, 2) || !s.limit43(ctx, "signup-total", 15) {
		return problem{429, "try_later"}
	}
	n, e := rand.Int(rand.Reader, big.NewInt(1000000))
	if e != nil {
		return e
	}
	code := fmt.Sprintf("%06d", n.Int64())
	challenge := rand.Text()
	digest := signupDigest(challenge, code)
	_, e = s.db.ExecContext(ctx, `INSERT INTO access_links(kind,address,digest,expires) VALUES('signup-code',$1,$2,now()+interval '10 minutes')
 ON CONFLICT(kind,address) DO UPDATE SET digest=excluded.digest,expires=excluded.expires`, email, digest)
	if e != nil {
		return e
	}
	msg := verificationMessage(email, code, s.origin+s.home()+"#account=verify."+challenge)
	delivery, cancel := context.WithTimeout(ctx, 22*time.Second)
	defer cancel()
	if m.submitType(delivery, msg, nil, "verification") != nil {
		_, _ = s.db.Exec("DELETE FROM access_links WHERE kind='signup-code' AND digest=$1", digest)
		return problem{502, "delivery_failed"}
	}
	return jsonOut(w, map[string]string{"challenge": challenge})
}

func (s *Server) redeemSignupCode(ctx context.Context, challenge, code string) (string, error) {
	if len(challenge) != 26 || len(code) != 6 || strings.Trim(code, "0123456789") != "" {
		return "", invalid
	}
	// Commit the attempt independently, even if the following transaction fails.
	var n int
	e := s.db.QueryRowContext(ctx, `INSERT INTO request_limits(bucket,attempts,until_at) VALUES($1,1,now()+interval '11 minutes')
 ON CONFLICT(bucket) DO UPDATE SET attempts=request_limits.attempts+1 RETURNING attempts`, deviceHash("verify/"+challenge)).Scan(&n)
	if e != nil {
		return "", e
	}
	if n > 5 {
		return "", problem{429, "try_later"}
	}
	token := rand.Text()
	var id int64
	e = s.db.QueryRowContext(ctx, `WITH consumed AS (
 DELETE FROM access_links WHERE digest=$1 AND kind='signup-code' AND expires>now()
 AND (SELECT local_login AND signup FROM settings) RETURNING address)
 INSERT INTO access_links(kind,address,digest,expires)
 SELECT 'signup',address,$2,now()+interval '10 minutes' FROM consumed
 ON CONFLICT(kind,address) DO UPDATE SET digest=excluded.digest,expires=excluded.expires RETURNING id`, signupDigest(challenge, code), deviceHash(token)).Scan(&id)
	if e == sql.ErrNoRows {
		return "", invalid
	}
	if e != nil {
		return "", e
	}
	return token, nil
}

type registrationInfo struct {
	Operator string `json:"operator"`
	Contact  string `json:"contact"`
	Notice   string `json:"notice"`
	Legal    string `json:"legal"`
	Privacy  string `json:"privacy"`
}

func signupInfo() registrationInfo {
	get := func(key string) string { return strings.TrimSpace(os.Getenv("RSSPARROW_SIGNUP_" + key)) }
	safe := func(key string) string {
		v := get(key)
		u, e := url.Parse(v)
		if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
			return ""
		}
		return v
	}
	contact := get("CONTACT")
	if !addressOK(contact) {
		contact = ""
	}
	return registrationInfo{get("OPERATOR"), contact, get("NOTICE"), safe("LEGAL"), safe("PRIVACY")}
}
func verificationMessage(email, code, link string) *envelope {
	body := "Your RSSparrow verification code is " + code + ".\n\nEnter this code within 10 minutes to create your account.\n" + link + "\n\nNever share this code. If you did not request it, ignore this email.\n"
	return &envelope{To: email, Subject: code + " is your RSSparrow verification code", Body: body}
}
func verificationHTML(msg *envelope) string {
	esc := html.EscapeString
	code := esc(strings.Fields(msg.Subject)[0])
	link := esc(strings.Split(msg.Body, "\n")[3])
	return `<!doctype html><html lang="en"><head><meta name="viewport" content="width=device-width, initial-scale=1"><title>Verify your email</title></head>
<body style="margin:0;background:#f1f5fb;color:#142942;font:16px/1.5 -apple-system,BlinkMacSystemFont,Arial,sans-serif">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0"><tr><td align="center" style="padding:32px 12px">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="max-width:508px;text-align:center">
<tr><td style="padding:0 0 22px;font-size:25px;font-weight:800;letter-spacing:-1px"><img width="44" height="44" alt="" src="cid:classic@rssparrow.app" style="vertical-align:middle;margin-right:8px">RSSparrow</td></tr>
<tr><td style="background:#fff;border:1px solid #dfe8f3;border-radius:22px;padding:34px 7% 26px;box-shadow:0 6px 20px #182f5108">
<h1 style="font-size:26px;letter-spacing:-.8px;line-height:1.22;margin:0 0 12px">Verify your email</h1>
<p style="color:#485d76;margin:0 auto 24px;max-width:340px">Your RSSparrow verification code is</p>
<div style="background:#eef6ff;border:1px solid #d8eaff;border-radius:16px;padding:20px 0 16px">
<div dir="ltr" style="font:bold 36px/1.2 Menlo,Consolas,monospace;letter-spacing:5px;padding-left:5px;user-select:all;white-space:nowrap;color:#114f99">` + code + `</div>
<div style="font-size:13px;color:#425e7e;margin-top:8px">Single use &nbsp;·&nbsp; Expires in 10 minutes</div></div>
<p style="margin:24px 0"><a style="display:inline-block;background:#155eb5;color:#fff;text-decoration:none;padding:13px 22px;border-radius:12px;font-weight:600" href="` + link + `">Enter verification code</a></p>
<p style="margin:0;border-top:1px solid #e6edf6;padding-top:20px;color:#53657d;font-size:14px">Never share your code. If you didn’t request an account, you can safely ignore this email.</p>
</td></tr></table></td></tr></table></body></html>`
}
func writeBrandedHTML(alt *multipart.Writer, msg *envelope) error {
	img, err := assets.ReadFile("static/classic-mail.png")
	if err != nil {
		return err
	}
	var buf strings.Builder
	related := multipart.NewWriter(&buf)
	htmlPart, err := related.CreatePart(textproto.MIMEHeader{"Content-Type": {"text/html; charset=UTF-8"}, "Content-Transfer-Encoding": {"quoted-printable"}})
	if err != nil {
		return err
	}
	qp := quotedprintable.NewWriter(htmlPart)
	if _, err = io.WriteString(qp, verificationHTML(msg)); err != nil {
		return err
	}
	if err = qp.Close(); err != nil {
		return err
	}
	imagePart, err := related.CreatePart(textproto.MIMEHeader{"Content-Type": {"image/png"}, "Content-Id": {"<classic@rssparrow.app>"}, "Content-Disposition": {`inline; filename="classic-sparrow.png"`}, "Content-Transfer-Encoding": {"base64"}})
	if err != nil {
		return err
	}
	for len(img) > 0 {
		n := min(len(img), 57)
		if _, err = io.WriteString(imagePart, base64.StdEncoding.EncodeToString(img[:n])+"\r\n"); err != nil {
			return err
		}
		img = img[n:]
	}
	if err = related.Close(); err != nil {
		return err
	}
	part, err := alt.CreatePart(textproto.MIMEHeader{"Content-Type": {`multipart/related; type="text/html"; boundary="` + related.Boundary() + `"`}})
	if err != nil {
		return err
	}
	_, err = io.WriteString(part, buf.String())
	return err
}
