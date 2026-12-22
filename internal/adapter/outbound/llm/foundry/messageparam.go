package foundry

import (
	"errors"
	"fmt"
	"strings"

	"github.com/it-play/sandrone-code-review-bot/internal/core/llm"
)

type messageParam struct {
	Role    llm.Role `json:"role"`
	Content any      `json:"content"`
}

func convertMessages(history []llm.Message) (string, []messageParam, error) {
	var system []string
	var messages []messageParam
	for i := 0; i < len(history); i++ {
		m := history[i]
		switch m.Role {
		case llm.RoleSystem:
			system = append(system, m.Content)
		case llm.RoleUser:
			if m.Content != "" {
				messages = append(messages, messageParam{Role: m.Role, Content: m.Content})
			}
		case llm.RoleAssistant:
			if len(m.ToolContinuation) > 0 {
				messages = append(messages, messageParam{Role: m.Role, Content: m.ToolContinuation})
			} else if len(m.ToolCalls) > 0 {
				return "", nil, errors.New("Foundry 도구 호출의 원본 메시지가 없습니다")
			} else if m.Content != "" {
				messages = append(messages, messageParam{Role: m.Role, Content: m.Content})
			}
		case llm.RoleTool:
			var results []toolResult
			for ; i < len(history) && history[i].Role == llm.RoleTool; i++ {
				results = append(results, toolResult{Type: "tool_result", ToolUseID: history[i].ToolCallID, Content: history[i].Content})
			}
			i--
			messages = append(messages, messageParam{Role: llm.RoleUser, Content: results})
		default:
			return "", nil, fmt.Errorf("지원하지 않는 Foundry 메시지 역할 %q", m.Role)
		}
	}
	return strings.Join(system, "\n\n"), messages, nil
}
