package perf_test

import (
	"testing"

	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/perf"
	"github.com/amulyavarshney/LLM_Evaluation_Go/pkg/eval"
)

func TestAnalyze(t *testing.T) {
	traj := &eval.Trajectory{Turns: []eval.Turn{
		{Role: "assistant", AgentID: "a", LatencyMs: 100, ToolCalls: []eval.ToolCall{{Name: "search", LatencyMs: 500}}},
		{Role: "assistant", AgentID: "b", LatencyMs: 200},
	}}
	bd := perf.Analyze(traj)
	if bd.TotalLatencyMs != 800 {
		t.Fatalf("expected 800ms, got %d", bd.TotalLatencyMs)
	}
	if bd.ByTool["search"] != 500 {
		t.Fatalf("tool latency: %d", bd.ByTool["search"])
	}
}

func TestRecommend(t *testing.T) {
	bd := &perf.Breakdown{
		TotalLatencyMs: 2000,
		SlowestSteps:   []perf.SlowStep{{Type: "tool", Name: "search", LatencyMs: 1500}},
		ByTool:         map[string]int64{"search": 1500},
	}
	recs := perf.Recommend(bd, nil)
	if len(recs) == 0 {
		t.Fatal("expected recommendations")
	}
}

func TestCheckThresholds(t *testing.T) {
	bd := &perf.Breakdown{TotalLatencyMs: 100, TotalCostUSD: 0.001}
	results := perf.CheckThresholds(bd, &eval.Expectation{MaxLatencyMs: 200, MaxCostUSD: 0.01})
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	for _, r := range results {
		if !r.Passed {
			t.Fatalf("expected pass: %s", r.Message)
		}
	}
}
