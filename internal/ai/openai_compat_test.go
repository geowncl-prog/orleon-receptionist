package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/geowncl-prog/orleon-receptionist/internal/receptionist"
)

func TestOpenAICompatClient_SimulatedProviderIntegration(t *testing.T) {
	var gotAuth, gotModel string
	var gotMsgs int

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			http.NotFound(w, r)
			return
		}
		gotAuth = r.Header.Get("Authorization")
		var req chatCompletionReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}
		gotModel = req.Model
		gotMsgs = len(req.Messages)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"We are open Mon-Sat 9:00 AM - 6:00 PM."}}]}`))
	}))
	defer srv.Close()

	// Blocked when AllowLocal=false (SSRF guard on 127.0.0.1).
	if _, err := NewOpenAICompatClient(Config{
		BaseURL: srv.URL + "/v1", APIKey: "test-key", Model: "mock-model", AllowLocal: false,
	}); err == nil {
		t.Fatalf("expected localhost mock provider rejected when AllowLocal=false")
	}

	// Allowed when AllowLocal=true (simulating local Ollama / local test mock).
	client, err := NewOpenAICompatClient(Config{
		BaseURL: srv.URL + "/v1", APIKey: "test-byok-key", Model: "llama-test", AllowLocal: true,
	})
	if err != nil {
		t.Fatalf("NewOpenAICompatClient: %v", err)
	}
	reply, err := client.Complete(context.Background(), []receptionist.Message{
		{Role: receptionist.RoleSystem, Content: "Answer only from facts."},
		{Role: receptionist.RoleUser, Content: "What are your hours?"},
	}, 200)
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if !strings.Contains(reply, "Mon-Sat 9:00 AM - 6:00 PM") {
		t.Errorf("unexpected reply: %q", reply)
	}
	if gotAuth != "Bearer test-byok-key" || gotModel != "llama-test" || gotMsgs != 2 {
		t.Errorf("unexpected provider request: auth=%q model=%q msgs=%d", gotAuth, gotModel, gotMsgs)
	}

	// Zero-API-key remote endpoint returns nil (preserves zero platform-funded AI policy).
	nilClient, err := NewOpenAICompatClient(Config{
		BaseURL: "https://api.groq.com/openai/v1", APIKey: "", Model: "llama-3.1-8b-instant",
	})
	if err != nil || nilClient != nil {
		t.Fatalf("expected (nil, nil) when remote AI_API_KEY is empty, got (%v, %v)", nilClient, err)
	}
}
