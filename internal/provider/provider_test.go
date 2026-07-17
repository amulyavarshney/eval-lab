package provider_test

import (
	"context"
	"testing"

	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/provider"
)

func TestMockProvider(t *testing.T) {
	p := provider.NewMock("mock", "mock-v1")
	resp, err := p.Complete(context.Background(), provider.CompletionRequest{
		Messages: []provider.Message{{Role: "user", Content: "What's the weather?"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Content == "" {
		t.Fatal("expected content")
	}
}

func TestMockJudgeJSON(t *testing.T) {
	p := provider.NewMock("mock", "mock-v1")
	resp, err := p.Complete(context.Background(), provider.CompletionRequest{
		Messages: []provider.Message{{Role: "user", Content: "Evaluate this response as judge"}},
		JSONMode: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Content == "" || resp.Content[0] != '{' {
		t.Fatalf("expected JSON judge output, got %q", resp.Content)
	}
}

func TestRegistry(t *testing.T) {
	reg := provider.NewRegistry()
	reg.Register(provider.NewMock("mock", "mock-v1"))
	names := reg.List()
	if len(names) != 1 {
		t.Fatalf("expected 1 provider, got %d", len(names))
	}
}
