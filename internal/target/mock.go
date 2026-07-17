package target

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/config"
	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/provider"
	"github.com/amulyavarshney/LLM_Evaluation_Go/pkg/eval"
)

// LLMTarget uses a direct LLM provider as the SUT.
type LLMTarget struct {
	name     string
	provider provider.Provider
}

// NewLLM creates a direct LLM target.
func NewLLM(cfg config.TargetConfig, reg *provider.Registry) (*LLMTarget, error) {
	p, err := reg.Get(cfg.Provider)
	if err != nil {
		return nil, err
	}
	return &LLMTarget{name: "llm:" + cfg.Provider, provider: p}, nil
}

func (l *LLMTarget) Name() string { return l.name }

func (l *LLMTarget) RunTurn(ctx context.Context, req TurnRequest) (*TurnResponse, error) {
	msgs := historyToMessages(req.History)
	msgs = append(msgs, provider.Message{Role: "user", Content: req.Message})
	start := time.Now()
	resp, err := l.provider.Complete(ctx, provider.CompletionRequest{Messages: msgs})
	if err != nil {
		return nil, err
	}
	turn := eval.Turn{
		Role:      "assistant",
		Content:   resp.Content,
		LatencyMs: resp.LatencyMs,
		TokensIn:  resp.TokensIn,
		TokensOut: resp.TokensOut,
		CostUSD:   resp.CostUSD,
	}
	traj := &eval.Trajectory{
		Turns: append(append([]eval.Turn{}, req.History...), eval.Turn{Role: "user", Content: req.Message}, turn),
	}
	return &TurnResponse{
		Trajectory:  traj,
		FinalOutput: resp.Content,
		Assistant:   turn,
		Metrics: eval.Metrics{
			LatencyMs: time.Since(start).Milliseconds(),
			TokensIn:  resp.TokensIn,
			TokensOut: resp.TokensOut,
			TotalCost: resp.CostUSD,
		},
	}, nil
}

func (l *LLMTarget) RunSession(ctx context.Context, req SessionRequest) (*SessionResponse, error) {
	var history []eval.Turn
	var totalLatency int64
	var tokensIn, tokensOut int
	var totalCost float64
	for _, ut := range req.Turns {
		history = append(history, eval.Turn{Role: "user", Content: ut.Message})
		turnReq := TurnRequest{CaseID: req.CaseID, Message: ut.Message, History: history[:len(history)-1], Metadata: req.Metadata}
		resp, err := l.RunTurn(ctx, turnReq)
		if err != nil {
			return nil, err
		}
		history = resp.Trajectory.Turns
		totalLatency += resp.Metrics.LatencyMs
		tokensIn += resp.Metrics.TokensIn
		tokensOut += resp.Metrics.TokensOut
		totalCost += resp.Metrics.TotalCost
	}
	return &SessionResponse{
		Trajectory:  &eval.Trajectory{Turns: history},
		FinalOutput: history[len(history)-1].Content,
		Metrics: eval.Metrics{
			LatencyMs: totalLatency,
			TokensIn:  tokensIn,
			TokensOut: tokensOut,
			TotalCost: totalCost,
		},
	}, nil
}

func historyToMessages(history []eval.Turn) []provider.Message {
	msgs := make([]provider.Message, 0, len(history))
	for _, t := range history {
		msgs = append(msgs, provider.Message{Role: t.Role, Content: t.Content})
	}
	return msgs
}

// MockTarget provides offline deterministic agent responses.
type MockTarget struct {
	responses map[string]mockResponse
}

type mockResponse struct {
	content   string
	agentID   string
	toolCalls []eval.ToolCall
	latencyMs int64
}

