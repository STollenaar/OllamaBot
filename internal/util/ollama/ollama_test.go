package ollama

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stollenaar/ollamabot/internal/util"
)

func TestBaseURL(t *testing.T) {
	cases := map[string]string{
		"llm.example.com/chat/completions":          "https://llm.example.com",
		"llm.example.com/":                          "https://llm.example.com",
		"http://localhost:4000/v1/chat/completions": "http://localhost:4000/v1",
		"https://llm.example.com/v1":                "https://llm.example.com/v1",
	}
	for in, want := range cases {
		util.ConfigFile.OLLAMA_URL = in
		if got := baseURL(); got != want {
			t.Errorf("baseURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestChatAndListModels(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer sk-test" {
			t.Errorf("Authorization = %q", got)
		}
		switch r.URL.Path {
		case "/chat/completions":
			var req ChatRequest
			json.NewDecoder(r.Body).Decode(&req)
			if req.Model != "qwen" || len(req.Messages) != 2 || req.Stream {
				t.Errorf("unexpected request: %+v", req)
			}
			w.Write([]byte(`{"choices":[{"index":0,"message":{"role":"assistant","content":"hi there"}}]}`))
		case "/models":
			w.Write([]byte(`{"data":[{"id":"qwen"},{"id":"llama"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	util.ConfigFile.OLLAMA_URL = srv.URL + "/chat/completions"
	util.ConfigFile.OLLAMA_AUTH_TYPE = "api_key"
	util.ConfigFile.OLLAMA_API_KEY = "sk-test"

	reply, err := Chat(context.Background(), "qwen", []Message{
		{Role: RoleSystem, Content: "be nice"},
		{Role: RoleUser, Content: "hello"},
	})
	if err != nil || reply.Content != "hi there" || reply.Role != RoleAssistant {
		t.Fatalf("Chat = %+v, %v", reply, err)
	}

	models, err := ListModels(context.Background())
	if err != nil || len(models) != 2 || models[0].ID != "qwen" {
		t.Fatalf("ListModels = %+v, %v", models, err)
	}
}
