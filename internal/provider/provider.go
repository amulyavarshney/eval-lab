package provider

import (
	"context"
	"fmt"

	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/config"
)

// Message represents a chat message.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// CompletionRequest is a provider-agnostic completion request.
type CompletionRequest struct {
	Model       string
	Messages    []Message
	Temperature float64
	MaxTokens   int
	JSONMode    bool
}

// CompletionResponse is a provider-agnostic completion response.
type CompletionResponse struct {
	Content    string
	TokensIn   int
	TokensOut  int
	CostUSD    float64
	LatencyMs  int64
	Model      string
	Raw        any
}

// Provider is the interface for LLM providers.
type Provider interface {
	Name() string
	Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error)
}

// Registry holds named providers.
type Registry struct {
	providers map[string]Provider
}

// NewRegistry creates an empty provider registry.
func NewRegistry() *Registry {
	return &Registry{providers: make(map[string]Provider)}
}

// Register adds a provider.
func (r *Registry) Register(p Provider) {
	r.providers[p.Name()] = p
}

// Get returns a provider by name.
func (r *Registry) Get(name string) (Provider, error) {
	p, ok := r.providers[name]
	if !ok {
		return nil, fmt.Errorf("provider not found: %s", name)
	}
	return p, nil
}

// List returns all provider names.
func (r *Registry) List() []string {
	names := make([]string, 0, len(r.providers))
	for n := range r.providers {
		names = append(names, n)
	}
	return names
}

// BuildFromConfig creates providers from configuration.
func BuildFromConfig(cfg *config.Config) (*Registry, error) {
	reg := NewRegistry()
	reg.Register(NewMock("mock", "mock-v1"))
	for name, pc := range cfg.Providers {
		pc.Name = name
		var p Provider
		var err error
		switch pc.Type {
		case "mock", "":
			p = NewMock(name, pc.Model)
		case "openai":
			p, err = NewOpenAI(pc)
		case "anthropic":
			p, err = NewAnthropic(pc)
		case "gemini":
			p, err = NewGemini(pc)
		case "compatible":
			p, err = NewCompatible(pc)
		default:
			return nil, fmt.Errorf("unknown provider type: %s", pc.Type)
		}
		if err != nil {
			return nil, err
		}
		reg.Register(p)
	}
	return reg, nil
}
