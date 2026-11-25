package bootstrap

import (
	"github.com/it-play/sandrone-code-review-bot/internal/adapter/outbound/llm/foundry"
	"github.com/it-play/sandrone-code-review-bot/internal/adapter/outbound/llm/openaicompat"
	"github.com/it-play/sandrone-code-review-bot/internal/adapter/outbound/llm/provider"
	"github.com/it-play/sandrone-code-review-bot/internal/core/port/outbound"
)

func buildProviders(config Config) []outbound.Provider {
	catalog := provider.NewCatalog()
	providers := make([]outbound.Provider, 0, len(config.ProviderOrder))
	for _, name := range config.ProviderOrder {
		entry, configured := config.Providers[name]
		if !configured {
			continue
		}
		descriptor, known := catalog.Descriptor(name)
		if !known {
			continue
		}
		requestProfile := provider.RequestProfileFor(descriptor.Name, entry.Model)
		descriptor.Model = entry.Model
		descriptor.Profile.PrivateCodeAllowed = entry.PrivateCodeAllowed
		if override := requestProfile.Capability; override != nil {
			descriptor.Capability = *override
		}
		newClient := openaicompat.NewClient
		if name == "foundry" {
			newClient = foundry.NewClient
		}
		providers = append(providers, newClient(descriptor, requestProfile, entry.BaseURL, entry.APIKey, config.RequestTimeout))
	}
	return providers
}
