package ai

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOpenAICompatibleChatAndStream(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret" {
			http.Error(w, "unauthorized", 401)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/chat/completions") && r.Header.Get("Accept") == "stream" {
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"hel\"}}]}\n\ndata: {\"choices\":[{\"delta\":{\"content\":\"lo\"}}]}\n\ndata: [DONE]\n\n")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"pong"}}],"usage":{"prompt_tokens":2,"completion_tokens":1}}`)
	}))
	defer server.Close()
	store := NewMemoryCredentialStore()
	_ = store.Set("ai", "fixture", "secret")
	provider, err := NewOpenAICompatible("fixture", server.URL, "ai", "fixture", store, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	response, err := provider.Chat(context.Background(), Request{ProviderID: "fixture", ModelID: "model", Messages: []Message{{Role: "user", Content: "ping"}}})
	if err != nil || response.Content != "pong" || response.OutputTokens != 1 {
		t.Fatalf("response=%+v err=%v", response, err)
	}
	var chunks []string
	if err := provider.ChatStream(context.Background(), Request{ProviderID: "fixture", ModelID: "model", Messages: []Message{{Role: "user", Content: "ping"}}}, func(event StreamEvent) error { chunks = append(chunks, event.Delta); return nil }); err != nil || strings.Join(chunks, "") != "hello" {
		t.Fatalf("chunks=%v err=%v", chunks, err)
	}
}

func TestOpenAICompatibleMissingCredential(t *testing.T) {
	provider, err := NewOpenAICompatible("fixture", "http://127.0.0.1", "ai", "missing", NewMemoryCredentialStore(), http.DefaultClient)
	if err != nil {
		t.Fatal(err)
	}
	_, err = provider.Chat(context.Background(), Request{ModelID: "model"})
	var ge *GatewayError
	if err == nil || !errors.As(err, &ge) || ge.Code != CredentialMissing {
		t.Fatalf("error=%v", err)
	}
}
