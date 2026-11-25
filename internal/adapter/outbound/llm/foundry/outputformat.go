package foundry

type outputFormat struct {
	Type   string         `json:"type"`
	Schema map[string]any `json:"schema"`
}
