package web

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"os"
	"strconv"
	"strings"
	"time"
)

type mailConfig struct {
	Enabled                           bool
	Host                              string
	Port                              int
	Mode                              string
	User, Password, From, Name, Reply string
}
type envelope struct{ To, Subject, Body string }

func addressOK(s string) bool {
	a, e := mail.ParseAddress(s)
	return e == nil && a.Address == s && len(s) <= 254 && !strings.ContainsAny(s, "\r\n<>")
}
func (m mailConfig) valid() bool {
	return m.Host != "" && len(m.Host) <= 253 && !strings.ContainsAny(m.Host, " /\r\n\t@:") && m.Port > 0 && m.Port <= 65535 && (m.Mode == "tls" || m.Mode == "starttls") && addressOK(m.From) && (m.Reply == "" || addressOK(m.Reply)) && len(m.Name) <= 80 && len(m.User) <= 320 && len(m.Password) <= 2048 && !strings.ContainsAny(m.Name+m.User, "\r\n") && ((m.User == "") == (m.Password == ""))
}
func appEncryptionKey() (cipher.AEAD, error) {
	path := os.Getenv("RSSPARROW_APP_ENCRYPTION_KEY_FILE")
	if path == "" {
		path = os.Getenv("RSSPARROW_MAIL_KEY_FILE") // Compatibility with v0.3.0 deployments.
	}
	key, e := os.ReadFile(path)
	if e != nil {
		return nil, e
	}
	if len(key) != 32 {
		// Inspect raw length first: legacy keys can end in whitespace.
		encoded, ok := strings.CutSuffix(string(key), "\n")
		if ok {
			encoded = strings.TrimSuffix(encoded, "\r")
		}
		if len(encoded) != 44 {
			return nil, errors.New("invalid application encryption key")
		}
		decoded, err := base64.StdEncoding.Strict().DecodeString(encoded)
		if err != nil || len(decoded) != 32 || base64.StdEncoding.EncodeToString(decoded) != encoded {
			return nil, errors.New("invalid application encryption key")
		}
		key = decoded
	}
	b, e := aes.NewCipher(key)
	if e != nil {
		return nil, e
	}
	return cipher.NewGCMWithRandomNonce(b)
}
func (s *Server) mailSettings(ctx context.Context) (mailConfig, bool, error) {
	m := mailConfig{Port: 587, Mode: "starttls", Name: "RSSparrow"}
	if host := os.Getenv("RSSPARROW_SMTP_HOST"); host != "" {
		m.Host = host
		m.From = os.Getenv("RSSPARROW_SMTP_FROM")
		m.User = os.Getenv("RSSPARROW_SMTP_USER")
		m.Reply = os.Getenv("RSSPARROW_SMTP_REPLY")
		m.Enabled = os.Getenv("RSSPARROW_SMTP_ENABLED") == "true"
		if p := os.Getenv("RSSPARROW_SMTP_PORT"); p != "" {
			m.Port, _ = strconv.Atoi(p)
		}
		if mode := os.Getenv("RSSPARROW_SMTP_MODE"); mode != "" {
			m.Mode = mode
		}
		if name := os.Getenv("RSSPARROW_SMTP_NAME"); name != "" {
			m.Name = name
		}
		if m.User != "" {
			b, e := os.ReadFile(os.Getenv("RSSPARROW_SMTP_PASSWORD_FILE"))
			if e != nil {
				return m, true, e
			}
			m.Password = strings.TrimRight(string(b), "\r\n")
		}
		return m, true, nil
	}
	var buf []byte
	if e := s.db.QueryRowContext(ctx, "SELECT mail_config FROM settings WHERE id=1").Scan(&buf); e != nil || len(buf) == 0 {
		return m, false, e
	}
	k, e := appEncryptionKey()
	if e != nil {
		return m, false, e
	}
	b, e := k.Open(nil, nil, buf, []byte("rssparrow.smtp.v1"))
	if e != nil {
		return m, false, e
	}
	e = json.Unmarshal(b, &m)
	return m, false, e
}
func (s *Server) configureMail(w http.ResponseWriter, r *http.Request, a actor) error {
	if a.Role != "Admin" {
		return problem{403, "admin_required"}
	}
	ctx := r.Context()
	m, locked, e := s.mailSettings(ctx)
	if e != nil {
		return problem{503, "mail_config"}
	}
	if r.Method == "GET" {
		has := m.Password != ""
		m.Password = ""
		_, err := appEncryptionKey()
		return jsonOut(w, map[string]any{"config": m, "managed": locked, "stored": has, "writable": !locked && err == nil})
	}
	if r.Method == "PATCH" {
		if locked {
			return problem{409, "managed"}
		}
		var n mailConfig
		if decode(r, &n) != nil {
			return invalid
		}
		if n.User != "" && n.Password == "" && n.Host == m.Host && n.User == m.User && n.Mode == m.Mode && n.Port == m.Port {
			n.Password = m.Password
		}
		if !n.valid() {
			return invalid
		}
		key, e := appEncryptionKey()
		if e != nil {
			return problem{503, "app_encryption_key"}
		}
		b, e := json.Marshal(n)
		if e != nil {
			return e
		}
		_, e = s.db.ExecContext(ctx, "UPDATE settings SET mail_config=$1 WHERE id=1", key.Seal(nil, nil, b, []byte("rssparrow.smtp.v1")))
		if e != nil {
			return e
		}
		return ok(w)
	}
	var test struct{ To string }
	if decode(r, &test) != nil || !m.valid() {
		return invalid
	}
	var msg *envelope
	if test.To != "" {
		if !addressOK(test.To) {
			return invalid
		}
		msg = &envelope{test.To, "RSSparrow SMTP test", "SMTP delivery test from RSSparrow."}
	}
	if err := s.mailAllowance(ctx, a.ID); err != nil {
		return err
	}
	if err := m.submit(ctx, msg, nil); err != nil {
		return problem{502, smtpCode(err)}
	}
	return ok(w)
}
func (s *Server) shareMail(w http.ResponseWriter, r *http.Request, a actor) error {
	m, _, e := s.mailSettings(r.Context())
	ready := e == nil && m.Enabled && m.valid()
	if r.Method == "GET" {
		reason := ""
		if e != nil || !m.valid() {
			reason = "mail_config"
		} else if !m.Enabled {
			reason = "mail_disabled"
		}
		return s.mailStatus(w, r, a, ready, reason)
	}
	if !ready {
		return problem{503, "mail_disabled"}
	}
	var msg envelope
	if decode(r, &msg) != nil || !addressOK(msg.To) || strings.TrimSpace(msg.Subject) == "" || len(msg.Subject) > 500 || strings.ContainsAny(msg.Subject, "\r\n") || len(msg.Body) > 400000 || msg.Body == "" {
		return invalid
	}
	var url string
	if e := s.db.QueryRowContext(r.Context(), "SELECT url FROM articles WHERE owner=$1 AND id=$2", a.ID, resourceID(r)).Scan(&url); e != nil {
		return e
	}
	if url != "" && !strings.Contains(msg.Body, url) {
		return invalid
	}
	return s.deliver(w, r, a, m, &msg)
}
func (s *Server) deliver(w http.ResponseWriter, r *http.Request, a actor, m mailConfig, msg *envelope) error {
	if err := s.mailAllowance(r.Context(), a.ID); err != nil {
		return err
	}
	return s.submitEnvelope(w, r, a, m, msg)
}
func (s *Server) mailAllowance(ctx context.Context, owner int64) error {
	var allowed bool
	err := s.db.QueryRowContext(ctx, "INSERT INTO mail_limits(owner,period,total) VALUES($1,date_trunc('hour',now()),1) ON CONFLICT(owner) DO UPDATE SET total=CASE WHEN mail_limits.period=excluded.period THEN mail_limits.total+1 ELSE 1 END,period=excluded.period RETURNING total<=30", owner).Scan(&allowed)
	if err != nil {
		return err
	}
	if !allowed {
		return problem{429, "mail_limit"}
	}
	return nil
}
func (s *Server) submitEnvelope(w http.ResponseWriter, r *http.Request, a actor, m mailConfig, msg *envelope) error {
	var err error
	var event int64
	if resourceID(r) > 0 {
		event, err = s.startMailEvent(r, a)
		if err != nil {
			return err
		}
	}
	if err := s.sendArticle(r.Context(), a.ID, event, m, *msg); err != nil {
		return err
	}
	return ok(w)
}

