package foundry

import (
	"encoding/json"
	"errors"

	"github.com/it-play/sandrone-code-review-bot/internal/adapter/outbound/llm/provider"
	"github.com/it-play/sandrone-code-review-bot/internal/core/llm"
)

type messagesProtocol struct {
	model   string
	profile provider.RequestProfile
}

func (p messagesProtocol) Encode(request llm.Request) (any, error) {
	system, messages, err := convertMessages(request.Messages)
	if err != nil {
		return nil, err
	}
	output := outputConfig{Effort: p.profile.ReasoningEffort}
	if request.ForceJSON && request.ResponseSchema != nil {
		output.Format = &outputFormat{Type: "json_schema", Schema: request.ResponseSchema.Schema}
	}
	payload := messagesRequest{
		Model:        p.model,
		MaxTokens:    p.profile.Identity(request).MaxOutputTokens,
		System:       system,
		Messages:     messages,
		OutputConfig: output,
	}
	for _, tool := range request.Tools {
		payload.Tools = append(payload.Tools, toolDefinition{Name: tool.Name, Description: tool.Description, InputSchema: tool.Parameters})
	}
	return payload, nil
}

func (messagesProtocol) Decode(raw []byte) (llm.Response, error) {
	var message messagesResponse
	if err := json.Unmarshal(raw, &message); err != nil {
		return llm.Response{}, err
	}
	if message.Type != "message" || message.StopReason == "" {
		return llm.Response{}, errors.New("Foundry 응답에 메시지 또는 종료 사유가 없습니다")
	}
	return message.response()
}
