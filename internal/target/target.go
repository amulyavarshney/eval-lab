package target

import (
	"context"

	"github.com/amulyavarshney/LLM_Evaluation_Go/pkg/eval"
)

// TurnRequest is sent to the agent target for one turn.
type TurnRequest struct {
	CaseID     string         `json:"case_id"`
	SessionID  string         `json:"session_id,omitempty"`
	Message    string         `json:"message"`
	History    []eval.Turn    `json:"history,omitempty"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}

// TurnResponse is returned from the agent target.
type TurnResponse struct {
	Trajectory  *eval.Trajectory `json:"trajectory,omitempty"`
	FinalOutput any              `json:"final_output,omitempty"`
	Metrics     eval.Metrics     `json:"metrics"`
	Assistant   eval.Turn        `json:"assistant,omitempty"`
	ToolCalls   []eval.ToolCall  `json:"tool_calls,omitempty"`
}

// SessionRequest runs a full multi-turn script server-side.
type SessionRequest struct {
	CaseID   string           `json:"case_id"`
	Turns    []eval.UserTurn  `json:"turns"`
	Metadata map[string]any   `json:"metadata,omitempty"`
}

// SessionResponse returns a full trajectory from session endpoint.
type SessionResponse struct {
	Trajectory  *eval.Trajectory `json:"trajectory"`
	FinalOutput any              `json:"final_output,omitempty"`
	Metrics     eval.Metrics     `json:"metrics"`
}

// Target evaluates the system under test.
type Target interface {
	Name() string
	RunTurn(ctx context.Context, req TurnRequest) (*TurnResponse, error)
	RunSession(ctx context.Context, req SessionRequest) (*SessionResponse, error)
}
