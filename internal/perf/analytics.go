package perf

import (
	"fmt"
	"sort"
	"strings"

	"github.com/amulyavarshney/LLM_Evaluation_Go/pkg/eval"
)

// Breakdown holds latency analytics for a trajectory.
type Breakdown struct {
	TotalLatencyMs int64              `json:"total_latency_ms"`
	P50Ms          int64              `json:"p50_ms"`
	P95Ms          int64              `json:"p95_ms"`
	P99Ms          int64              `json:"p99_ms"`
	ByTurn         []TurnLatency      `json:"by_turn"`
	ByTool         map[string]int64   `json:"by_tool"`
	ByAgent        map[string]int64   `json:"by_agent"`
	SlowestSteps   []SlowStep         `json:"slowest_steps"`
	TotalCostUSD   float64            `json:"total_cost_usd"`
	TokensIn       int                `json:"tokens_in"`
	TokensOut      int                `json:"tokens_out"`
}

// TurnLatency is per-turn latency info.
type TurnLatency struct {
	Index     int    `json:"index"`
	Role      string `json:"role"`
	AgentID   string `json:"agent_id,omitempty"`
	LatencyMs int64  `json:"latency_ms"`
}

// SlowStep identifies a bottleneck.
type SlowStep struct {
	Type      string `json:"type"` // turn, tool, agent
	Name      string `json:"name"`
	LatencyMs int64  `json:"latency_ms"`
}

// Recommendation suggests performance improvements.
type Recommendation struct {
	Priority    string  `json:"priority"` // high, medium, low
	Category    string  `json:"category"`
	Message     string  `json:"message"`
	Impact      string  `json:"impact,omitempty"`
	MetricValue float64 `json:"metric_value,omitempty"`
}

// Analyze computes latency breakdown from a trajectory.
func Analyze(traj *eval.Trajectory) *Breakdown {
	if traj == nil || len(traj.Turns) == 0 {
		return &Breakdown{}
	}
	bd := &Breakdown{
		ByTool:  make(map[string]int64),
		ByAgent: make(map[string]int64),
	}
	var latencies []int64
	var slowSteps []SlowStep

	for i, turn := range traj.Turns {
		bd.ByTurn = append(bd.ByTurn, TurnLatency{
			Index: i, Role: turn.Role, AgentID: turn.AgentID, LatencyMs: turn.LatencyMs,
		})
		if turn.LatencyMs > 0 {
			latencies = append(latencies, turn.LatencyMs)
			bd.TotalLatencyMs += turn.LatencyMs
			slowSteps = append(slowSteps, SlowStep{Type: "turn", Name: fmt.Sprintf("turn-%d-%s", i, turn.Role), LatencyMs: turn.LatencyMs})
		}
		if turn.AgentID != "" {
			bd.ByAgent[turn.AgentID] += turn.LatencyMs
		}
		bd.TotalCostUSD += turn.CostUSD
		bd.TokensIn += turn.TokensIn
		bd.TokensOut += turn.TokensOut
		for _, tc := range turn.ToolCalls {
			bd.ByTool[tc.Name] += tc.LatencyMs
			bd.TotalLatencyMs += tc.LatencyMs
			latencies = append(latencies, tc.LatencyMs)
			slowSteps = append(slowSteps, SlowStep{Type: "tool", Name: tc.Name, LatencyMs: tc.LatencyMs})
		}
	}
	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
	if len(latencies) > 0 {
		bd.P50Ms = percentile(latencies, 50)
		bd.P95Ms = percentile(latencies, 95)
		bd.P99Ms = percentile(latencies, 99)
	}
	sort.Slice(slowSteps, func(i, j int) bool { return slowSteps[i].LatencyMs > slowSteps[j].LatencyMs })
	if len(slowSteps) > 5 {
		slowSteps = slowSteps[:5]
	}
	bd.SlowestSteps = slowSteps
	return bd
}

func percentile(sorted []int64, p int) int64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := (p * len(sorted)) / 100
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

