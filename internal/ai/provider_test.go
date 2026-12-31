package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEndpointPolicy(t *testing.T) {
	t.Setenv("RSSPARROW_AI_LOCAL_URL", "http://ollama:11434/v1")
	p := Provider{Kind: "ollama", Base: LocalURL(), Model: "local"}
	if p.Validate(false, true) != nil || p.Validate(true, false) == nil {
		t.Fatal("local scope")
	}
	for _, raw := range []string{"http://ollama:11434/other", "https://user@example.com/v1", "http://example.org", "https://example.org/?secret", "https://example.org:9000"} {
		p.Base = raw
		if p.Validate(false, false) == nil {
			t.Fatal("unsafe endpoint")
		}
	}
	p.Base = OpenAI
	if p.Validate(true, false) != nil || p.Validate(false, true) == nil {
		t.Fatal("local-only")
	}
}
func TestProviderContract(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/models":
			w.Write([]byte(`{"data":[{"id":"test-model"}]}`))
		case "/v1/chat/completions":
			var req struct {
				Model    string
				Messages []struct{ Content string }
			}
			if json.NewDecoder(r.Body).Decode(&req) != nil || req.Model != "test-model" || len(req.Messages) != 2 || !strings.Contains(req.Messages[1].Content, "story") {
				t.Error("wrong request")
			}
			w.Write([]byte(`{"choices":[{"message":{"content":"result"},"finish_reason":"length"}],"usage":{"prompt_tokens":12,"completion_tokens":9}}`))
		case "/redirect/models":
			http.Redirect(w, r, "/v1/models", 302)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	t.Setenv("RSSPARROW_AI_LOCAL_URL", server.URL+"/v1")
	c := Client{Provider: Provider{Kind: "ollama", Base: LocalURL(), Model: "test-model"}}
	ctx := context.Background()
	if names, e := c.Models(ctx); e != nil || len(names) != 1 {
		t.Fatal(e)
	}
	for action := range actions {
		answer, e := c.Generate(ctx, action, "English", "title", "story", "question")
		if e != nil || !answer.Partial || answer.Text != "result" || answer.Output != 9 {
			t.Fatal(action, e)
		}
	}
	t.Setenv("RSSPARROW_AI_LOCAL_URL", server.URL+"/redirect")
	c.Base = LocalURL()
	if _, e := c.Models(ctx); e == nil {
		t.Fatal("followed redirect")
	}
}

func TestLMStudioLocal41(t *testing.T) {
	t.Setenv("RSSPARROW_AI_LOCAL_URL", "http://127.0.0.1:1234/v1")
	p := Provider{Kind: "lmstudio", Base: LocalURL(), Embedding: "text-embedding-bge-m3"}
	if p.Validate(false, true) != nil || p.Validate(true, false) == nil {
		t.Fatal("local provider policy")
	}
	p.Base = "https://example.org/v1"
	if p.Validate(false, false) == nil {
		t.Fatal("unapproved endpoint")
	}
}
