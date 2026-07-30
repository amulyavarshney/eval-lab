package runner_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/amulyavarshney/eval-lab/internal/config"
	"github.com/amulyavarshney/eval-lab/internal/provider"
	"github.com/amulyavarshney/eval-lab/internal/runner"
	"github.com/amulyavarshney/eval-lab/internal/target"
)

func TestRunSingleTurnSuite(t *testing.T) {
	suitePath := filepath.Join("..", "..", "testdata", "suites", "single_turn.yaml")
	suite, err := config.LoadSuite(suitePath)
	if err != nil {
		t.Fatalf("load suite: %v", err)
	}
	reg := provider.NewRegistry()
	reg.Register(provider.NewMock("mock", "mock-v1"))
	tgt := target.NewMock()
	r, err := runner.New(suite, tgt, reg, runner.Options{Concurrency: 2})
	if err != nil {
		t.Fatalf("new runner: %v", err)
	}
	go drainProgress(r)
	result, err := r.Run(context.Background())
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !result.Passed {
		t.Fatalf("suite failed: %d/%d", result.PassedCases, result.TotalCases)
	}
}

func TestRunMultiTurnSuite(t *testing.T) {
	suitePath := filepath.Join("..", "..", "testdata", "suites", "multi_turn.yaml")
	suite, err := config.LoadSuite(suitePath)
	if err != nil {
		t.Fatalf("load suite: %v", err)
	}
	reg := provider.NewRegistry()
	reg.Register(provider.NewMock("mock", "mock-v1"))
	tgt := target.NewMock()
	r, err := runner.New(suite, tgt, reg, runner.Options{})
	if err != nil {
		t.Fatalf("new runner: %v", err)
	}
	go drainProgress(r)
	result, err := r.Run(context.Background())
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !result.Passed {
		for _, c := range result.Cases {
			if !c.Passed {
				t.Logf("failed case %s: %+v", c.CaseID, c.Scorers)
			}
		}
		t.Fatalf("suite failed: %d/%d", result.PassedCases, result.TotalCases)
	}
}

func drainProgress(r *runner.Runner) {
	for range r.Progress() {
	}
}
