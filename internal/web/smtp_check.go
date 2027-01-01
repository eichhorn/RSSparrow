package web

import (
	"context"
	"crypto/x509"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"net/textproto"
	"net/url"
	"os"
	"strings"
)

// Never expose raw SMTP replies, which may contain addresses or echoed input.
type smtpFailure struct {
	stage string
	err   error
}

func (e *smtpFailure) Error() string { return e.stage }
func (e *smtpFailure) Unwrap() error { return e.err }
func smtpCode(err error) string {
	var dns *net.DNSError
	var cert x509.UnknownAuthorityError
	var host x509.HostnameError
	var expired x509.CertificateInvalidError
	var timeout net.Error
	var failure *smtpFailure
	switch {
	case errors.As(err, &dns):
		return "smtp_dns"
	case errors.As(err, &cert) || errors.As(err, &host) || errors.As(err, &expired):
		return "smtp_certificate"
	case errors.As(err, &timeout) && timeout.Timeout():
		return "smtp_timeout"
	case errors.As(err, &failure):
		return "smtp_" + failure.stage
	}
	return "smtp_failed"
}

// CheckSMTP uses the application's own saved configuration and network path.
func CheckSMTP(ctx context.Context, db *sql.DB, fix465 bool) error {
	var original []byte
	if fix465 {
		if err := db.QueryRowContext(ctx, "SELECT mail_config FROM settings WHERE id=1").Scan(&original); err != nil || len(original) == 0 {
			return errors.New("stored config required")
		}
	}
	m, managed, e := (&Server{db: db}).mailSettings(ctx)
	if e != nil {
		return errors.New("mail_config")
	}
	fmt.Printf("SMTP compose=%t configured=%t port=%d auth=%t enabled=%t\n", managed, m.Host != "", m.Port, m.User != "", m.Enabled)
	if !m.valid() {
		return errors.New("invalid_input")
	}
	if fix465 && !m.directTLS465(managed) {
		return errors.New("requires stored STARTTLS on 465 with authentication")
	}
	fmt.Println("transport=" + m.Mode)
	if err := m.submit(ctx, nil, nil); err != nil {
		var reply *textproto.Error
		if errors.As(err, &reply) {
			fmt.Printf("SMTP status=%d\n", reply.Code)
		}
		return errors.New(smtpCode(err))
	}
	if fix465 {
		key, e := appEncryptionKey()
		if e != nil {
			return errors.New("app_encryption_key")
		}
		b, e := json.Marshal(m)
		if e != nil {
			return errors.New("mail_config")
		}
		res, e := db.ExecContext(ctx, "UPDATE settings SET mail_config=$1 WHERE id=1 AND mail_config=$2", key.Seal(nil, nil, b, []byte("rssparrow.smtp.v1")), original)
		if e != nil {
			return errors.New("mail update failed")
		}
		if n, e := res.RowsAffected(); e != nil || n != 1 {
			return errors.New("configuration changed, update skipped")
		}
		fmt.Println("Saved direct TLS on port 465")
	}
	fmt.Println("SMTP OK")
	return nil
}

// LOGIN is only used over verified TLS when explicitly advertised without PLAIN.
type loginSMTP struct {
	host, user, password string
	step                 int
}

func (l *loginSMTP) Start(s *smtp.ServerInfo) (string, []byte, error) {
	if !s.TLS || s.Name != l.host {
		return "", nil, errors.New("unverified SMTP connection")
	}
	return "LOGIN", nil, nil
}
func (l *loginSMTP) Next(_ []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	l.step++
	switch l.step {
	case 1:
		return []byte(l.user), nil
	case 2:
		return []byte(l.password), nil
	}
	return nil, errors.New("unexpected SMTP challenge")
}
func (m mailConfig) authenticate(c *smtp.Client) error {
	ok, methods := c.Extension("AUTH")
	if !ok {
		return &smtpFailure{"mechanism", errors.New("AUTH unavailable")}
	}
	login := false
	for _, method := range strings.Fields(strings.ToUpper(methods)) {
		switch method {
		case "PLAIN":
			return c.Auth(smtp.PlainAuth("", m.User, m.Password, m.Host))
		case "LOGIN":
			login = true
		}
	}
	if !login {
		return &smtpFailure{"mechanism", errors.New("unsupported AUTH")}
	}
	return c.Auth(&loginSMTP{host: m.Host, user: m.User, password: m.Password})
}
func helloName() string {
	if u, e := url.Parse(os.Getenv("RSSPARROW_ORIGIN")); e == nil && u.Hostname() != "" {
		return u.Hostname()
	}
	return "localhost"
}

func (m *mailConfig) directTLS465(managed bool) bool {
	if managed || m.Port != 465 || m.Mode != "starttls" || m.User == "" || m.Password == "" {
		return false
	}
	m.Mode = "tls"
	return true
}
