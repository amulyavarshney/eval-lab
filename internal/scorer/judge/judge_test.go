package judge_test

import (
	"context"
	"testing"

	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/provider"
	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/scorer/judge"
	"github.com/amulyavarshney/LLM_Evaluation_Go/pkg/eval"
)

func TestJudgeScore(t *testing.T) {
	rubric := eval.DefaultRubric()
	p := provider.NewMock("mock", "mock-v1")
	j := judge.New(p, rubric, judge.NewCache())
	c := eval.Case{ID: "test", Mode: eval.ModeSingleTurn, Input: "weather"}
	traj := &eval.Trajectory{Turns: []eval.Turn{
		{Role: "user", Content: "weather"},
		{Role: "assistant", Content: "Sunny and 72F"},
	}}
	result, err := j.Score(context.Background(), c, traj, "Sunny and 72F")
	if err != nil {
		t.Fatal(err)
	}
	if !result.Passed {
		t.Fatalf("expected pass, got %+v", result)
	}
	if result.Overall <= 0 {
		t.Fatalf("expected positive overall, got %f", result.Overall)
	}
}

func TestJudgeCache(t *testing.T) {
	rubric := eval.DefaultRubric()
	p := provider.NewMock("mock", "mock-v1")
	cache := judge.NewCache()
	j := judge.New(p, rubric, cache)
	c := eval.Case{ID: "test", Mode: eval.ModeSingleTurn, Input: "hello"}
	traj := &eval.Trajectory{Turns: []eval.Turn{{Role: "assistant", Content: "hi"}}}
	r1, _ := j.Score(context.Background(), c, traj, "hi")
	r2, _ := j.Score(context.Background(), c, traj, "hi")
	if r1.Overall != r2.Overall {
		t.Fatal("cache should return same result")
	}
}
