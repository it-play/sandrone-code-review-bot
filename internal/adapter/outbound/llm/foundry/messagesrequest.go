package foundry

type messagesRequest struct {
	Model        string           `json:"model"`
	MaxTokens    int              `json:"max_tokens"`
	System       string           `json:"system,omitempty"`
	Messages     []messageParam   `json:"messages"`
	Tools        []toolDefinition `json:"tools,omitempty"`
	OutputConfig outputConfig     `json:"output_config"`
}
