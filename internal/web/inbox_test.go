package web

import (
	"bufio"
	"bytes"
	"fmt"
	"net"
	"net/mail"
	"strings"
	"testing"
	"time"
)

func TestReadOnlyInbox(t *testing.T) {
	for _, test := range []bool{false, true} {
		client, server := net.Pipe()
		server.SetDeadline(time.Now().Add(4 * time.Second))
		defer server.Close()
		raw := "Message-ID: <test@example.invalid>\r\nFrom: News <news@example.invalid>\r\nTo: news+reader@example.invalid\r\nSubject: Weekly\r\nContent-Type: text/html\r\n\r\n<table><tr><td><div class=\"advert\">junk</div><p>Hello</p><img src=\"https://pixel.invalid/\"></td></tr></table>"
		done := make(chan bool, 1)
		go func() {
			defer server.Close()
			fmt.Fprint(server, "* OK [CAPABILITY IMAP4rev1] ready\r\n")
			lines := bufio.NewScanner(server)
			for lines.Scan() {
				x := lines.Text()
				tag := strings.Fields(x)[0]
				switch {
				case strings.Contains(x, " LOGIN "):
					fmt.Fprint(server, tag+" OK [CAPABILITY IMAP4rev1] login\r\n")
				case strings.Contains(x, " EXAMINE "):
					fmt.Fprint(server, "* 1 EXISTS\r\n* OK [UIDVALIDITY 45] ready\r\n* OK [UIDNEXT 81] next\r\n"+tag+" OK [READ-ONLY] ready\r\n")
				case !test && strings.Contains(x, " UID SEARCH "):
					fmt.Fprint(server, "* SEARCH 80\r\n"+tag+" OK search\r\n")
				case !test && strings.Contains(x, " UID FETCH 80 ") && strings.Contains(x, "BODY.PEEK[]<0.2000001>"):
					fmt.Fprintf(server, "* 1 FETCH (UID 80 BODY[]<0> {%d}\r\n%s)\r\n%s OK fetched\r\n", len(raw), raw, tag)
				default:
					done <- false
					return
				}
			}
			done <- true
		}()
		var last, validity uint32
		status := readInbox(client, inboxConfig{Folder: "INBOX", User: "reader", Password: t.Name()}, test, &last, &validity, func(b []byte) bool {
			in, e := parseLetter(b, "news+reader@example.invalid")
			if e != nil || in.sender != "news@example.invalid" || in.Text != "Hello" {
				t.Error("wrong news content")
			}
			if other, _ := parseLetter(b, "news@example.invalid"); other.Subject != "" {
				t.Error("recipient mismatch")
			}
			return true
		})
		if !<-done || test && (status != "tested" || last != 0) || !test && (status != "ok" || last != 80 || validity != 45) {
			t.Fatalf("test=%v status=%s uid=%d", test, status, last)
		}
	}
}
func TestArticleAlternatives(t *testing.T) {
	var out bytes.Buffer
	msg := envelope{Subject: "<b>News</b>", Body: "Hi <script>\nhttps://example.invalid/\nHallo"}
	if e := articleMIME(&out, &msg); e != nil {
		t.Fatal(e)
	}
	if _, e := mail.ReadMessage(bytes.NewReader(out.Bytes())); e != nil || strings.Contains(out.String()[strings.LastIndex(out.String(), "text/html")+1:], "<script>") || !strings.Contains(out.String(), "text/plain") || !strings.Contains(out.String(), "text/html") {
		t.Fatal("unsafe or incomplete mail")
	}
}