// TLS is mandatory in both modes. A nil message probes TLS and authentication only.
func (m mailConfig) submit(ctx context.Context, msg *envelope, roots *x509.CertPool) error {
	return m.submitType(ctx, msg, roots, "plain")
}
func (m mailConfig) submitType(ctx context.Context, msg *envelope, roots *x509.CertPool, kind string) (err error) {
	stage := "connect"
	defer func() {
		var failure *smtpFailure
		if err != nil && !errors.As(err, &failure) {
			err = &smtpFailure{stage, err}
		}
	}()

	ctx, cancel := context.WithTimeout(ctx, 18*time.Second)
	defer cancel()
	cfg := &tls.Config{ServerName: m.Host, MinVersion: tls.VersionTLS12, RootCAs: roots}
	raw, e := (&net.Dialer{}).DialContext(ctx, "tcp", net.JoinHostPort(m.Host, strconv.Itoa(m.Port)))
	if e != nil {
		return e
	}
	defer raw.Close()
	deadline, _ := ctx.Deadline()
	raw.SetDeadline(deadline)
	conn := raw
	if m.Mode == "tls" {
		stage = "tls"
		secure := tls.Client(raw, cfg)
		if e = secure.HandshakeContext(ctx); e != nil {
			return e
		}
		conn = secure
	}
	stage = "greeting"
	c, e := smtp.NewClient(conn, m.Host)
	if e != nil {
		return e
	}
	defer c.Close()
	if e = c.Hello(helloName()); e != nil {
		return e
	}
	if m.Mode == "starttls" {
		stage = "starttls"
		if ok, _ := c.Extension("STARTTLS"); !ok {
			return errors.New("STARTTLS unavailable")
		}
		stage = "tls"
		if e = c.StartTLS(cfg); e != nil {
			return e
		}
	}
	if m.User != "" {
		stage = "auth"
		if e = m.authenticate(c); e != nil {
			return e
		}
	}
	if msg == nil {
		_ = c.Quit()
		return nil
	}
	stage = "sender"
	if e = c.Mail(m.From); e != nil {
		return e
	}
	stage = "recipient"
	if e = c.Rcpt(msg.To); e != nil {
		return e
	}
	stage = "data"
	dst, e := c.Data()
	if e != nil {
		return e
	}
	from := (&mail.Address{Name: m.Name, Address: m.From}).String()
	fmt.Fprintf(dst, "From: %s\r\nTo: %s\r\nDate: %s\r\nSubject: %s\r\n", from, msg.To, time.Now().Format(time.RFC1123Z), mime.QEncoding.Encode("UTF-8", msg.Subject))
	if m.Reply != "" {
		fmt.Fprintf(dst, "Reply-To: %s\r\n", m.Reply)
	}
	if kind == "alternative" || kind == "verification" {
		if e = writeAlternative(dst, msg, kind == "verification"); e != nil {
			return e
		}
	} else {
		fmt.Fprint(dst, "MIME-Version: 1.0\r\nContent-Type: text/"+kind+"; charset=UTF-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n")
		enc := quotedprintable.NewWriter(dst)
		if _, e = enc.Write([]byte(msg.Body)); e != nil {
			return e
		}
		if e = enc.Close(); e != nil {
			return e
		}
	}
	if e = dst.Close(); e != nil {
		return e
	}
	_ = c.Quit()
	return nil
}
