package foundry

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/it-play/sandrone-code-review-bot/internal/core/llm"
)

type messagesResponse struct {
	Type       string          `json:"type"`
	Model      string          `json:"model"`
	StopReason string          `json:"stop_reason"`
	Content    json.RawMessage `json:"content"`
	Usage      messageUsage    `json:"usage"`
}

func (m messagesResponse) response() (llm.Response, error) {
	var blocks []contentBlock
	if err := json.Unmarshal(m.Content, &blocks); err != nil {
		return llm.Response{}, err
	}
	result := llm.Response{Model: m.Model, FinishReason: m.StopReason, Usage: m.Usage.tokens()}
	var text strings.Builder
	for _, block := range blocks {
		switch block.Type {
		case "text":
			text.WriteString(block.Text)
		case "tool_use":
			if m.StopReason != "tool_use" {
				continue
			}
			if block.ID == "" || block.Name == "" || len(block.Input) == 0 || block.Input[0] != '{' {
				return llm.Response{}, errors.New("Foundry 도구 호출 형식이 올바르지 않습니다")
			}
			result.ToolCalls = append(result.ToolCalls, llm.ToolCall{ID: block.ID, Name: block.Name, Arguments: string(block.Input)})
		}
	}
	result.Content = text.String()
	switch m.StopReason {
	case "end_turn", "stop_sequence":
		if strings.TrimSpace(result.Content) == "" {
			return llm.Response{}, errors.New("Foundry 응답의 텍스트가 비어 있습니다")
		}
		result.FinishReason = "stop"
	case "tool_use":
		if len(result.ToolCalls) == 0 {
			return llm.Response{}, errors.New("Foundry 응답에 도구 호출이 없습니다")
		}
		result.ToolContinuation = m.Content
	case "max_tokens", "model_context_window_exceeded":
		result.FinishReason = "length"
	}
	return result, nil
}
