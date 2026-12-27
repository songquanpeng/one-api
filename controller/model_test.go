package controller

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/songquanpeng/one-api/common/ctxkey"
)

func TestRetrieveCustomModel(t *testing.T) {
	const id = "custom-chat-1.0"
	router := gin.New()
	router.Use(func(c *gin.Context) { c.Set(ctxkey.AvailableModels, id) })
	router.GET("/v1/models", ListModels)
	router.GET("/v1/models/:model", RetrieveModel)
	request := func(path string) []byte {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/models"+path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /v1/models%s: %d", path, rec.Code)
		}
		return rec.Body.Bytes()
	}

	var list struct{ Data []json.RawMessage }
	if err := json.Unmarshal(request(""), &list); err != nil || len(list.Data) != 1 {
		t.Fatalf("expected one custom model, got %v (%v)", list, err)
	}
	if detail := request("/" + id); string(detail) != string(list.Data[0]) {
		t.Fatalf("listed %s but retrieved %s", list.Data[0], detail)
	}
	var missing struct{ Error struct{ Code string } }
	if err := json.Unmarshal(request("/another-model"), &missing); err != nil || missing.Error.Code != "model_not_found" {
		t.Fatalf("unexpected result for an unlisted model: %v (%v)", missing, err)
	}
}
