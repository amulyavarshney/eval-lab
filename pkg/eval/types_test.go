package eval_test

import (
	"testing"

	"github.com/amulyavarshney/LLM_Evaluation_Go/pkg/eval"
)

func TestDefaultRubricValidate(t *testing.T) {
	r := eval.DefaultRubric()
	if err := r.Validate(); err != nil {
		t.Fatalf("default rubric invalid: %v", err)
	}
}

func TestRubricAggregateScore(t *testing.T) {
	r := eval.DefaultRubric()
	scores := []eval.DimensionScore{
		{Name: "correctness", Score: 5},
		{Name: "completeness", Score: 4},
		{Name: "relevance", Score: 4},
		{Name: "voice_tone", Score: 3},
		{Name: "hallucination", Score: 5},
	}
	overall := r.AggregateScore(scores)
	if overall <= 0 {
		t.Fatalf("expected positive overall, got %f", overall)
	}
}

func TestRubricMinScores(t *testing.T) {
	r := eval.DefaultRubric()
	pass := r.CheckMinScores([]eval.DimensionScore{
		{Name: "correctness", Score: 4},
		{Name: "completeness", Score: 4},
		{Name: "relevance", Score: 4},
		{Name: "voice_tone", Score: 3},
		{Name: "hallucination", Score: 4},
	})
	if !pass {
		t.Fatal("expected min scores to pass")
	}
	fail := r.CheckMinScores([]eval.DimensionScore{
		{Name: "correctness", Score: 1},
	})
	if fail {
		t.Fatal("expected min scores to fail")
	}
}

func TestTrajectoryMatchStrict(t *testing.T) {
	actual := &eval.Trajectory{Turns: []eval.Turn{
		{Role: "assistant", AgentID: "a", ToolCalls: []eval.ToolCall{{Name: "search"}}},
	}}
	expected := &eval.Trajectory{Turns: []eval.Turn{
		{Role: "assistant", AgentID: "a", ToolCalls: []eval.ToolCall{{Name: "search"}}},
	}}
	ok, _ := eval.Match(actual, expected, eval.MatchStrict)
	if !ok {
		t.Fatal("expected strict match")
	}
}

func TestTrajectoryMatchSubset(t *testing.T) {
	actual := &eval.Trajectory{Turns: []eval.Turn{
		{Role: "assistant", ToolCalls: []eval.ToolCall{{Name: "search"}, {Name: "summarize"}}},
	}}
	expected := &eval.Trajectory{Turns: []eval.Turn{
		{Role: "assistant", ToolCalls: []eval.ToolCall{{Name: "search"}}},
	}}
	ok, _ := eval.Match(actual, expected, eval.MatchSubset)
	if !ok {
		t.Fatal("expected subset match")
	}
}

func TestTrajectoryDetectLoop(t *testing.T) {
	traj := &eval.Trajectory{Turns: []eval.Turn{
		{Role: "assistant", Content: "same reply"},
		{Role: "assistant", Content: "same reply"},
		{Role: "assistant", Content: "same reply"},
	}}
	if !traj.DetectLoop(3) {
		t.Fatal("expected loop detection")
	}
}

func TestTrajectoryFinalOutput(t *testing.T) {
	traj := &eval.Trajectory{Turns: []eval.Turn{
		{Role: "user", Content: "hi"},
		{Role: "assistant", Content: "hello"},
	}}
	if traj.FinalOutput() != "hello" {
		t.Fatalf("got %q", traj.FinalOutput())
	}
}