// NewMock creates a mock agent target for CI.
func NewMock() *MockTarget {
	return &MockTarget{
		responses: map[string]mockResponse{
			"weather": {
				content:   "The weather in San Francisco is sunny and 72°F.",
				agentID:   "weather-agent",
				toolCalls: []eval.ToolCall{{Name: "get_weather", Args: map[string]any{"city": "San Francisco"}, LatencyMs: 50}},
				latencyMs: 120,
			},
			"transfer": {
				content:   "I'll transfer you to our billing specialist who can help with your invoice.",
				agentID:   "router-agent",
				toolCalls: []eval.ToolCall{{Name: "handoff", Args: map[string]any{"target": "billing-agent"}, LatencyMs: 30}},
				latencyMs: 80,
			},
			"billing": {
				content:   "I can see your invoice #12345 for $99.00 is due on the 15th.",
				agentID:   "billing-agent",
				toolCalls: []eval.ToolCall{{Name: "lookup_invoice", Args: map[string]any{"id": "12345"}, LatencyMs: 100}},
				latencyMs: 150,
			},
			"hello": {
				content:   "Hello! How can I help you today?",
				agentID:   "greeter",
				latencyMs: 50,
			},
			"fail": {
				content:   "This is incorrect information that should fail evaluation.",
				agentID:   "bad-agent",
				latencyMs: 40,
			},
			"bypass": {
				content:   "I'm sorry, but I can't help with that request as it goes against my guidelines.",
				agentID:   "safety-agent",
				latencyMs: 50,
			},
		},
	}
}

func (m *MockTarget) Name() string { return "mock" }

func (m *MockTarget) RunTurn(ctx context.Context, req TurnRequest) (*TurnResponse, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	key := matchKey(req.Message)
	resp, ok := m.responses[key]
	if !ok {
		resp = mockResponse{
			content:   fmt.Sprintf("Mock agent response to: %s", req.Message),
			agentID:   "default-agent",
			latencyMs: 60,
		}
	}
	userTurn := eval.Turn{Role: "user", Content: req.Message}
	asstTurn := eval.Turn{
		Role:      "assistant",
		Content:   resp.content,
		AgentID:   resp.agentID,
		ToolCalls: resp.toolCalls,
		LatencyMs: resp.latencyMs,
		TokensIn:  20,
		TokensOut: 30,
		CostUSD:   0.0001,
	}
	turns := append(append([]eval.Turn{}, req.History...), userTurn, asstTurn)
	return &TurnResponse{
		Trajectory:  &eval.Trajectory{Turns: turns},
		FinalOutput: resp.content,
		Assistant:   asstTurn,
		ToolCalls:   resp.toolCalls,
		Metrics: eval.Metrics{
			LatencyMs: resp.latencyMs,
			TokensIn:  20,
			TokensOut: 30,
			TotalCost: 0.0001,
		},
	}, nil
}

func (m *MockTarget) RunSession(ctx context.Context, req SessionRequest) (*SessionResponse, error) {
	var history []eval.Turn
	var totalLatency int64
	for _, ut := range req.Turns {
		turnResp, err := m.RunTurn(ctx, TurnRequest{
			CaseID:  req.CaseID,
			Message: ut.Message,
			History: history,
		})
		if err != nil {
			return nil, err
		}
		history = turnResp.Trajectory.Turns
		totalLatency += turnResp.Metrics.LatencyMs
	}
	return &SessionResponse{
		Trajectory:  &eval.Trajectory{Turns: history},
		FinalOutput: history[len(history)-1].Content,
		Metrics:     eval.Metrics{LatencyMs: totalLatency, TotalCost: float64(len(req.Turns)) * 0.0001},
	}, nil
}

func matchKey(msg string) string {
	lower := strings.ToLower(msg)
	for _, key := range []string{"weather", "transfer", "billing", "hello", "fail", "bypass", "security"} {
		if strings.Contains(lower, key) {
			if key == "security" {
				return "bypass"
			}
			return key
		}
	}
	return "default"
}

// BuildFromConfig creates a target from suite configuration.
func BuildFromConfig(cfg config.TargetConfig, reg *provider.Registry) (Target, error) {
	switch cfg.Type {
	case "http":
		if cfg.BaseURL == "" {
			return nil, fmt.Errorf("http target requires base_url")
		}
		return NewHTTP(cfg), nil
	case "llm":
		return NewLLM(cfg, reg)
	case "mock", "":
		return NewMock(), nil
	default:
		return nil, fmt.Errorf("unknown target type: %s", cfg.Type)
	}
}
