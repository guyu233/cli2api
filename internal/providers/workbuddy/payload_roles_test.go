package workbuddy

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/caigee-cmd/cli2api/internal/providers"
	"github.com/caigee-cmd/cli2api/internal/translate"
)

func TestChatStreamRawKeepsUnknownMembers(t *testing.T) {
	var got map[string]any
	client, store := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &got)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, `data: {"choices":[{"delta":{"content":"ok"}}]}`+"\n\ndata: [DONE]\n\n")
	}))
	payload, _ := Credential{AccessToken: "at", UID: "u1", Domain: "codebuddy.cn", ExpiresAt: 4102444800}.Encode()
	store.items = map[string][]byte{"acc1": payload}
	raw := []byte(`{
		"model":"client-model",
		"stream":false,
		"metadata":{"trace":"keep-me"},
		"messages":[
			{"role":"developer","content":"rules"},
			{"role":"user","content":"hi"}
		]
	}`)
	resp, _, err := client.ChatStreamRaw(context.Background(), "acc1", raw, translate.ChatRequest{Model: "client-model"}, providers.RequestOptions{Model: "upstream-model"})
	if err != nil {
		t.Fatalf("native stream: %v", err)
	}
	defer resp.Body.Close()
	_, _ = io.ReadAll(resp.Body)
	if got["model"] != "upstream-model" || got["stream"] != true {
		t.Fatalf("model/stream not rewritten: %+v", got)
	}
	if _, ok := got["metadata"].(map[string]any); !ok {
		t.Fatalf("unknown top-level member dropped: %+v", got)
	}
	messages, _ := got["messages"].([]any)
	if len(messages) != 2 {
		t.Fatalf("messages changed: %+v", messages)
	}
	first, _ := messages[0].(map[string]any)
	if first["role"] != "system" {
		t.Fatalf("developer role not normalized: %+v", first)
	}
}

func TestPrepareBodyNormalizesDeveloperRole(t *testing.T) {
	raw := []byte(`{
		"model":"deepseek-v4.1-flash",
		"messages":[
			{"role":"developer","content":"plugin instructions"},
			{"role":"developer","content":"more rules"},
			{"role":"user","content":"hi"}
		]
	}`)
	out := PrepareBody(raw)
	var body map[string]any
	if err := json.Unmarshal(out, &body); err != nil {
		t.Fatal(err)
	}
	messages, _ := body["messages"].([]any)
	if len(messages) != 3 {
		t.Fatalf("messages=%v", messages)
	}
	first, _ := messages[0].(map[string]any)
	second, _ := messages[1].(map[string]any)
	if first["role"] != "system" || second["role"] != "system" {
		t.Fatalf("developer role leaked: %v", messages)
	}
	if first["content"] != "plugin instructions" {
		t.Fatalf("content changed: %v", first)
	}
}
