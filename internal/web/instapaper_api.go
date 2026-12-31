package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/eichhorn/rssparrow/internal/feeds"
)

// API v2 contract: https://www.instapaper.com/api/2/openapi.json
// Only fixed error categories leave this client. Response text may contain
// personal data, and transport errors may include the request URL.
var (
	errInstapaperFailed   = errors.New("Instapaper request failed")
	errInstapaperExpired  = errors.New("Instapaper authorization expired")
	errInstapaperSkipped  = errors.New("ineligible Instapaper link")
	errInstapaperLimited  = errors.New("Instapaper rate limit")
	errInstapaperRejected = errors.New("Instapaper rejected request")
	errInstapaperMissing  = errors.New("Instapaper resource missing")
)

type instapaperBookmark struct {
	ID            int64  `json:"id"`
	URL           string `json:"url"`
	Title         string `json:"title"`
	Description   string `json:"description"`
	Author        string `json:"author"`
	Image         string `json:"image"`
	PrivateSource string `json:"private_source"`
	Archived      bool   `json:"archived"`
	FolderID      int64  `json:"folder_id"`
	Time          int64  `json:"time"`
	PubTime       int64  `json:"pubtime"`
}

type instapaperPage struct {
	Bookmarks  []instapaperBookmark `json:"bookmarks"`
	DeletedIDs []int64              `json:"deleted_ids"`
	Total      int64                `json:"total"`
	Next       string               `json:"-"`
}

const instapaperPageSize = 100

func (relay instapaperRelay) ready(token string) bool {
	return relay.transport != nil && len(token) <= 4096 && instapaperBearer.MatchString(token)
}

// Requests always go to the provider, never to the supplied article URL or
// a URL in a response. Do not follow redirects with credentials or POST data.
func (relay instapaperRelay) bookmarksRequest(ctx context.Context, token, suffix string, payload map[string]string, out any) error {
	return relay.apiRequest(ctx, token, "bookmarks"+suffix, payload, out)
}

func (relay instapaperRelay) apiRequest(ctx context.Context, token, path string, payload map[string]string, out any) error {
	if !relay.ready(token) {
		return errInstapaperFailed
	}
	var body io.Reader
	method := http.MethodGet
	if payload != nil {
		method = http.MethodPost
		data, err := json.Marshal(payload)
		if err != nil {
			return errInstapaperFailed
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, instapaperHost+"/api/2/"+path, body)
	if err != nil {
		return errInstapaperFailed
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("User-Agent", feeds.UserAgent)
	client := http.Client{Timeout: 12 * time.Second, Transport: relay.transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return errInstapaperFailed
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK, http.StatusCreated:
	case http.StatusUnauthorized:
		return errInstapaperExpired
	case http.StatusBadRequest:
		return errInstapaperRejected
	case http.StatusNotFound:
		return errInstapaperMissing
	case http.StatusTooManyRequests:
		return errInstapaperLimited
	default:
		return errInstapaperFailed
	}
	const limit = 4 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(data) > limit || json.Unmarshal(data, out) != nil {
		return errInstapaperFailed
	}
	return nil
}

// The change stream is not a historical snapshot. Enumerate the named
// sections and custom folders before switching to timestamp-based deltas.
func (relay instapaperRelay) folderIDs(ctx context.Context, token string) ([]int64, error) {
	var response struct {
		Folders []struct {
			ID int64 `json:"id"`
		} `json:"folders"`
	}
	if err := relay.apiRequest(ctx, token, "folders", nil, &response); err != nil {
		return nil, err
	}
	if response.Folders == nil {
		return nil, errInstapaperFailed
	}
	ids := make([]int64, 0, len(response.Folders))
	for _, folder := range response.Folders {
		if folder.ID <= 0 {
			return nil, errInstapaperFailed
		}
		ids = append(ids, folder.ID)
	}
	return ids, nil
}

// A delta page can contain both changed and deleted bookmarks.
func (relay instapaperRelay) listBookmarks(ctx context.Context, token string, since int64, cursor string) (instapaperPage, error) {
	if since < 1 {
		return instapaperPage{}, errInstapaperFailed
	}
	return relay.bookmarkPage(ctx, token, url.Values{"since": {strconv.FormatInt(since, 10)}}, cursor)
}

func (relay instapaperRelay) sectionPage(ctx context.Context, token, section string, folder int64, cursor string) (instapaperPage, error) {
	params := url.Values{"section": {section}}
	if section == "folder" && folder > 0 {
		params.Set("folder_id", strconv.FormatInt(folder, 10))
	} else if section != "archive" && section != "home" {
		return instapaperPage{}, errInstapaperFailed
	}
	return relay.bookmarkPage(ctx, token, params, cursor)
}

func (relay instapaperRelay) bookmarkPage(ctx context.Context, token string, params url.Values, cursor string) (instapaperPage, error) {
	var page instapaperPage
	var offset int64
	if cursor != "" {
		n, err := strconv.ParseInt(cursor, 10, 63)
		if err != nil || n < 0 {
			return page, errInstapaperFailed
		}
		offset = n
	}
	params.Set("offset", strconv.FormatInt(offset, 10))
	params.Set("limit", strconv.Itoa(instapaperPageSize))
	if err := relay.bookmarksRequest(ctx, token, "?"+params.Encode(), nil, &page); err != nil {
		return instapaperPage{}, err
	}
	count := len(page.Bookmarks) + len(page.DeletedIDs)
	if page.Bookmarks == nil || count > instapaperPageSize {
		return instapaperPage{}, errInstapaperFailed
	}
	for _, b := range page.Bookmarks {
		if b.ID <= 0 {
			return instapaperPage{}, errInstapaperFailed
		}
	}
	for _, id := range page.DeletedIDs {
		if id <= 0 {
			return instapaperPage{}, errInstapaperFailed
		}
	}
	// Do not accept an empty or truncated section when more rows were advertised.
	more := params.Has("section") && page.Total > offset+int64(count)
	if more && count == 0 {
		return instapaperPage{}, errInstapaperFailed
	}
	if count == instapaperPageSize || more {
		page.Next = strconv.FormatInt(offset+int64(count), 10)
	}
	return page, nil
}

func (relay instapaperRelay) saveBookmark(ctx context.Context, token, raw string) (instapaperBookmark, error) {
	var b instapaperBookmark
	if !relay.ready(token) || relay.lookup == nil {
		return b, errInstapaperFailed
	}
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	address, err := relay.publicBookmark(ctx, raw)
	if err != nil {
		return b, err
	}
	// A duplicate URL updates the existing bookmark. Do not replace titles,
	// descriptions, tags or other personal metadata during a retry.
	if err = relay.bookmarksRequest(ctx, token, "", map[string]string{"url": address}, &b); err != nil {
		return instapaperBookmark{}, err
	}
	if b.ID <= 0 {
		return instapaperBookmark{}, errInstapaperFailed
	}
	return b, nil
}

// Moving out of Read later is reversible and never deletes the bookmark.
func (relay instapaperRelay) archiveBookmark(ctx context.Context, token string, id int64, archived bool) error {
	if id <= 0 {
		return errInstapaperRejected
	}
	section := "home"
	if archived {
		section = "archive"
	}
	var moved struct {
		ID       int64 `json:"id"`
		Archived *bool `json:"archived"`
	}
	if err := relay.bookmarksRequest(ctx, token, "/"+strconv.FormatInt(id, 10)+"/move", map[string]string{"section": section}, &moved); err != nil {
		return err
	}
	if moved.ID != id || moved.Archived == nil || *moved.Archived != archived {
		return errInstapaperFailed
	}
	return nil
}
