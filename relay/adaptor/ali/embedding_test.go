package ali

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/songquanpeng/one-api/common/ctxkey"
	"github.com/songquanpeng/one-api/relay/adaptor/openai"
	"github.com/songquanpeng/one-api/relay/meta"
	"github.com/songquanpeng/one-api/relay/model"
	"github.com/songquanpeng/one-api/relay/relaymode"
)

func TestEmbeddingResponseUsage(t *testing.T) {
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Set(ctxkey.RequestModel, "text-embedding-v2")
	resp := &http.Response{
		StatusCode: http.StatusOK,
		Body: io.NopCloser(strings.NewReader(`{
			"output": {"embeddings": [{"text_index": 0, "embedding": [0.5]}]},
			"usage": {"total_tokens": 8}
		}`)),
	}
	adaptor := &Adaptor{}
	usage, err := adaptor.DoResponse(c, resp, &meta.Meta{Mode: relaymode.Embeddings})
	if err != nil {
		t.Fatalf("DoResponse failed: %+v", err)
	}
	want := model.Usage{PromptTokens: 8, TotalTokens: 8}
	if usage == nil || *usage != want {
		t.Errorf("usage returned for billing = %+v, want %+v", usage, want)
	}

	var response openai.EmbeddingResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode embedding response: %v", err)
	}
	if response.Usage != want {
		t.Errorf("usage sent to client = %+v, want %+v", response.Usage, want)
	}
}
