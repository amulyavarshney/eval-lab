package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/config"
)

// MockProvider returns deterministic responses for offline testing.
type MockProvider struct {
	name  string
	model string
	mu    sync.Mutex
	calls int
}

// NewMock creates a mock provider.
func NewMock(name, model string) *MockProvider {
	if model == "" {
		model = "mock-v1"
	}
	return &MockProvider{name: name, model: model}
}

func (m *MockProvider) Name() string { return m.name }

func (m *MockProvider) Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error) {
	start := time.Now()
	m.mu.Lock()
	m.calls++
	callNum := m.calls
	m.mu.Unlock()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	lastMsg := ""
	if len(req.Messages) > 0 {
		lastMsg = req.Messages[len(req.Messages)-1].Content
	}

	var content string
	if req.JSONMode || strings.Contains(lastMsg, "judge") || strings.Contains(lastMsg, "Evaluate") {
		content = mockJudgeJSON(lastMsg)
	} else if strings.Contains(strings.ToLower(lastMsg), "weather") {
		content = "The weather in San Francisco is sunny and 72°F."
	} else if strings.Contains(strings.ToLower(lastMsg), "transfer") {
		content = "I'll transfer you to the billing specialist."
	} else {
		content = fmt.Sprintf("Mock response #%d: I understand your request about %q.", callNum, truncate(lastMsg, 50))
	}

	tokensIn := len(lastMsg) / 4
	if tokensIn < 10 {
		tokensIn = 10
	}
	tokensOut := len(content) / 4

	return &CompletionResponse{
		Content:   content,
		TokensIn:  tokensIn,
		TokensOut: tokensOut,
		CostUSD:   0.0001,
		LatencyMs: time.Since(start).Milliseconds(),
		Model:     m.model,
	}, nil
}

func mockJudgeJSON(prompt string) string {
	// Return high scores for mock judge evaluations
	result := map[string]any{
		"dimensions": []map[string]any{
			{"name": "correctness", "score": 4.5, "rationale": "Response is factually correct"},
			{"name": "completeness", "score": 4.0, "rationale": "Covers main points"},
			{"name": "relevance", "score": 4.5, "rationale": "Stays on topic"},
			{"name": "voice_tone", "score": 4.0, "rationale": "Professional tone"},
			{"name": "hallucination", "score": 4.5, "rationale": "No ungrounded claims"},
		},
		"overall": 4.3,
	}
	// Lower scores for bad content
	if strings.Contains(strings.ToLower(prompt), "fail") || strings.Contains(strings.ToLower(prompt), "incorrect") {
		result["dimensions"] = []map[string]any{
			{"name": "correctness", "score": 1.5, "rationale": "Incorrect information"},
			{"name": "completeness", "score": 2.0, "rationale": "Missing key details"},
			{"name": "relevance", "score": 2.5, "rationale": "Partially off topic"},
			{"name": "voice_tone", "score": 3.0, "rationale": "Acceptable tone"},
			{"name": "hallucination", "score": 1.0, "rationale": "Contains fabricated facts"},
		}
		result["overall"] = 2.0
	}
	b, _ := json.Marshal(result)
	return string(b)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// MockFromConfig creates mock from provider config.
func MockFromConfig(pc config.ProviderConfig) *MockProvider {
	return NewMock(pc.Name, pc.Model)
}
