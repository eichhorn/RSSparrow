package web

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/eichhorn/rssparrow/internal/feeds"
	"github.com/eichhorn/rssparrow/internal/store"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestReaderIdentifiers(t *testing.T) {
	for _, id := range []string{"42", "000000000000002a", itemPrefix + "000000000000002a"} {
		ids, err := readerIDs([]string{id})
		if err != nil || len(ids) != 1 || ids[0] != 42 {
			t.Fatal(id)
		}
	}
	for _, id := range []string{"0", "-1", itemPrefix + "invalid", "1,2"} {
		if _, err := readerIDs([]string{id}); err == nil {
			t.Fatal(id)
		}
	}
	args := []any{int64(1)}
	for _, stream := range []string{"", "feed/0", "user/2/state/com.google/reading-list", "feed/1 OR true"} {
		if _, err := readerFilter(stream, &args); err == nil {
			t.Fatal(stream)
		}
	}
}

// Exercise the same HTTP handler as native clients, without any browser cookies.
func checkReader(t *testing.T, db *sql.DB, app http.Handler, call func(string, string, string, int) string, hasFeed bool) {
	t.Helper()
	var setup struct{ Username string }
	var pair struct {
		ID       int64
		Password string
	}
	if json.Unmarshal([]byte(call("GET", "devices", "", 200)), &setup) != nil || setup.Username == "" {
		t.Fatal("device username")
	}
	if json.Unmarshal([]byte(call("POST", "devices", `{"name":"Phone"}`, 200)), &pair) != nil || len(pair.Password) != 64 {
		t.Fatal("device creation")
	}
	if strings.Contains(call("GET", "devices", "", 200), pair.Password) {
		t.Fatal("password disclosure")
	}
	token := ""
	send := func(path string, data url.Values, status int) string {
		t.Helper()
		method := "GET"
		if data != nil {
			method = "POST"
		}
		req := httptest.NewRequest(method, "https://reader.example.org"+readerBase+"/"+path, strings.NewReader(data.Encode()))
		if data != nil {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		if token != "" {
			req.Header.Set("Authorization", "GoogleLogin auth="+token)
		}
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		if rec.Code != status {
			t.Fatalf("%s returned %d, expected %d", path, rec.Code, status)
		}
		return rec.Body.String()
	}
	const api = "reader/api/0/"
	const auth = "accounts/ClientLogin"
	send(api+"user-info", nil, 401)
	creds := url.Values{"Email": {setup.Username}, "Passwd": {pair.Password}}
	send(auth, url.Values{"Email": {setup.Username}, "Passwd": {strings.Repeat("x", 64)}}, 401)
	_, raw, found := strings.Cut(send(auth, creds, 200), "Auth=")
	token = strings.TrimSpace(raw)
	if !found || len(token) != 64 || token == pair.Password {
		t.Fatal("device login")
	}
	send(api+"user-info", nil, 200)
	send(api+"unread-count", nil, 200)
	tags := send(api+"tag/list", nil, 200)
	subscriptions := send(api+"subscription/list", nil, 200)
	write := send(api+"token", nil, 200)
	items := send(api+"stream/items/contents", url.Values{"i": {"1"}}, 200)
	if strings.Contains(items, "Alpine") != hasFeed || strings.Contains(subscriptions, "example.org/news") != hasFeed {
		t.Fatal("reader isolation")
	}
	if hasFeed {
		if !strings.Contains(tags, "user/-/label/A") || !strings.Contains(send(api+"stream/contents/feed/1", nil, 200), "Alpine") {
			t.Fatal("reader stream")
		}
		send(api+"edit-tag", url.Values{"T": {write}, "i": {itemPrefix + "0000000000000001"}, "a": {readTag, starTag}}, 200)
		if !strings.Contains(call("GET", "articles/1", "", 200), `"starred":true`) || !strings.Contains(send(api+"stream/items/ids?s="+starTag, nil, 200), `"id":"1"`) {
			t.Fatal("reader flags")
		}
		send(api+"edit-tag", url.Values{"i": {"1"}, "r": {readTag, starTag}}, 200)
		send(api+"mark-all-as-read", url.Values{"s": {"unknown"}}, 400)
		send(api+"mark-all-as-read", url.Values{"s": {"feed/1"}, "T": {"x"}}, 200)
		if !strings.Contains(send(api+"stream/items/ids?xt="+readTag, nil, 200), `"itemRefs":[]`) {
			t.Fatal("reader unread filter")
		}
		call("PATCH", "articles/1", `{"is_read":false}`, 200)
		if !strings.Contains(send(api+"stream/items/ids?xt="+readTag, nil, 200), `"id":"1"`) {
			t.Fatal("web to device")
		}
	} else {
		send(api+"edit-tag", url.Values{"i": {"1"}, "a": {starTag}}, 200)
		if strings.Contains(send(api+"stream/contents", nil, 200), "Alpine") {
			t.Fatal("foreign article")
		}
	}
	path := fmt.Sprintf("devices/%d", pair.ID)
	send(api+"subscription/edit", url.Values{"ac": {"edit"}, "s": {"feed/1"}}, 403)
	call("PATCH", path, `{"name":"Tablet","access":"read","client":"reeder"}`, 200)
	send(api+"edit-tag", url.Values{"i": {"1"}, "a": {starTag}}, 403)
	call("PATCH", path, `{"name":"Tablet","access":"manage","rich":true}`, 200)
	send(api+"stream/contents", nil, 200)
	if hasFeed {
		var rev int64
		if err := db.QueryRow("SELECT sync_version FROM articles WHERE id=1").Scan(&rev); err != nil {
			t.Fatal(err)
		}
		send(api+"edit-tag", url.Values{"i": {"1"}, "a": {starTag}, "ifRevision": {fmt.Sprint(rev)}}, 200)
		send(api+"edit-tag", url.Values{"i": {"1"}, "r": {starTag}, "ifRevision": {fmt.Sprint(rev)}}, 409)
		if !strings.Contains(send(api+"stream/items/ids?changes_since=1&s="+starTag, nil, 200), `"id":"1"`) {
			t.Fatal("missing change")
		}
		send(api+"edit-tag", url.Values{"i": {"1"}, "r": {starTag}}, 200)
		send(api+"subscription/edit", url.Values{"ac": {"edit"}, "s": {"feed/1"}, "a": {folderTag + "QA"}}, 200)
		send(api+"rename-tag", url.Values{"s": {folderTag + "QA"}, "dest": {folderTag + "Mobile"}}, 200)
		if !strings.Contains(send(api+"subscription/list", nil, 200), "Mobile") {
			t.Fatal("missing folder")
		}
		send(api+"disable-tag", url.Values{"s": {folderTag + "Mobile"}}, 200)
		exec73 := func(q string) {
			t.Helper()
			if _, e := db.Exec(q); e != nil {
				t.Fatal(e)
			}
		}
		process73 := func() {
			t.Helper()
			if _, e := store.Refilter(t.Context(), db); e != nil {
				t.Fatal(e)
			}
		}
		exec73(`UPDATE articles SET feed_markup='<p>Filtered73</p><p>Anzeige</p>' WHERE id=1`)
		call("PATCH", "filtering", `{"policy":"strict:0"}`, 200)
		call("GET", "filtering", "", 200)
		process73()
		for i, body := range []string{call("GET", "articles/1", "", 200), call("GET", "offline?owner=1&ids=1", "", 200), send(api+"stream/contents/feed/1", nil, 200)} {
			if !strings.Contains(body, "Filtered73") || strings.Contains(body, "Anzeige") {
				t.Fatal("filter mismatch", i, body)
			}
		}
		exec73("UPDATE feeds SET precache=true,ad_override='strict:0' WHERE id=1")
		exec73(`INSERT INTO article_extracts(article,feed,token,next_try,saved,payload) VALUES(1,1,'fixture',now()+interval '1 day',now(),convert_to('{"HTML":"<p>CleanFull74</p>"}','UTF8'))`)
		if body := send(api+"stream/contents/feed/1", nil, 200); !strings.Contains(body, "CleanFull74") || strings.Contains(body, "Filtered73") {
			t.Fatal("cached article missing", body)
		}
		exec73("UPDATE feeds SET precache=false WHERE id=1")
		exec73("UPDATE feeds SET ad_override='off' WHERE id=1")
		process73()
		if strings.Contains(call("GET", "articles/1", "", 200), "Filtered73") {
			t.Fatal("feed override ignored")
		}
		call("PATCH", "filtering", `{"policy":"off"}`, 200)
		exec73("UPDATE feeds SET ad_override='inherit' WHERE id=1;UPDATE articles SET feed_markup='' WHERE id=1")

	} else {
		send(api+"subscription/edit", url.Values{"ac": {"unsubscribe"}, "s": {"feed/1"}}, 404)
		var add struct{ StreamID string }
		if json.Unmarshal([]byte(send(api+"subscription/quickadd", url.Values{"quickadd": {"https://example.org/news"}}, 200)), &add) != nil || add.StreamID == "" {
			t.Fatal("quickadd")
		}
		if !strings.Contains(send(api+"stream/contents/"+add.StreamID, nil, 200), "Alpine") {
			t.Fatal("seed")
		}
		send(api+"subscription/edit", url.Values{"ac": {"unsubscribe"}, "s": {add.StreamID}}, 200)
		if _, err := db.Exec("UPDATE sync_devices SET expires_at=now()-interval '1 minute' WHERE id=$1", pair.ID); err != nil {
			t.Fatal(err)
		}
		send(api+"user-info", nil, 401)
		send(auth, creds, 401)
	}
	call("DELETE", path, "", 200)
	send(api+"user-info", nil, 401)
	send(auth, creds, 401)
}

func TestReaderImages72(t *testing.T) {
	raw, _ := json.Marshal(feeds.Extract{HTML: `<img src="cache-image-0"><img src="cache-image-1">`, Images: []string{"https://example.org/photo", "https://foreign.test/photo"}})
	got := readerHTML72("https://example.org/feed", "", raw, "fallback")
	if !strings.Contains(got, "https://example.org/photo") || strings.Contains(got, "foreign.test") {
		t.Fatal(got)
	}
}
