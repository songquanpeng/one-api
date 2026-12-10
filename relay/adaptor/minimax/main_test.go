package minimax

import (
	"testing"

	"github.com/songquanpeng/one-api/relay/meta"
	"github.com/songquanpeng/one-api/relay/relaymode"
	"github.com/stretchr/testify/require"
)

func TestChatEndpoints(t *testing.T) {
	for _, tc := range []struct{ base, model, url string }{
		{"https://api.minimax.chat", "MiniMax-M4", "https://api.minimax.chat/v1/chat/completions"},
		{"https://api.minimaxi.com", "MiniMax-M4", "https://api.minimaxi.com/v1/chat/completions"},
		{"https://api.minimax.io", "MiniMax-M4", "https://api.minimax.io/v1/chat/completions"},
		{"https://proxy.example/minimax/", "MiniMax-M4", "https://proxy.example/minimax/v1/chat/completions"},
		{"https://api.minimax.chat", "abab6.5-chat", "https://api.minimax.chat/v1/text/chatcompletion_v2"},
	} {
		t.Run(tc.base+"/"+tc.model, func(t *testing.T) {
			got, err := GetRequestURL(&meta.Meta{BaseURL: tc.base, ActualModelName: tc.model, Mode: relaymode.ChatCompletions})
			require.NoError(t, err)
			require.Equal(t, tc.url, got)
		})
	}
	_, err := GetRequestURL(&meta.Meta{ActualModelName: "MiniMax-M4", Mode: relaymode.Embeddings})
	require.Error(t, err)
}

func TestModelListIncludesM4(t *testing.T) {
	require.Contains(t, ModelList, "MiniMax-M4")
	require.Contains(t, ModelList, "abab6.5-chat")
}
