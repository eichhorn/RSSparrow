package web

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"github.com/eichhorn/rssparrow/internal/ai"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func checkAI38(t *testing.T, db *sql.DB, call func(string, string, string, int) string) {
	t.Helper()
	var hits atomic.Int32
	key := rand.Text()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+key {
			t.Error("bad credential")
		}
		if r.URL.Path == "/v1/models" {
			w.Write([]byte(`{"data":[{"id":"test"}]}`))
			return
		}
		if r.URL.Path == "/v1/embeddings" {
			var req struct {
				Model string
				Input []string
			}
			if json.NewDecoder(r.Body).Decode(&req) != nil || req.Model != "vectors" {
				t.Error("wrong embedding payload")
			}
			var data []any
			for i, text := range req.Input {
				if strings.Contains(text, "PrivateFixture") {
					t.Error("premium content sent")
				}
				vec := []int{1, 0}
				if strings.HasPrefix(text, "KeywordOnly") {
					vec = []int{0, 1}
				}
				data = append(data, map[string]any{"index": i, "embedding": vec})
			}
			json.NewEncoder(w).Encode(map[string]any{"data": data})
			return
		}
		if r.URL.Path != "/v1/chat/completions" {
			t.Error("unexpected route")
		}
		hits.Add(1)
		w.Write([]byte(`{"choices":[{"message":{"content":"Summary"}}],"usage":{"prompt_tokens":15,"completion_tokens":5}}`))
	}))
	defer srv.Close()
	t.Setenv("RSSPARROW_AI_LOCAL_URL", srv.URL+"/v1")
	t.Setenv("RSSPARROW_AI_KEY_FILE", "")
	encode := func(v any) string { b, _ := json.Marshal(v); return string(b) }
	type update struct {
		Settings      aiSettings
		Revision, Key string
	}
	read := func(path string) update {
		var u update
		data := call("GET", path, "", 200)
		if strings.Contains(data, key) || json.Unmarshal([]byte(data), &u) != nil {
			t.Fatal("unsafe settings")
		}
		return u
	}
	const path = "articles/1/ai"
	call("POST", path, `{"action":"short"}`, 403)
	p := read("admin/ai")
	p.Settings.Enabled = true
	p.Settings.LocalOnly = true
	p.Settings.Limit = 1
	p.Settings.Provider = ai.Provider{Kind: "ollama", Base: ai.LocalURL(), Model: "test", Input: 2, Output: 4}
	p.Key = key
	call("POST", "admin/ai/models", encode(p), 200)
	call("PUT", "admin/ai", encode(p), 200)
	read("admin/ai")
	u := read("ai")
	u.Settings.Enabled = true
	u.Settings.Own = true
	call("PUT", "ai", encode(u), 403)
	u.Settings.Own = false
	u.Settings.Exclude = []int64{1}
	call("PUT", "ai", encode(u), 200)
	u = read("ai")
	ask := func(action string, status int) string {
		return call("POST", path, encode(map[string]string{"action": action, "revision": u.Revision}), status)
	}
	ask("short", 403)
	u.Settings.Exclude = nil
	call("PUT", "ai", encode(u), 200)
	ask("short", 409)
	u = read("ai")
	if !strings.Contains(ask("short", 200), "Summary") || !strings.Contains(ask("short", 200), `"cached":true`) {
		t.Fatal("missing cached result")
	}
	ask("points", 429)
	call("DELETE", "ai", "", 200)
	ask("short", 429)
	if hits.Load() != 1 {
		t.Fatal("unexpected generation")
	}
	p = read("admin/ai")
	p.Settings.Provider.Embedding = "vectors"
	p.Settings.Provider.Model = ""
	p.Settings.Limit = 10
	call("PUT", "admin/ai", encode(p), 200)
	if _, err := db.Exec(`INSERT INTO articles(id,owner,feed,uid,title,url,content,published,access_state) OVERRIDING SYSTEM VALUE SELECT 89000+n,1,1,convert_to('semantic'||n,'UTF8'),title,'','Test',floor(extract(epoch FROM now()))::bigint,CASE WHEN n=3 THEN 'premium' ELSE (SELECT access_state FROM articles WHERE id=1) END FROM (VALUES(1,'Summit'),(2,'KeywordOnly hiking'),(3,'PrivateFixture')) items(n,title)`); err != nil {
		t.Fatal(err)
	}
	status := func() searchStatus {
		var d searchStatus
		if json.Unmarshal([]byte(call("GET", "semantic", "", 200)), &d) != nil {
			t.Fatal("status")
		}
		return d
	}
	d := status()
	data := map[string]any{"revision": d.Revision, "generation": d.Generation, "endpoint": d.Endpoint, "model": d.Model, "local": d.Local, "days": 30}
	call("PUT", "semantic", encode(data), 400)
	data["consent"] = true
	call("PUT", "semantic", encode(data), 200)
	server := Server{db: db}
	server.indexNext(t.Context())
	server.indexNext(t.Context())
	d = status()
	if d.Indexed < 2 || d.Running || d.Issue != "" || d.Bytes == 0 {
		t.Fatalf("index status %+v", d)
	}
	data["generation"] = d.Generation
	data["query"] = "hiking"
	data["mode"] = "semantic"
	result := call("POST", "semantic", encode(data), 200)
	if !strings.Contains(result, "Summit") || !strings.Contains(result, "KeywordOnly") || strings.Contains(result, "PrivateFixture") {
		t.Fatal(result)
	}
	data["mode"] = "hybrid"
	result = call("POST", "semantic", encode(data), 200)
	if !strings.Contains(result, "Summit") || !strings.Contains(result, "KeywordOnly") {
		t.Fatal(result)
	}
	data["minimum"] = 1.1
	call("POST", "semantic", encode(data), 400)
	data["minimum"] = 0.9
	data["filter"] = "unknown:test"
	call("POST", "semantic", encode(data), 422)
	data["filter"] = "is:unread after:now-4w NOT (beta OR betaversion)"
	data["query"] = "hiking missingword"
	result = call("POST", "semantic", encode(data), 200)
	if strings.Contains(result, "KeywordOnly") || strings.Contains(result, `"keyword":true`) || !strings.Contains(result, "Summit") {
		t.Fatal(result)
	}
	data["filter"] = "NOT Summit"
	data["mode"] = "semantic"
	data["query"] = ""
	data["similar"] = 89003
	call("POST", "semantic", encode(data), 404)
	data["similar"] = 89001
	result = call("POST", "semantic", encode(data), 200)
	if strings.Contains(result, "Summit") || strings.Contains(result, "KeywordOnly") {
		t.Fatal(result)
	}
	delete(data, "similar")
	checkGroups42(t, db, call)
	call("DELETE", "semantic", "", 200)
	if status().Generation != 0 {
		t.Fatal("index not removed")
	}
	data["generation"] = 0
	call("PUT", "semantic", encode(data), 200)
	if _, err := db.Exec("DELETE FROM articles WHERE id BETWEEN 89001 AND 89003"); err != nil {
		t.Fatal(err)
	}
	p = read("admin/ai")
	p.Settings.Enabled = false
	call("PUT", "admin/ai", encode(p), 200)
	ask("short", 403)
	var count int
	if err := db.QueryRow("SELECT count(*) FROM search_jobs").Scan(&count); err != nil || count != 0 {
		t.Fatal("consent not revoked")
	}
}
