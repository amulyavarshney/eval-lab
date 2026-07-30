package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/amulyavarshney/eval-lab/internal/config"
	"github.com/amulyavarshney/eval-lab/pkg/eval"
)

// Store persists evaluation run results.
type Store struct {
	dir string
}

// New creates a results store.
func New(dir string) *Store {
	if dir == "" {
		dir = ".eval/results"
	}
	return &Store{dir: dir}
}

// Save persists a run result.
func (s *Store) Save(result *eval.RunResult) (string, error) {
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(s.dir, result.ID+".json")
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", err
	}
	latestPath := filepath.Join(s.dir, "latest.json")
	_ = os.WriteFile(latestPath, data, 0o644)
	return path, nil
}

// Load reads a run result by ID or path.
func (s *Store) Load(idOrPath string) (*eval.RunResult, error) {
	path := idOrPath
	if !strings.Contains(idOrPath, string(os.PathSeparator)) && !strings.HasSuffix(idOrPath, ".json") {
		path = filepath.Join(s.dir, idOrPath+".json")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("load run: %w", err)
	}
	var result eval.RunResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// List returns all run IDs sorted by time (newest first).
func (s *Store) List() ([]string, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var ids []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		name := strings.TrimSuffix(e.Name(), ".json")
		if name == "latest" {
			continue
		}
		ids = append(ids, name)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] > ids[j] })
	return ids, nil
}

// Snapshot saves a named snapshot of a run.
func (s *Store) Snapshot(runID, name string) (string, error) {
	result, err := s.Load(runID)
	if err != nil {
		return "", err
	}
	snapDir := filepath.Join(s.dir, "snapshots")
	if err := os.MkdirAll(snapDir, 0o755); err != nil {
		return "", err
	}
	result.Metadata = map[string]any{
		"snapshot":    name,
		"snapshot_at": time.Now().Format(time.RFC3339),
		"source_run":  runID,
	}
	path := filepath.Join(snapDir, name+".json")
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return "", err
	}
	return path, os.WriteFile(path, data, 0o644)
}

// CompareResult holds diff between two runs.
type CompareResult struct {
	BaselineID    string          `json:"baseline_id"`
	CandidateID   string          `json:"candidate_id"`
	ScoreDelta    float64         `json:"score_delta"`
	LatencyDelta  int64           `json:"latency_delta_ms"`
	PassRateDelta float64         `json:"pass_rate_delta"`
	CaseDiffs []CaseDiff `json:"case_diffs"`
	Passed    bool       `json:"passed"`
}

// CaseDiff is per-case comparison.
type CaseDiff struct {
	CaseID          string  `json:"case_id"`
	BaselinePassed  bool    `json:"baseline_passed"`
	CandidatePassed bool    `json:"candidate_passed"`
	ScoreDelta      float64 `json:"score_delta,omitempty"`
	LatencyDelta    int64   `json:"latency_delta_ms,omitempty"`
}

// Compare diffs two run results.
func Compare(baseline, candidate *eval.RunResult) *CompareResult {
	cr := &CompareResult{
		BaselineID:  baseline.ID,
		CandidateID: candidate.ID,
	}
	if baseline.TotalCases > 0 {
		baseRate := float64(baseline.PassedCases) / float64(baseline.TotalCases)
		candRate := float64(candidate.PassedCases) / float64(candidate.TotalCases)
		cr.PassRateDelta = candRate - baseRate
	}
	cr.LatencyDelta = avgLatency(candidate) - avgLatency(baseline)
	cr.ScoreDelta = avgScore(candidate) - avgScore(baseline)

	baseMap := make(map[string]eval.CaseResult)
	for _, c := range baseline.Cases {
		baseMap[c.CaseID] = c
	}
	for _, c := range candidate.Cases {
		bc, ok := baseMap[c.CaseID]
		diff := CaseDiff{
			CaseID:          c.CaseID,
			BaselinePassed:  ok && bc.Passed,
			CandidatePassed: c.Passed,
		}
		if ok {
			diff.LatencyDelta = c.Metrics.LatencyMs - bc.Metrics.LatencyMs
		}
		if c.Judge != nil && ok && bc.Judge != nil {
			diff.ScoreDelta = c.Judge.Overall - bc.Judge.Overall
		}
		cr.CaseDiffs = append(cr.CaseDiffs, diff)
	}
	cr.Passed = candidate.Passed && cr.PassRateDelta >= 0
	return cr
}

func avgLatency(r *eval.RunResult) int64 {
	if r == nil || len(r.Cases) == 0 {
		return 0
	}
	var total int64
	for _, c := range r.Cases {
		total += c.Metrics.LatencyMs
	}
	return total / int64(len(r.Cases))
}

func avgScore(r *eval.RunResult) float64 {
	if r == nil || len(r.Cases) == 0 {
		return 0
	}
	var total float64
	var count int
	for _, c := range r.Cases {
		if c.Judge != nil {
			total += c.Judge.Overall
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return total / float64(count)
}

// CheckThresholds validates run against suite thresholds.
func CheckThresholds(result *eval.RunResult, t config.Thresholds) (bool, []string) {
	var failures []string
	if t.MinPassRate > 0 && result.TotalCases > 0 {
		rate := float64(result.PassedCases) / float64(result.TotalCases)
		if rate < t.MinPassRate {
			failures = append(failures, fmt.Sprintf("pass rate %.2f < min %.2f", rate, t.MinPassRate))
		}
	}
	if t.MinOverallScore > 0 {
		score := avgScore(result)
		if score < t.MinOverallScore {
			failures = append(failures, fmt.Sprintf("overall score %.2f < min %.2f", score, t.MinOverallScore))
		}
	}
	if t.MaxP95Ms > 0 {
		for _, c := range result.Cases {
			if c.Metrics.P95Ms > t.MaxP95Ms {
				failures = append(failures, fmt.Sprintf("case %s p95 %dms > max %dms", c.CaseID, c.Metrics.P95Ms, t.MaxP95Ms))
			}
		}
	}
	if t.MaxCostUSD > 0 {
		var cost float64
		for _, c := range result.Cases {
			cost += c.Metrics.TotalCost
		}
		if cost > t.MaxCostUSD {
			failures = append(failures, fmt.Sprintf("total cost $%.4f > max $%.4f", cost, t.MaxCostUSD))
		}
	}
	return len(failures) == 0, failures
}

// Dir returns the store directory path.
func (s *Store) Dir() string {
	return s.dir
}
