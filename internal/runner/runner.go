package runner

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/config"
	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/perf"
	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/provider"
	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/safety"
	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/scorer/deterministic"
	trajscorer "github.com/amulyavarshney/LLM_Evaluation_Go/internal/scorer/trajectory"
	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/scorer/judge"
	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/target"
	"github.com/amulyavarshney/LLM_Evaluation_Go/pkg/eval"
)

// ProgressEvent is emitted during evaluation.
type ProgressEvent struct {
	Type    string         `json:"type"` // start, case_start, case_done, done, error
	CaseID  string         `json:"case_id,omitempty"`
	Index   int            `json:"index,omitempty"`
	Total   int            `json:"total,omitempty"`
	Result  *eval.CaseResult `json:"result,omitempty"`
	RunID   string         `json:"run_id,omitempty"`
	Message string         `json:"message,omitempty"`
}

// Options configures the runner.
type Options struct {
	Concurrency int
	Retries     int
	FailFast    bool
	JudgeEnabled bool
}

// Runner executes evaluation suites.
type Runner struct {
	suite    *config.Suite
	target   target.Target
	judge    *judge.Judge
	opts     Options
	progress chan ProgressEvent
}

// New creates a runner for a suite.
func New(suite *config.Suite, tgt target.Target, reg *provider.Registry, opts Options) (*Runner, error) {
	if opts.Concurrency <= 0 {
		opts.Concurrency = suite.Concurrency
	}
	if opts.Retries <= 0 {
		opts.Retries = suite.Retries
	}
	if suite.FailFast {
		opts.FailFast = true
	}
	r := &Runner{
		suite:    suite,
		target:   tgt,
		opts:     opts,
		progress: make(chan ProgressEvent, 100),
	}
	if suite.Judge != nil && suite.Judge.Enabled && suite.Rubric != nil {
		providerName := suite.Judge.Provider
		if providerName == "" {
			providerName = "mock"
		}
		p, err := reg.Get(providerName)
		if err != nil {
			return nil, err
		}
		r.judge = judge.New(p, *suite.Rubric, judge.NewCache())
		r.opts.JudgeEnabled = true
	}
	return r, nil
}

// Progress returns the progress event channel.
func (r *Runner) Progress() <-chan ProgressEvent {
	return r.progress
}

// Run executes all cases and returns aggregated results.
func (r *Runner) Run(ctx context.Context) (*eval.RunResult, error) {
	runID := fmt.Sprintf("run-%d", time.Now().UnixNano())
	started := time.Now()
	total := len(r.suite.Cases)
	r.emit(ProgressEvent{Type: "start", RunID: runID, Total: total})

	results := make([]eval.CaseResult, total)
	sem := make(chan struct{}, r.opts.Concurrency)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var firstErr error

	for i, c := range r.suite.Cases {
		wg.Add(1)
		go func(idx int, cas eval.Case) {
			defer wg.Done()
			select {
			case <-ctx.Done():
				return
			case sem <- struct{}{}:
				defer func() { <-sem }()
			}
			r.emit(ProgressEvent{Type: "case_start", CaseID: cas.ID, Index: idx + 1, Total: total, RunID: runID})
			result, err := r.runCaseWithRetry(ctx, cas)
			if err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = err
				}
				mu.Unlock()
				result = &eval.CaseResult{
					CaseID: cas.ID, Mode: cas.Mode, Passed: false,
					Error: err.Error(), StartedAt: time.Now(), CompletedAt: time.Now(),
				}
			}
			mu.Lock()
			results[idx] = *result
			mu.Unlock()
			r.emit(ProgressEvent{Type: "case_done", CaseID: cas.ID, Index: idx + 1, Total: total, Result: result, RunID: runID})
		}(i, c)
	}
	wg.Wait()

	passed := 0
	for _, cr := range results {
		if cr.Passed {
			passed++
		}
	}
	completed := time.Now()
	runResult := &eval.RunResult{
		ID: runID, SuiteName: r.suite.Name, Passed: passed == total,
		TotalCases: total, PassedCases: passed, FailedCases: total - passed,
		Cases: results, StartedAt: started, CompletedAt: completed,
		Duration: completed.Sub(started),
	}
	r.emit(ProgressEvent{Type: "done", RunID: runID, Total: total, Message: fmt.Sprintf("%d/%d passed", passed, total)})
	close(r.progress)
	if firstErr != nil && passed == 0 {
		return runResult, firstErr
	}
	return runResult, nil
}

func (r *Runner) runCaseWithRetry(ctx context.Context, c eval.Case) (*eval.CaseResult, error) {
	var lastErr error
	attempts := r.opts.Retries + 1
	for attempt := 0; attempt < attempts; attempt++ {
		result, err := r.runCase(ctx, c)
		if err == nil {
			return result, nil
		}
		lastErr = err
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Duration(attempt+1) * 100 * time.Millisecond):
		}
	}
	return nil, lastErr
}

