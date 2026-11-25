package llm

import "encoding/json"

type Message struct {
	Role             Role
	Content          string
	ToolCallID       string
	ToolContinuation json.RawMessage `json:"-"`
	ToolCalls        []ToolCall
}
