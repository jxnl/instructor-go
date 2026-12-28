package openai

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jxnl/instructor-go/pkg/instructor/core"
	openai "github.com/sashabaranov/go-openai"
)

func TestCreateChatCompletion_EmptyChoices(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"chatcmpl-1","object":"chat.completion","choices":[],"usage":{"prompt_tokens":3,"completion_tokens":0,"total_tokens":3}}`))
	}))
	defer server.Close()

	config := openai.DefaultConfig("test-key")
	config.BaseURL = server.URL

	type Person struct {
		Name string `json:"name"`
	}

	for _, mode := range []core.Mode{core.ModeJSON, core.ModeJSONStrict, core.ModeJSONSchema} {
		t.Run(string(mode), func(t *testing.T) {
			client := FromOpenAI(
				openai.NewClientWithConfig(config),
				core.WithMode(mode),
				core.WithMaxRetries(0),
			)

			var person Person
			resp, err := client.CreateChatCompletion(
				context.Background(),
				openai.ChatCompletionRequest{
					Model: openai.GPT4o,
					Messages: []openai.ChatCompletionMessage{
						{Role: openai.ChatMessageRoleUser, Content: "Extract: John"},
					},
				},
				&person,
			)
			if err == nil {
				t.Fatal("expected an error for a response with no choices, got nil")
			}
			if resp.Usage.TotalTokens != 3 {
				t.Errorf("Usage.TotalTokens = %d, want 3", resp.Usage.TotalTokens)
			}
		})
	}
}
