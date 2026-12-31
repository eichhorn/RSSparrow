package web

import (
	"database/sql"
	"strings"
	"testing"
)

func TestSemanticGroups42(t *testing.T) {
	seed := report42{ID: 1, Feed: 1, Title: "Docker Engine critical patch 12", Published: 700000, vector: []float32{1, 0}, isolated: true}
	seed.describe()
	for _, tc := range []struct {
		title string
		score float32
		age   int64
		want  string
	}{
		{"Docker Engine patch critical 12", .99, 300, "semantic"},
		{"Docker Engine security advisory 12", .79, 1000, "related"},
		{"Docker Engine security advisory 13", .99, 1000, ""},
		{"Docker Engine dashboard 12", .64, 1000, ""},
		{"Docker Engine security advisory 12", .82, 130000, ""},
		{"Docker Engine patch critical 12", .99, 610000, ""},
		{"Alpine skiing forecast 12", .99, 10, ""},
	} {
		b := report42{ID: 2, Feed: 2, Title: tc.title, Published: seed.Published - tc.age, vector: []float32{tc.score, 0}, isolated: true}
		b.describe()
		links := groups42([]report42{seed, b}, true, true)
		got := ""
		if len(links) > 0 {
			got = links[0].Reason
		}
		if got != tc.want {
			t.Errorf("%s: got %q want %q", tc.title, got, tc.want)
		}
		b.isolated = false
		if links = groups42([]report42{seed, b}, true, true); len(links) > 0 {
			t.Fatal("overrode an existing group")
		}
	}
}

func checkGroups42(t *testing.T, db *sql.DB, call func(string, string, string, int) string) {
	t.Helper()
	for _, q := range []string{
		`INSERT INTO feeds(id,owner,url,title) OVERRIDING SYSTEM VALUE VALUES(89004,1,'https://example.invalid/groups','Second source')`,
		`UPDATE articles SET title='Vectorfixture Docker Engine critical patch',published=published-1 WHERE id=89001`,
		`UPDATE articles SET title='Vectorfixture Engine Docker critical patch',published=published-2 WHERE id=89002`,
		`INSERT INTO articles(id,owner,feed,uid,title,url,content,published) OVERRIDING SYSTEM VALUE SELECT 89004,1,89004,uid,'Vectorfixture Docker Engine security advisory','','Report',published-3 FROM articles WHERE id=89001`,
		`UPDATE copy_index SET anchor=article WHERE article IN (89001,89002,89004)`,
		`UPDATE copy_index SET event_id=article WHERE article IN (89001,89002,89004)`,
		`DELETE FROM search_vectors WHERE article IN (89001,89002)`,
		`INSERT INTO search_vectors(generation,article,edition,embedding) SELECT j.generation,a.id,a.edition,CASE WHEN a.id=89004 THEN ARRAY[0.8,0.6] ELSE ARRAY[1,0] END FROM articles a JOIN search_jobs j ON j.owner=a.owner WHERE a.id IN (89001,89002,89004)`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	const base = "articles?q=Vectorfixture&aiGroups=1&group=smart"
	check := func(path string, n int) {
		t.Helper()
		raw := call("GET", path, "", 200)
		if strings.Count(raw, "Vectorfixture") != n {
			t.Fatal(path, raw)
		}
	}
	check(base, 2)
	check(base+"&copies=89001", 2)
	check(base+"&cluster=1", 1)
	check(base+"&cluster=1&event=89001", 3)
	check("articles?q=Vectorfixture&group=exact&aiGroups=1", 3)
	if _, err := db.Exec("UPDATE copy_index SET separate=true WHERE article=89002"); err != nil {
		t.Fatal(err)
	}
	check(base, 3)
	if _, err := db.Exec("DELETE FROM feeds WHERE id=89004"); err != nil {
		t.Fatal(err)
	}
}
