package openaicompat

import (
	"net/http"
	"strings"
	"time"

	"github.com/it-play/sandrone-code-review-bot/internal/adapter/outbound/llm/provider"
	"github.com/it-play/sandrone-code-review-bot/internal/adapter/outbound/llm/providerhttp"
)

func NewClient(descriptor provider.Descriptor, profile provider.RequestProfile, baseURL, apiKey string, timeout time.Duration) *providerhttp.Client {
	headers := http.Header{}
	headers.Set("Authorization", "Bearer "+apiKey)
	for key, value := range descriptor.Headers {
		headers.Set(key, value)
	}
	protocol := chatProtocol{model: descriptor.Model, capability: descriptor.Capability, requestProfile: profile}
	return providerhttp.NewClient(descriptor, profile, strings.TrimRight(baseURL, "/")+"/chat/completions", headers, protocol, &http.Client{Timeout: timeout})
}
