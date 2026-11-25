package providerhttp

import "github.com/it-play/sandrone-code-review-bot/internal/core/llm"

type Protocol interface {
	Encode(llm.Request) (any, error)
	Decode([]byte) (llm.Response, error)
}
