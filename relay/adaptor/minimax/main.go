package minimax

import (
	"fmt"
	"strings"

	"github.com/songquanpeng/one-api/relay/meta"
	"github.com/songquanpeng/one-api/relay/relaymode"
)

func GetRequestURL(meta *meta.Meta) (string, error) {
	if meta.Mode != relaymode.ChatCompletions {
		return "", fmt.Errorf("unsupported relay mode %d for minimax", meta.Mode)
	}
	if meta.ActualModelName == modelM4 {
		return strings.TrimRight(meta.BaseURL, "/") + "/v1/chat/completions", nil
	}
	return fmt.Sprintf("%s/v1/text/chatcompletion_v2", meta.BaseURL), nil
}
