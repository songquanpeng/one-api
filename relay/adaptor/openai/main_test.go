package openai_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/songquanpeng/one-api/relay/adaptor/openai"
	"github.com/songquanpeng/one-api/relay/model"
	"github.com/songquanpeng/one-api/relay/relaymode"
)

func TestStreamHandlerDataPrefix(t *testing.T) {
	const (
		chat       = `{"choices":[{"index":0,"delta":{"content":"hello"}}]}`
		completion = `{"choices":[{"index":0,"text":"hello"}]}`
		empty      = `{"choices":[]}`
		usage      = `{"choices":[],"usage":{"prompt_tokens":2,"completion_tokens":1,"total_tokens":3}}`
		done       = "[DONE]"
	)
	tests := []struct {
		name      string
		path      string
		mode      int
		upstream  []string
		forwarded []string
		wantUsage *model.Usage
	}{
		{
			name:      "chat",
			path:      "/v1/chat/completions",
			mode:      relaymode.ChatCompletions,
			upstream:  []string{empty, chat, usage, done},
			forwarded: []string{chat, usage, done},
			wantUsage: &model.Usage{PromptTokens: 2, CompletionTokens: 1, TotalTokens: 3},
		},
		{
			name:      "completion",
			path:      "/v1/completions",
			mode:      relaymode.Completions,
			upstream:  []string{completion},
			forwarded: []string{completion, done},
		},
	}
	formats := []struct {
		name   string
		prefix string
	}{
		{name: "with_space", prefix: "data: "},
		{name: "without_space", prefix: "data:"},
	}

	for _, tt := range tests {
		for _, format := range formats {
			t.Run(tt.name+"/"+format.name, func(t *testing.T) {
				var body strings.Builder
				body.WriteString(": keep-alive\n\n")
				for _, payload := range tt.upstream {
					body.WriteString(format.prefix + payload + "\n\n")
				}
				resp := &http.Response{Body: io.NopCloser(strings.NewReader(body.String()))}
				recorder := httptest.NewRecorder()
				ctx, _ := gin.CreateTestContext(recorder)
				ctx.Request = httptest.NewRequest(http.MethodPost, tt.path, nil)

				streamErr, text, usage := openai.StreamHandler(ctx, resp, tt.mode)

				require.Nil(t, streamErr)
				assert.Equal(t, "hello", text)
				assert.Equal(t, tt.wantUsage, usage)
				wantBody := "data: " + strings.Join(tt.forwarded, "\n\ndata: ") + "\n\n"
				assert.Equal(t, wantBody, recorder.Body.String())
			})
		}
	}
}
