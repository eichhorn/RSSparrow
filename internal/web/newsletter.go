package web

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"github.com/eichhorn/rssparrow/internal/feeds"
	"github.com/eichhorn/rssparrow/internal/store"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/http"
	"net/mail"
	"strings"
	"time"
)

func messageText(h mail.Header, r io.Reader, depth int) string {
	if depth > 6 || strings.HasPrefix(strings.ToLower(h.Get("Content-Disposition")), "attachment") {
		return ""
	}
	kind, p, _ := mime.ParseMediaType(h.Get("Content-Type"))
	if strings.HasPrefix(kind, "multipart/") {
		m := multipart.NewReader(r, p["boundary"])
		for i := 0; i < 50; i++ {
			part, e := m.NextRawPart()
			if e != nil {
				break
			}
			if v := messageText(mail.Header(part.Header), part, depth+1); v != "" {
				return v
			}
		}
		return ""
	}
	if kind != "" && kind != "text/plain" && kind != "text/html" {
		return ""
	}
	switch strings.ToLower(h.Get("Content-Transfer-Encoding")) {
	case "base64":
		r = base64.NewDecoder(base64.StdEncoding, r)
	case "quoted-printable":
		r = quotedprintable.NewReader(r)
	}
	b, e := io.ReadAll(io.LimitReader(r, feeds.Limit))
	if e != nil {
		return ""
	}
	if kind == "text/html" {
		return feeds.NewsletterText(strings.NewReader(strings.ToValidUTF8(string(b), "")))
	}
	return feeds.Plain(strings.ToValidUTF8(string(b), ""), 64000)
}

type letter struct {
	Subject, Text, URL, ID string
	sender                 string
	stamp                  time.Time
}

func parseLetter(b []byte, address string) (in letter, err error) {
	m, e := mail.ReadMessage(strings.NewReader(string(b)))
	if e != nil {
		return in, invalid
	}
	if address != "" && !newsletterRecipient(m.Header, address) {
		return in, nil
	}
	if from, e := m.Header.AddressList("From"); e == nil && len(from) == 1 && addressOK(from[0].Address) {
		in.sender = strings.ToLower(from[0].Address)
	}
	in.Subject, _ = new(mime.WordDecoder).DecodeHeader(m.Header.Get("Subject"))
	in.ID = m.Header.Get("Message-ID")
	in.Text = messageText(m.Header, m.Body, 0)
	if d, e := m.Header.Date(); e == nil && d.Unix() > 0 && d.Before(time.Now()) {
		in.stamp = d
	}
	if in.Subject == "" || in.Text == "" {
		return in, invalid
	}
	return in, nil
}
func (s *Server) newsletter(w http.ResponseWriter, r *http.Request, a actor) error {
	var in letter
	if strings.HasPrefix(r.Header.Get("Content-Type"), "message/rfc822") {
		b, e := io.ReadAll(r.Body)
		if e != nil {
			return invalid
		}
		in, e = parseLetter(b, "")
		if e != nil {
			return e
		}
		if in.Subject == "" {
			return jsonOut(w, map[string]bool{"ok": true, "skipped": true})
		}
	} else if decode(r, &in) != nil {
		return invalid
	}
	_, err := s.saveLetter(r.Context(), a.ID, in)
	if err != nil {
		return err
	}
	return ok(w)
}
func (s *Server) saveLetter(ctx context.Context, owner int64, in letter) (bool, error) {
	if in.stamp.IsZero() {
		in.stamp = time.Now()
	}
	in.Subject = feeds.Plain(in.Subject, 500)
	in.Text = feeds.Plain(in.Text, 64000)
	if in.Subject == "" || in.Text == "" {
		return false, invalid
	}
	if in.URL != "" {
		address, e := feeds.Normalize(in.URL)
		if e != nil {
			return false, invalid
		}
		in.URL = address
	}
	if in.ID == "" {
		in.ID = in.Subject + "\n" + in.Text
	}

	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return false, e
	}
	defer tx.Rollback()
	j := store.Job{Owner: owner, URL: "https://newsletter.invalid/inbox"}
	title := "Newsletters"
	if in.sender != "" {
		title = in.sender
		j.URL = fmt.Sprintf("https://newsletter.invalid/%x", sha256.Sum256([]byte(in.sender)))
	}
	e = tx.QueryRowContext(ctx, `INSERT INTO feeds(owner,url,title) VALUES($1,$2,$3) ON CONFLICT(owner,url) DO UPDATE SET checked=now() RETURNING id,generation`, owner, j.URL, title).Scan(&j.ID, &j.Generation)
	if e != nil {
		return false, e
	}
	story := feeds.Article{Title: in.Subject, Content: in.Text, URL: in.URL, UID: sha256.Sum256([]byte(in.ID)), Published: in.stamp.Unix(), Author: in.sender}
	var seen bool
	if e = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT FROM articles WHERE feed=$1 AND uid=$2)", j.ID, story.UID[:]).Scan(&seen); e != nil || seen {
		return false, e
	}
	if e = store.SaveResult(ctx, tx, j, feeds.Result{Articles: []feeds.Article{story}}); e != nil {
		return false, e
	}
	if e = tx.Commit(); e != nil {
		return false, e
	}
	return true, nil
}

func newsletterRecipient(h mail.Header, address string) bool {
	for _, key := range []string{"To", "Cc", "Delivered-To", "X-Original-To"} {
		for _, value := range h[key] {
			recipients, _ := mail.ParseAddressList(value)
			for _, recipient := range recipients {
				if strings.EqualFold(recipient.Address, address) {
					return true
				}
			}
		}
	}
	return false
}
