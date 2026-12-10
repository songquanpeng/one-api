package ratio

import (
	"encoding/json"
	"testing"

	"github.com/songquanpeng/one-api/relay/channeltype"
	"github.com/songquanpeng/one-api/relay/model"
)

func TestMinimaxM4Quota(t *testing.T) {
	const name = "MiniMax-M4"
	channel := channeltype.Minimax
	if got := GetModelRatio(name, channel); got != 0.4 {
		t.Fatalf("input ratio = %v", got)
	}
	if got := GetCompletionRatio(name, channel); got != 3.875 {
		t.Fatalf("completion ratio = %v", got)
	}
	for _, tc := range []struct {
		name string
		raw  string
		want float64
	}{
		{"no cache details", `{"prompt_tokens":24}`, 24},
		{"partial hit", `{"prompt_tokens":24,"prompt_tokens_details":{"cached_tokens":16}}`, 9},
		{"full hit", `{"prompt_tokens":16,"prompt_tokens_details":{"cached_tokens":16}}`, 1},
		{"invalid hit count", `{"prompt_tokens":8,"prompt_tokens_details":{"cached_tokens":16}}`, 8},
		{"negative hit count", `{"prompt_tokens":8,"prompt_tokens_details":{"cached_tokens":-1}}`, 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var usage model.Usage
			if err := json.Unmarshal([]byte(tc.raw), &usage); err != nil {
				t.Fatal(err)
			}
			if got := BillablePromptTokens(name, channel, &usage); got != tc.want {
				t.Fatalf("billable prompt = %v, want %v", got, tc.want)
			}
			if got := BillablePromptTokens(name, channeltype.OpenAI, &usage); got != float64(usage.PromptTokens) {
				t.Fatalf("unexpected cached discount for a different channel: %v", got)
			}
		})
	}
}

func TestMinimaxM4ConfiguredRatiosTakePrecedence(t *testing.T) {
	const name = "MiniMax-M4"
	oldInput, hadInput := ModelRatio[name]
	oldCompletion, hadCompletion := CompletionRatio[name]
	t.Cleanup(func() {
		if hadInput {
			ModelRatio[name] = oldInput
		} else {
			delete(ModelRatio, name)
		}
		if hadCompletion {
			CompletionRatio[name] = oldCompletion
		} else {
			delete(CompletionRatio, name)
		}
	})
	ModelRatio[name] = 0.7
	CompletionRatio[name] = 6
	if GetModelRatio(name, channeltype.Minimax) != 0.7 || GetCompletionRatio(name, channeltype.Minimax) != 6 {
		t.Fatal("configured model and completion ratios must override the defaults")
	}
}
