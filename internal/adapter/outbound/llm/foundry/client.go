package foundry

import (
	"net/http"
	"strings"
	"time"

	"github.com/it-play/sandrone-code-review-bot/internal/adapter/outbound/llm/provider"
	"github.com/it-play/sandrone-code-review-bot/internal/adapter/outbound/llm/providerhttp"
)

func NewClient(descriptor provider.Descriptor, profile provider.RequestProfile, baseURL, apiKey string, timeout time.Duration) *providerhttp.Client {
	headers := http.Header{}
	headers.Set("x-api-key", apiKey)
	headers.Set("anthropic-version", "2023-06-01")
	client := &http.Client{Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	protocol := messagesProtocol{model: descriptor.Model, profile: profile}
	return providerhttp.NewClient(descriptor, profile, strings.TrimRight(baseURL, "/")+"/v1/messages", headers, protocol, client)
}
