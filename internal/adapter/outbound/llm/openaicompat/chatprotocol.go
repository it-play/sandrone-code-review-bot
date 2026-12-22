package openaicompat

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/it-play/sandrone-code-review-bot/internal/adapter/outbound/llm/provider"
	"github.com/it-play/sandrone-code-review-bot/internal/core/llm"
)

type chatProtocol struct {
	model          string
	capability     llm.Capability
	requestProfile provider.RequestProfile
}

func (c chatProtocol) Encode(request llm.Request) (any, error) {
	payload := c.chatRequest(request)
	if request.ForceJSON && c.capability.JSONMode && (len(request.Tools) == 0 || c.requestProfile.ForceJSONWithTools) {
		payload.ResponseFormat = &responseFormat{Type: "json_object"}
		if schema := request.ResponseSchema; schema != nil && c.requestProfile.StructuredOutput {
			payload.ResponseFormat = &responseFormat{Type: "json_schema", JSONSchema: &responseJSONSchema{Name: schema.Name, Strict: true, Schema: schema.Schema}}
			if c.requestProfile.RequireParameters {
				payload.Provider = &providerPreferences{RequireParameters: true}
			}
		}
	}
	if c.capability.ToolCalling {
		payload.Tools = toChatTools(request.Tools)
		if len(payload.Tools) > 0 {
			payload.ParallelToolCalls = c.requestProfile.ParallelToolCalls
		}
	}

	return payload, nil
}

func (c chatProtocol) Decode(raw []byte) (llm.Response, error) {
	var decoded chatResponse
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return llm.Response{}, err
	}
	if len(decoded.Choices) == 0 {
		return llm.Response{}, errors.New("응답에 선택지가 없습니다")
	}
	choice := decoded.Choices[0]
	content := choice.Message.Content
	if c.requestProfile.StripLeadingEmptyThought {
		content = strings.TrimPrefix(content, "<|channel>thought\n<channel|>")
	}
	return llm.Response{
		Content:      content,
		ToolCalls:    fromChatToolCalls(choice.Message.ToolCalls),
		Model:        decoded.Model,
		FinishReason: choice.FinishReason,
		Usage: llm.Usage{
			PromptTokens:     decoded.Usage.PromptTokens,
			CompletionTokens: decoded.Usage.CompletionTokens,
			TotalTokens:      decoded.Usage.TotalTokens,
		},
	}, nil
}

func (c chatProtocol) chatRequest(request llm.Request) chatRequest {
	payload := chatRequest{
		Model:           c.model,
		Messages:        toChatMessages(request.Messages),
		Temperature:     c.requestProfile.Temperature,
		TopP:            c.requestProfile.TopP,
		ReasoningEffort: c.requestProfile.ReasoningEffort,
	}
	if c.requestProfile.UseRequestTemperature && request.Temperature != 0 {
		temperature := request.Temperature
		payload.Temperature = &temperature
	}
	maxOutputTokens := c.requestProfile.Identity(request).MaxOutputTokens
	if c.requestProfile.UseMaxCompletionTokens {
		payload.MaxCompletionTokens = maxOutputTokens
	} else {
		payload.MaxTokens = maxOutputTokens
	}
	if effort := c.requestProfile.NestedReasoningEffort; effort != "" || c.requestProfile.ReasoningEnabled != nil {
		payload.Reasoning = &reasoningConfig{Effort: effort, Enabled: c.requestProfile.ReasoningEnabled, Exclude: c.requestProfile.ExcludeReasoning}
	}
	if enabled := c.requestProfile.ThinkingEnabled; enabled != nil {
		payload.ChatTemplateKwargs = &chatTemplateKwargs{EnableThinking: *enabled}
	}
	return payload
}

func toChatMessages(messages []llm.Message) []chatMessage {
	converted := make([]chatMessage, 0, len(messages))
	for _, message := range messages {
		entry := chatMessage{
			Role:       string(message.Role),
			Content:    message.Content,
			ToolCallID: message.ToolCallID,
		}
		for _, call := range message.ToolCalls {
			convertedCall := chatToolCall{
				ID:       call.ID,
				Type:     "function",
				Function: chatFunctionCall{Name: call.Name, Arguments: call.Arguments},
			}
			if call.ThoughtSignature != "" {
				convertedCall.ExtraContent = &chatToolCallExtraContent{
					Google: &chatToolCallGoogle{ThoughtSignature: call.ThoughtSignature},
				}
			}
			entry.ToolCalls = append(entry.ToolCalls, convertedCall)
		}
		converted = append(converted, entry)
	}
	return converted
}

func toChatTools(tools []llm.Tool) []chatTool {
	if len(tools) == 0 {
		return nil
	}
	converted := make([]chatTool, 0, len(tools))
	for _, tool := range tools {
		converted = append(converted, chatTool{
			Type: "function",
			Function: chatFunction{
				Name:        tool.Name,
				Description: tool.Description,
				Parameters:  tool.Parameters,
			},
		})
	}
	return converted
}

func fromChatToolCalls(calls []chatToolCall) []llm.ToolCall {
	if len(calls) == 0 {
		return nil
	}
	converted := make([]llm.ToolCall, 0, len(calls))
	for _, call := range calls {
		thoughtSignature := ""
		if call.ExtraContent != nil && call.ExtraContent.Google != nil {
			thoughtSignature = call.ExtraContent.Google.ThoughtSignature
		}
		converted = append(converted, llm.ToolCall{
			ID:               call.ID,
			Name:             call.Function.Name,
			Arguments:        call.Function.Arguments,
			ThoughtSignature: thoughtSignature,
		})
	}
	return converted
}
