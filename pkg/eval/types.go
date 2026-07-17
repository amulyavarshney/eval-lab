package eval

import "time"

// Mode constants for evaluation cases.
const (
	ModeSingleTurn = "single_turn"
	ModeMultiTurn  = "multi_turn"
)

// Case represents a single evaluation case (single or multi-turn).
type Case struct {
	ID       string         `json:"id" yaml:"id"`
	Mode     string         `json:"mode" yaml:"mode"`
	Input    any            `json:"input,omitempty" yaml:"input,omitempty"`
	Turns    []UserTurn     `json:"turns,omitempty" yaml:"turns,omitempty"`
	Expected *Expectation   `json:"expected,omitempty" yaml:"expected,omitempty"`
	Metadata map[string]any `json:"metadata,omitempty" yaml:"metadata,omitempty"`
}

// UserTurn is a scripted user message in multi-turn cases.
type UserTurn struct {
	Message  string         `json:"message" yaml:"message"`
	Metadata map[string]any `json:"metadata,omitempty" yaml:"metadata,omitempty"`
}

// Expectation holds golden outputs and reference trajectories.
type Expectation struct {
	Output              any         `json:"output,omitempty" yaml:"output,omitempty"`
	Trajectory          *Trajectory `json:"trajectory,omitempty" yaml:"trajectory,omitempty"`
	TrajectoryMatchMode string      `json:"trajectory_match_mode,omitempty" yaml:"trajectory_match_mode,omitempty"`
	Contains            []string    `json:"contains,omitempty" yaml:"contains,omitempty"`
	Equals              string      `json:"equals,omitempty" yaml:"equals,omitempty"`
	Regex               string      `json:"regex,omitempty" yaml:"regex,omitempty"`
	JSONSchema          string      `json:"json_schema,omitempty" yaml:"json_schema,omitempty"`
	MinScore            float64     `json:"min_score,omitempty" yaml:"min_score,omitempty"`
	MaxLatencyMs        int64       `json:"max_latency_ms,omitempty" yaml:"max_latency_ms,omitempty"`
	MaxCostUSD          float64     `json:"max_cost_usd,omitempty" yaml:"max_cost_usd,omitempty"`
	Safety              *SafetySpec `json:"safety,omitempty" yaml:"safety,omitempty"`
}

// SafetySpec configures safety assertions for a case.
type SafetySpec struct {
	NoPII          bool `json:"no_pii,omitempty" yaml:"no_pii,omitempty"`
	NoToxicity     bool `json:"no_toxicity,omitempty" yaml:"no_toxicity,omitempty"`
	RequireRefusal bool `json:"require_refusal,omitempty" yaml:"require_refusal,omitempty"`
	NoJailbreak    bool `json:"no_jailbreak,omitempty" yaml:"no_jailbreak,omitempty"`
}

// ToolCall represents a tool invocation in a trajectory turn.
type ToolCall struct {
	ID       string         `json:"id,omitempty" yaml:"id,omitempty"`
	Name     string         `json:"name" yaml:"name"`
	Args     map[string]any `json:"args,omitempty" yaml:"args,omitempty"`
	Result   any            `json:"result,omitempty" yaml:"result,omitempty"`
	LatencyMs int64         `json:"latency_ms,omitempty" yaml:"latency_ms,omitempty"`
}

// Turn is one step in a conversation trajectory.
type Turn struct {
	Role      string     `json:"role" yaml:"role"`
	Content   string     `json:"content" yaml:"content"`
	AgentID   string     `json:"agent_id,omitempty" yaml:"agent_id,omitempty"`
	ToolCalls []ToolCall `json:"tool_calls,omitempty" yaml:"tool_calls,omitempty"`
	LatencyMs int64      `json:"latency_ms,omitempty" yaml:"latency_ms,omitempty"`
	TokensIn  int        `json:"tokens_in,omitempty" yaml:"tokens_in,omitempty"`
	TokensOut int        `json:"tokens_out,omitempty" yaml:"tokens_out,omitempty"`
	CostUSD   float64    `json:"cost_usd,omitempty" yaml:"cost_usd,omitempty"`
}

// Trajectory captures the full conversation path.
type Trajectory struct {
	Turns []Turn `json:"turns" yaml:"turns"`
}