func (r *Runner) runCase(ctx context.Context, c eval.Case) (*eval.CaseResult, error) {
	started := time.Now()
	var traj *eval.Trajectory
	var output string
	var metrics eval.Metrics
	var err error

	switch c.Mode {
	case eval.ModeMultiTurn:
		traj, output, metrics, err = r.runMultiTurn(ctx, c)
	default:
		traj, output, metrics, err = r.runSingleTurn(ctx, c)
	}
	if err != nil {
		return nil, err
	}

	var scorers []eval.ScorerResult
	if c.Expected != nil {
		scorers = append(scorers, deterministic.Score(output, c.Expected)...)
		scorers = append(scorers, trajscorer.Score(traj, c.Expected)...)
		scorers = append(scorers, trajscorer.ScoreConversation(traj)...)
		if c.Expected.Safety != nil {
			scorers = append(scorers, safety.Validate(output, c.Expected.Safety)...)
		}
		bd := perf.Analyze(traj)
		scorers = append(scorers, perf.CheckThresholds(bd, c.Expected)...)
		metrics.P50Ms = bd.P50Ms
		metrics.P95Ms = bd.P95Ms
		metrics.P99Ms = bd.P99Ms
		metrics.TotalCost = bd.TotalCostUSD
		metrics.LatencyMs = bd.TotalLatencyMs
	}

	passed := allScorersPassed(scorers)
	if r.opts.FailFast && !passed {
		return r.buildResult(c, output, traj, metrics, scorers, nil, passed, started), nil
	}

	var judgeResult *eval.JudgeResult
	if r.judge != nil && r.opts.JudgeEnabled {
		jr, jErr := r.judge.Score(ctx, c, traj, output)
		if jErr != nil {
			return nil, fmt.Errorf("judge: %w", jErr)
		}
		judgeResult = jr
		if !jr.Passed {
			passed = false
		}
		if c.Expected != nil && c.Expected.MinScore > 0 && jr.Overall < c.Expected.MinScore {
			passed = false
		}
	}

	return r.buildResult(c, output, traj, metrics, scorers, judgeResult, passed, started), nil
}

func (r *Runner) runSingleTurn(ctx context.Context, c eval.Case) (*eval.Trajectory, string, eval.Metrics, error) {
	input := fmt.Sprintf("%v", c.Input)
	resp, err := r.target.RunTurn(ctx, target.TurnRequest{CaseID: c.ID, Message: input, Metadata: c.Metadata})
	if err != nil {
		return nil, "", eval.Metrics{}, err
	}
	output := fmt.Sprintf("%v", resp.FinalOutput)
	if output == "" && resp.Trajectory != nil {
		output = resp.Trajectory.FinalOutput()
	}
	return resp.Trajectory, output, resp.Metrics, nil
}

func (r *Runner) runMultiTurn(ctx context.Context, c eval.Case) (*eval.Trajectory, string, eval.Metrics, error) {
	if len(c.Turns) == 0 {
		return nil, "", eval.Metrics{}, fmt.Errorf("multi_turn case %s has no turns", c.ID)
	}
	var history []eval.Turn
	var totalMetrics eval.Metrics
	for _, ut := range c.Turns {
		resp, err := r.target.RunTurn(ctx, target.TurnRequest{
			CaseID: c.ID, Message: ut.Message, History: history, Metadata: c.Metadata,
		})
		if err != nil {
			return nil, "", eval.Metrics{}, err
		}
		history = resp.Trajectory.Turns
		totalMetrics.LatencyMs += resp.Metrics.LatencyMs
		totalMetrics.TokensIn += resp.Metrics.TokensIn
		totalMetrics.TokensOut += resp.Metrics.TokensOut
		totalMetrics.TotalCost += resp.Metrics.TotalCost
	}
	traj := &eval.Trajectory{Turns: history}
	output := traj.FinalOutput()
	return traj, output, totalMetrics, nil
}

func (r *Runner) buildResult(c eval.Case, output string, traj *eval.Trajectory, metrics eval.Metrics,
	scorers []eval.ScorerResult, judgeResult *eval.JudgeResult, passed bool, started time.Time) *eval.CaseResult {
	return &eval.CaseResult{
		CaseID: c.ID, Mode: c.Mode, Passed: passed, Output: output,
		Trajectory: traj, Metrics: metrics, Scorers: scorers, Judge: judgeResult,
		StartedAt: started, CompletedAt: time.Now(), Duration: time.Since(started),
	}
}

func (r *Runner) emit(ev ProgressEvent) {
	select {
	case r.progress <- ev:
	default:
	}
}

func allScorersPassed(scorers []eval.ScorerResult) bool {
	for _, s := range scorers {
		if !s.Passed {
			return false
		}
	}
	return true
}

// InputString extracts string input from a case.
func InputString(c eval.Case) string {
	if s, ok := c.Input.(string); ok {
		return s
	}
	return strings.TrimSpace(fmt.Sprintf("%v", c.Input))
}
