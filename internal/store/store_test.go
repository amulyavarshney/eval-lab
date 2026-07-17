package store_test

import (
	"testing"
	"time"

	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/config"
	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/store"
	"github.com/amulyavarshney/LLM_Evaluation_Go/pkg/eval"
)

func TestSaveLoadCompare(t *testing.T) {
	dir := t.TempDir()
	st := store.New(dir)
	now := time.Now()
	baseline := &eval.RunResult{
		ID: "run-base", SuiteName: "test", Passed: true,
		TotalCases: 2, PassedCases: 2,
		Cases: []eval.CaseResult{
			{CaseID: "a", Passed: true, Metrics: eval.Metrics{LatencyMs: 100}, Judge: &eval.JudgeResult{Overall: 4.0}},
			{CaseID: "b", Passed: true, Metrics: eval.Metrics{LatencyMs: 200}, Judge: &eval.JudgeResult{Overall: 4.5}},
		},
		StartedAt: now, CompletedAt: now,
	}
	candidate := &eval.RunResult{
		ID: "run-cand", SuiteName: "test", Passed: true,
		TotalCases: 2, PassedCases: 2,
		Cases: []eval.CaseResult{
			{CaseID: "a", Passed: true, Metrics: eval.Metrics{LatencyMs: 80}, Judge: &eval.JudgeResult{Overall: 4.2}},
			{CaseID: "b", Passed: true, Metrics: eval.Metrics{LatencyMs: 150}, Judge: &eval.JudgeResult{Overall: 4.6}},
		},
		StartedAt: now, CompletedAt: now,
	}
	if _, err := st.Save(baseline); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Save(candidate); err != nil {
		t.Fatal(err)
	}
	loaded, err := st.Load("run-base")
	if err != nil {
		t.Fatal(err)
	}
	if loaded.ID != "run-base" {
		t.Fatalf("got %s", loaded.ID)
	}
	cmp := store.Compare(loaded, candidate)
	if cmp.ScoreDelta <= 0 {
		t.Fatalf("expected positive score delta, got %f", cmp.ScoreDelta)
	}
}

func TestCheckThresholds(t *testing.T) {
	result := &eval.RunResult{TotalCases: 10, PassedCases: 9}
	ok, _ := store.CheckThresholds(result, config.Thresholds{MinPassRate: 0.9})
	if !ok {
		t.Fatal("expected pass")
	}
	ok, failures := store.CheckThresholds(&eval.RunResult{TotalCases: 10, PassedCases: 8}, config.Thresholds{MinPassRate: 1.0})
	if ok {
		t.Fatal("expected threshold failure")
	}
	if len(failures) == 0 {
		t.Fatal("expected failure messages")
	}
}
