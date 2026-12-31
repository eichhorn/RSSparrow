package web

import (
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

// Called by TestPostgreSQL after the shared HTTP fixtures.
func checkInsightsSources(t *testing.T, db *sql.DB) {
	t.Helper()
	var owner int64
	var username string
	if err := db.QueryRow(`INSERT INTO users(login,issuer,subject,role) VALUES('insights-fixture','https://example.invalid','source-test','User')
 RETURNING id,reader_username`).Scan(&owner, &username); err != nil {
		t.Fatal(err)
	}
	defer db.Exec("DELETE FROM users WHERE id=$1", owner)
	if !regexp.MustCompile(`^rssparrow-[0-9a-f]{20}$`).MatchString(username) {
		t.Fatal("unexpected external reader username")
	}
	s := Server{db: db, origin: "https://reader.example.org"}
	user := actor{ID: owner}
	info := httptest.NewRecorder()
	if err := s.devices(info, httptest.NewRequest("GET", "/api/v1/devices", nil), user); err != nil {
		t.Fatal(err)
	}
	var device struct{ Username string }
	if err := json.Unmarshal(info.Body.Bytes(), &device); err != nil || device.Username != username {
		t.Fatal("external reader username did not survive lookup")
	}

	// Re-reading an older article adds time without duplicating its story count.
	// Published stories follow publication dates, regardless of reading activity.
	addFeed := func(name string) int64 {
		t.Helper()
		var id int64
		err := db.QueryRow(`INSERT INTO feeds(owner,url,title,alias)
   VALUES($1,'https://example.invalid/'||$2::text,'Fixture',$2) RETURNING id`, owner, name).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	addStory := func(feed int64, age int) int64 {
		t.Helper()
		var id int64
		err := db.QueryRow(`INSERT INTO articles(owner,feed,uid,title,url,content,published)
   VALUES($1,$2,uuid_send(gen_random_uuid()),'Title','','',floor(extract(epoch FROM now()-make_interval(days=>$3::int)))::bigint)
   RETURNING id`, owner, feed, age).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	science, news := addFeed("Science"), addFeed("News")
	old := addStory(science, 45)
	addStory(science, 1)
	addStory(news, 2)
	addStory(news, 3)
	addStory(news, -2)
	if _, err := db.Exec(`INSERT INTO reading_activity(owner,article,bucket,seconds)
   SELECT $1,$2,(((now() AT TIME ZONE 'Europe/Berlin')::date-age)+time '12:00') AT TIME ZONE 'Europe/Berlin',seconds
   FROM (VALUES (1,60),(2,120),(31,240)) AS times(age,seconds)`, owner, old); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	if err := s.insights(w, httptest.NewRequest("GET", "/api/v1/insights?zone=Europe%2FBerlin", nil), user); err != nil {
		t.Fatal(err)
	}
	type source struct {
		Label      string
		N, Seconds int
	}
	var result struct {
		Sources, PublishedSources []source
		Days                      []struct{ Reads, Posts, Seconds int }
	}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Sources) != 1 || result.Sources[0] != (source{"Science", 1, 180}) || len(result.PublishedSources) != 2 ||
		result.PublishedSources[0] != (source{"News", 2, 0}) || result.PublishedSources[1] != (source{"Science", 1, 0}) {
		t.Fatalf("wrong source rankings: %+v", result)
	}
	reads, posts, seconds := 0, 0, 0
	for _, d := range result.Days {
		reads += d.Reads
		posts += d.Posts
		seconds += d.Seconds
	}
	if reads != 3 || posts != 4 || seconds != 420 || strings.Contains(w.Body.String(), `"topics"`) {
		t.Fatalf("unexpected calendar: %+v", result)
	}
}
