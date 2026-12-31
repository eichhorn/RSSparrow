package web

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"net"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"
	"time"
)

func TestSMTP(t *testing.T) {
	cert := httptest.NewTLSServer(nil)
	defer cert.Close()
	pool := x509.NewCertPool()
	pool.AddCert(cert.Certificate())
	for _, mode := range []string{"tls", "starttls"} {
		t.Run(mode, func(t *testing.T) {
			l, e := net.Listen("tcp", "127.0.0.1:0")
			if e != nil {
				t.Fatal(e)
			}
			defer l.Close()
			body := make(chan string, 1)
			go func() {
				c, e := l.Accept()
				if e != nil {
					return
				}
				defer c.Close()
				c.SetDeadline(time.Now().Add(5 * time.Second))
				cfg := &tls.Config{Certificates: cert.TLS.Certificates, MinVersion: tls.VersionTLS12}
				if mode == "tls" {
					c = tls.Server(c, cfg)
				}
				r := textproto.NewReader(bufio.NewReader(c))
				fmt.Fprint(c, "220 local\r\n")
				for {
					line, e := r.ReadLine()
					if e != nil {
						return
					}
					switch strings.Fields(line)[0] {
					case "EHLO":
						fmt.Fprint(c, "250-local\r\n250 STARTTLS\r\n")
					case "STARTTLS":
						fmt.Fprint(c, "220 start\r\n")
						c = tls.Server(c, cfg)
						r = textproto.NewReader(bufio.NewReader(c))
					case "DATA":
						fmt.Fprint(c, "354 send\r\n")
						b, _ := r.ReadDotBytes()
						body <- string(b)
						fmt.Fprint(c, "250 accepted\r\n")
					case "QUIT":
						fmt.Fprint(c, "221 bye\r\n")
						return
					default:
						fmt.Fprint(c, "250 ok\r\n")
					}
				}
			}()
			m := mailConfig{Mode: mode, Host: "127.0.0.1", Port: l.Addr().(*net.TCPAddr).Port, From: "test@example.invalid"}
			if !m.valid() || addressOK("a@example.invalid\r\nBcc: other@example.invalid") {
				t.Fatal("address validation")
			}
			if e = m.submit(context.Background(), &envelope{"to@example.invalid", "Test", "Hello RSSparrow"}, pool); e != nil {
				t.Fatal(e)
			}
			if b := <-body; !strings.Contains(b, "Hello RSSparrow") || !strings.Contains(b, "Subject: Test") {
				t.Fatal("message incomplete")
			}
		})
	}
}

func TestSMTPCheck(t *testing.T) {
	cert := httptest.NewTLSServer(nil)
	defer cert.Close()
	pool := x509.NewCertPool()
	pool.AddCert(cert.Certificate())
	for _, method := range []string{"LOGIN", "PLAIN", "XOAUTH2"} {
		t.Run(method, func(t *testing.T) {
			listener, err := tls.Listen("tcp", "127.0.0.1:0", cert.TLS)
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			done := make(chan string, 1)
			go func() {
				c, e := listener.Accept()
				if e != nil {
					done <- "accept"
					return
				}
				defer c.Close()
				c.SetDeadline(time.Now().Add(4 * time.Second))
				r := textproto.NewReader(bufio.NewReader(c))
				fmt.Fprint(c, "220 test\r\n")
				line, _ := r.ReadLine()
				if !strings.HasPrefix(line, "EHLO ") {
					done <- "hello"
					return
				}
				fmt.Fprintf(c, "250-local\r\n250 AUTH %s\r\n", method)
				line, _ = r.ReadLine()
				if method == "XOAUTH2" {
					if line != "" {
						done <- "unsupported"
						return
					}
					done <- ""
					return
				}
				if !strings.HasPrefix(line, "AUTH "+method) {
					done <- "method"
					return
				}
				if method == "LOGIN" {
					for _, prompt := range []string{"Username:", "Password:"} {
						fmt.Fprintf(c, "334 %s\r\n", base64.StdEncoding.EncodeToString([]byte(prompt)))
						if v, _ := r.ReadLine(); v == "" {
							done <- "response"
							return
						}
					}
				}
				fmt.Fprint(c, "235 success\r\n")
				if line, _ = r.ReadLine(); line != "QUIT" {
					done <- "unexpected mail"
					return
				}
				fmt.Fprint(c, "221 bye\r\n")
				done <- ""
			}()
			m := mailConfig{Host: "127.0.0.1", Port: listener.Addr().(*net.TCPAddr).Port, Mode: "tls", User: "fixture", Password: rand.Text()}
			err = m.submit(t.Context(), nil, pool)
			if method == "XOAUTH2" {
				if smtpCode(err) != "smtp_mechanism" {
					t.Fatal(err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			if issue := <-done; issue != "" {
				t.Fatal(issue)
			}
		})
	}
}

func TestSMTPRepairScope(t *testing.T) {
	for _, tc := range []struct {
		port              int
		mode              string
		managed, auth, ok bool
	}{
		{465, "starttls", false, true, true}, {587, "starttls", false, true, false}, {465, "tls", false, true, false}, {465, "starttls", true, true, false}, {465, "starttls", false, false, false},
	} {
		m := mailConfig{Port: tc.port, Mode: tc.mode}
		if tc.auth {
			m.User = "user"
			m.Password = fmt.Sprint(time.Now().UnixNano())
		}
		want := m
		if tc.ok {
			want.Mode = "tls"
		}
		if m.directTLS465(tc.managed) != tc.ok || m != want {
			t.Fatal("unexpected repair scope")
		}
	}
}