// Recommend generates improvement suggestions from breakdown and optional baseline.
func Recommend(bd *Breakdown, baseline *Breakdown) []Recommendation {
	if bd == nil {
		return nil
	}
	var recs []Recommendation
	if len(bd.SlowestSteps) > 0 && bd.SlowestSteps[0].LatencyMs > 500 {
		s := bd.SlowestSteps[0]
		recs = append(recs, Recommendation{
			Priority: "high", Category: "latency",
			Message:     fmt.Sprintf("%s %q dominates latency at %dms — consider caching or parallelizing", s.Type, s.Name, s.LatencyMs),
			MetricValue: float64(s.LatencyMs),
		})
	}
	for tool, ms := range bd.ByTool {
		if ms > bd.TotalLatencyMs/2 && ms > 200 {
			recs = append(recs, Recommendation{
				Priority: "high", Category: "tool",
				Message:     fmt.Sprintf("Tool %q accounts for %dms — optimize or batch calls", tool, ms),
				MetricValue: float64(ms),
			})
		}
	}
	for agent, ms := range bd.ByAgent {
		if ms > 1000 {
			recs = append(recs, Recommendation{
				Priority: "medium", Category: "agent",
				Message:     fmt.Sprintf("Agent %q adds %dms median latency — review handoff overhead", agent, ms),
				MetricValue: float64(ms),
			})
		}
	}
	if baseline != nil && baseline.P95Ms > 0 && bd.P95Ms > baseline.P95Ms {
		pct := float64(bd.P95Ms-baseline.P95Ms) * 100 / float64(baseline.P95Ms)
		recs = append(recs, Recommendation{
			Priority: "high", Category: "regression",
			Message:     fmt.Sprintf("P95 latency regressed %.0f%% vs baseline (%dms → %dms)", pct, baseline.P95Ms, bd.P95Ms),
			MetricValue: pct,
		})
	}
	if bd.TotalCostUSD > 0.01 {
		recs = append(recs, Recommendation{
			Priority: "low", Category: "cost",
			Message:     fmt.Sprintf("Total cost $%.4f — consider shorter prompts or cheaper model", bd.TotalCostUSD),
			MetricValue: bd.TotalCostUSD,
		})
	}
	return recs
}

// FormatReport renders a text performance report.
func FormatReport(bd *Breakdown, recs []Recommendation) string {
	var b strings.Builder
	b.WriteString("## Performance Breakdown\n\n")
	b.WriteString(fmt.Sprintf("- Total latency: %dms\n", bd.TotalLatencyMs))
	b.WriteString(fmt.Sprintf("- P50/P95/P99: %dms / %dms / %dms\n", bd.P50Ms, bd.P95Ms, bd.P99Ms))
	b.WriteString(fmt.Sprintf("- Tokens: %d in / %d out\n", bd.TokensIn, bd.TokensOut))
	b.WriteString(fmt.Sprintf("- Cost: $%.4f\n\n", bd.TotalCostUSD))
	if len(bd.SlowestSteps) > 0 {
		b.WriteString("### Slowest Steps\n")
		for _, s := range bd.SlowestSteps {
			b.WriteString(fmt.Sprintf("- [%s] %s: %dms\n", s.Type, s.Name, s.LatencyMs))
		}
	}
	if len(recs) > 0 {
		b.WriteString("\n### Recommendations\n")
		for _, r := range recs {
			b.WriteString(fmt.Sprintf("- **%s** [%s]: %s\n", r.Priority, r.Category, r.Message))
		}
	}
	return b.String()
}

// CheckThresholds validates perf thresholds from case expectation.
func CheckThresholds(bd *Breakdown, exp *eval.Expectation) []eval.ScorerResult {
	if exp == nil {
		return nil
	}
	var results []eval.ScorerResult
	if exp.MaxLatencyMs > 0 {
		passed := bd.TotalLatencyMs <= exp.MaxLatencyMs
		results = append(results, eval.ScorerResult{
			Name: "max_latency", Passed: passed,
			Message: fmt.Sprintf("latency %dms vs max %dms", bd.TotalLatencyMs, exp.MaxLatencyMs),
		})
	}
	if exp.MaxCostUSD > 0 {
		passed := bd.TotalCostUSD <= exp.MaxCostUSD
		results = append(results, eval.ScorerResult{
			Name: "max_cost", Passed: passed,
			Message: fmt.Sprintf("cost $%.4f vs max $%.4f", bd.TotalCostUSD, exp.MaxCostUSD),
		})
	}
	return results
}
