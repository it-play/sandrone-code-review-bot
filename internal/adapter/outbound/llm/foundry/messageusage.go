package foundry

import "github.com/it-play/sandrone-code-review-bot/internal/core/llm"

type messageUsage struct {
	InputTokens              int `json:"input_tokens"`
	CacheReadInputTokens     int `json:"cache_read_input_tokens"`
	CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
	OutputTokens             int `json:"output_tokens"`
}

func (u messageUsage) tokens() llm.Usage {
	input := u.InputTokens + u.CacheCreationInputTokens + u.CacheReadInputTokens
	return llm.Usage{PromptTokens: input, CompletionTokens: u.OutputTokens, TotalTokens: input + u.OutputTokens}
}
