package llm

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/user/ai-sh/internal/config"
)

// gpt-oss needs headroom for hidden reasoning; other models must not be sent
// reasoning_effort, and an empty reply must not reach the run prompt.
func TestCloudReasoningModels(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	cases := []struct {
		model, content, effort string
		tokens                 float64
		wantErr                bool
	}{
		{"openai/gpt-oss-120b", "ls -la", "low", 1024, false},
		{"devstral-medium-latest", "ls -la", "", 220, false},
		{"openai/gpt-oss-120b", "", "low", 1024, true},
	}
	for _, tc := range cases {
		var got map[string]any
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(body, &got)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"choices": []any{map[string]any{"message": map[string]string{"content": tc.content}}},
			})
		}))

		p, err := newCloud(config.Config{Provider: "custom", Model: tc.model, BaseURL: srv.URL, APIKey: "k"})
		if err != nil {
			t.Fatal(err)
		}
		reply, err := p.Generate([]Message{{Role: "user", Content: "list files"}})
		srv.Close()

		if (err != nil) != tc.wantErr || reply != tc.content {
			t.Errorf("%s: reply %q, err %v", tc.model, reply, err)
		}
		effort, _ := got["reasoning_effort"].(string)
		if effort != tc.effort || got["max_tokens"] != tc.tokens {
			t.Errorf("%s: effort %q, max_tokens %v", tc.model, effort, got["max_tokens"])
		}
	}
}
