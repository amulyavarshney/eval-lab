package provider

import (
	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/config"
)

// CompatibleProvider wraps OpenAI-compatible endpoints (Azure, Ollama, Groq, vLLM, etc.).
type CompatibleProvider struct {
	*OpenAIProvider
}

// NewCompatible creates an OpenAI-compatible provider.
func NewCompatible(pc config.ProviderConfig) (*CompatibleProvider, error) {
	if pc.BaseURL == "" {
		pc.BaseURL = "http://localhost:11434/v1"
	}
	o, err := NewOpenAI(pc)
	if err != nil {
		return nil, err
	}
	return &CompatibleProvider{OpenAIProvider: o}, nil
}

func (c *CompatibleProvider) Name() string { return c.OpenAIProvider.name }