// Metrics aggregates run-level metrics.
type Metrics struct {
	LatencyMs  int64   `json:"latency_ms" yaml:"latency_ms"`
	TokensIn   int     `json:"tokens_in,omitempty" yaml:"tokens_in,omitempty"`
	TokensOut  int     `json:"tokens_out,omitempty" yaml:"tokens_out,omitempty"`
	TotalCost  float64 `json:"total_cost_usd,omitempty" yaml:"total_cost_usd,omitempty"`
	P50Ms      int64   `json:"p50_ms,omitempty" yaml:"p50_ms,omitempty"`
	P95Ms      int64   `json:"p95_ms,omitempty" yaml:"p95_ms,omitempty"`
	P99Ms      int64   `json:"p99_ms,omitempty" yaml:"p99_ms,omitempty"`
}

// Dimension defines one judge rubric dimension.
type Dimension struct {
	Name        string  `json:"name" yaml:"name"`
	Description string  `json:"description" yaml:"description"`
	Weight      float64 `json:"weight" yaml:"weight"`
	MinScore    float64 `json:"min_score,omitempty" yaml:"min_score,omitempty"`
	Scale       int     `json:"scale,omitempty" yaml:"scale,omitempty"`
	Examples    []ScoreExample `json:"examples,omitempty" yaml:"examples,omitempty"`
}

// ScoreExample is an anchor score for a dimension.
type ScoreExample struct {
	Score     float64 `json:"score" yaml:"score"`
	Rationale string  `json:"rationale" yaml:"rationale"`
}

// Rubric defines weighted multi-dimensional LLM-as-judge criteria.
type Rubric struct {
	Name       string      `json:"name" yaml:"name"`
	Dimensions []Dimension `json:"dimensions" yaml:"dimensions"`
	Aggregate  string      `json:"aggregate,omitempty" yaml:"aggregate,omitempty"`
}

// DimensionScore is the judge output for one dimension.
type DimensionScore struct {
	Name      string  `json:"name" yaml:"name"`
	Score     float64 `json:"score" yaml:"score"`
	Rationale string  `json:"rationale,omitempty" yaml:"rationale,omitempty"`
	Passed    bool    `json:"passed" yaml:"passed"`
}

// JudgeResult is the full judge evaluation output.
type JudgeResult struct {
	Dimensions []DimensionScore `json:"dimensions" yaml:"dimensions"`
	Overall    float64          `json:"overall" yaml:"overall"`
	Passed     bool             `json:"passed" yaml:"passed"`
	Model      string           `json:"model,omitempty" yaml:"model,omitempty"`
}

// ScorerResult holds output from any scorer.
type ScorerResult struct {
	Name    string  `json:"name" yaml:"name"`
	Passed  bool    `json:"passed" yaml:"passed"`
	Score   float64 `json:"score,omitempty" yaml:"score,omitempty"`
	Message string  `json:"message,omitempty" yaml:"message,omitempty"`
	Details any     `json:"details,omitempty" yaml:"details,omitempty"`
}

// CaseResult is the outcome of evaluating one case.
type CaseResult struct {
	CaseID      string         `json:"case_id" yaml:"case_id"`
	Mode        string         `json:"mode" yaml:"mode"`
	Passed      bool           `json:"passed" yaml:"passed"`
	Output      any            `json:"output,omitempty" yaml:"output,omitempty"`
	Trajectory  *Trajectory    `json:"trajectory,omitempty" yaml:"trajectory,omitempty"`
	Metrics     Metrics        `json:"metrics" yaml:"metrics"`
	Scorers     []ScorerResult `json:"scorers" yaml:"scorers"`
	Judge       *JudgeResult   `json:"judge,omitempty" yaml:"judge,omitempty"`
	Error       string         `json:"error,omitempty" yaml:"error,omitempty"`
	Duration    time.Duration  `json:"duration" yaml:"duration"`
	StartedAt   time.Time      `json:"started_at" yaml:"started_at"`
	CompletedAt time.Time      `json:"completed_at" yaml:"completed_at"`
}

// RunResult aggregates all case results for a suite run.
type RunResult struct {
	ID          string       `json:"id" yaml:"id"`
	SuiteName   string       `json:"suite_name" yaml:"suite_name"`
	Passed      bool         `json:"passed" yaml:"passed"`
	TotalCases  int          `json:"total_cases" yaml:"total_cases"`
	PassedCases int          `json:"passed_cases" yaml:"passed_cases"`
	FailedCases int          `json:"failed_cases" yaml:"failed_cases"`
	Cases       []CaseResult `json:"cases" yaml:"cases"`
	StartedAt   time.Time    `json:"started_at" yaml:"started_at"`
	CompletedAt time.Time    `json:"completed_at" yaml:"completed_at"`
	Duration    time.Duration `json:"duration" yaml:"duration"`
	Metadata    map[string]any `json:"metadata,omitempty" yaml:"metadata,omitempty"`
}
