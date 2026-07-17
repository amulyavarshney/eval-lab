package server

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/config"
	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/generate"
	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/perf"
	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/provider"
	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/report"
	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/runner"
	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/store"
	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/target"
	"github.com/amulyavarshney/LLM_Evaluation_Go/pkg/eval"
)

//go:embed all:dist
var distFS embed.FS

// Server is the eval HTTP API and dashboard.
type Server struct {
	addr     string
	store    *store.Store
	cfg      *config.Config
	registry *provider.Registry
	mu       sync.RWMutex
	active   map[string]*activeRun
}

type activeRun struct {
	ID        string    `json:"id"`
	SuitePath string    `json:"suite_path"`
	StartedAt time.Time `json:"started_at"`
	Status    string    `json:"status"`
}

// RunSummary is a lightweight list item for the dashboard.
type RunSummary struct {
	ID          string    `json:"id"`
	SuiteName   string    `json:"suite_name"`
	Passed      bool      `json:"passed"`
	TotalCases  int       `json:"total_cases"`
	PassedCases int       `json:"passed_cases"`
	FailedCases int       `json:"failed_cases"`
	AvgLatency  int64     `json:"avg_latency_ms"`
	AvgScore    float64   `json:"avg_score"`
	StartedAt   time.Time `json:"started_at"`
	DurationMs  int64     `json:"duration_ms"`
}

// RunDetail wraps a run with computed insights.
type RunDetail struct {
	*eval.RunResult
	Insights *RunInsights `json:"insights"`
}

// RunInsights aggregates performance and recommendations for a run.
type RunInsights struct {
	AvgLatencyMs   int64                 `json:"avg_latency_ms"`
	P50Ms          int64                 `json:"p50_ms"`
	P95Ms          int64                 `json:"p95_ms"`
	P99Ms          int64                 `json:"p99_ms"`
	TotalCostUSD   float64               `json:"total_cost_usd"`
	TokensIn       int                   `json:"tokens_in"`
	TokensOut      int                   `json:"tokens_out"`
	AvgJudgeScore  float64               `json:"avg_judge_score"`
	DimensionAvgs  map[string]float64    `json:"dimension_avgs"`
	LatencyByCase  []CaseLatencyPoint    `json:"latency_by_case"`
	ScoreByCase    []CaseScorePoint      `json:"score_by_case"`
	ByAgent        map[string]int64      `json:"by_agent"`
	ByTool         map[string]int64      `json:"by_tool"`
	Recommendations []perf.Recommendation `json:"recommendations"`
}

// CaseLatencyPoint is chart data for case latency.
type CaseLatencyPoint struct {
	CaseID    string `json:"case_id"`
	LatencyMs int64  `json:"latency_ms"`
	Passed    bool   `json:"passed"`
}

// CaseScorePoint is chart data for judge scores.
type CaseScorePoint struct {
	CaseID string  `json:"case_id"`
	Score  float64 `json:"score"`
	Passed bool    `json:"passed"`
}

// SuiteInfo describes a discoverable suite file.
type SuiteInfo struct {
	Path string `json:"path"`
	Name string `json:"name"`
}

// New creates a new server.
func New(addr string, cfg *config.Config) (*Server, error) {
	reg, err := provider.BuildFromConfig(cfg)
	if err != nil {
		return nil, err
	}
	storeDir := cfg.StoreDir
	if storeDir == "" {
		storeDir = ".eval/results"
	}
	return &Server{
		addr:     addr,
		store:    store.New(storeDir),
		cfg:      cfg,
		registry: reg,
		active:   make(map[string]*activeRun),
	}, nil
}

// ListenAndServe starts the HTTP server.
func (s *Server) ListenAndServe() error {
	mux := http.NewServeMux()
	s.registerRoutes(mux)
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		return fmt.Errorf("embed dist: %w (run: cd web && npm ci && npm run build)", err)
	}
	mux.Handle("/", spaHandler(http.FS(sub)))
	fmt.Printf("eval dashboard: http://%s\n", s.addr)
	return http.ListenAndServe(s.addr, withCORS(mux))
}

func (s *Server) registerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/v1/health", s.handleHealth)
	mux.HandleFunc("/api/v1/runs", s.handleRuns)
	mux.HandleFunc("/api/v1/runs/", s.handleRunSubroutes)
	mux.HandleFunc("/api/v1/suites", s.handleSuites)
	mux.HandleFunc("/api/v1/playground", s.handlePlayground)
	mux.HandleFunc("/api/v1/generate", s.handleGenerate)
	mux.HandleFunc("/api/v1/providers", s.handleProviders)
	mux.HandleFunc("/api/v1/compare", s.handleCompare)
	mux.HandleFunc("/api/v1/active", s.handleActive)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func spaHandler(fsys http.FileSystem) http.Handler {
	fileServer := http.FileServer(fsys)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		path := r.URL.Path
		if path == "/" {
			fileServer.ServeHTTP(w, r)
			return
		}
		f, err := fsys.Open(path)
		if err != nil {
			r2 := r.Clone(r.Context())
			r2.URL.Path = "/"
			fileServer.ServeHTTP(w, r2)
			return
		}
		_ = f.Close()
		fileServer.ServeHTTP(w, r)
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{
		"status":    "ok",
		"time":      time.Now().UTC(),
		"providers": s.registry.List(),
	})
}

func (s *Server) handleActive(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*activeRun, 0, len(s.active))
	for _, a := range s.active {
		list = append(list, a)
	}
	writeJSON(w, list)
}

func (s *Server) handleSuites(w http.ResponseWriter, r *http.Request) {
	roots := []string{"testdata/suites", "testdata/suites/"}
	var suites []SuiteInfo
	seen := map[string]bool{}
	for _, root := range roots {
		_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			if !strings.HasSuffix(path, ".yaml") && !strings.HasSuffix(path, ".yml") {
				return nil
			}
			if seen[path] {
				return nil
			}
			seen[path] = true
			name := strings.TrimSuffix(d.Name(), filepath.Ext(d.Name()))
			if suite, err := config.LoadSuite(path); err == nil && suite.Name != "" {
				name = suite.Name
			}
			suites = append(suites, SuiteInfo{Path: path, Name: name})
			return nil
		})
	}
	writeJSON(w, suites)
}

func (s *Server) handleRuns(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		ids, err := s.store.List()
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		limit := 50
		if len(ids) > limit {
			ids = ids[:limit]
		}
		summaries := make([]RunSummary, 0, len(ids))
		for _, id := range ids {
			result, err := s.store.Load(id)
			if err != nil {
				continue
			}
			summaries = append(summaries, summarize(result))
		}
		writeJSON(w, summaries)
	case http.MethodPost:
		var req struct {
			SuitePath string `json:"suite_path"`
			Stream    bool   `json:"stream"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		if req.SuitePath == "" {
			http.Error(w, "suite_path required", 400)
			return
		}
		if req.Stream || strings.Contains(r.Header.Get("Accept"), "text/event-stream") {
			s.streamSuite(w, r, req.SuitePath)
			return
		}
		result, err := s.runSuite(r.Context(), req.SuitePath, nil)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, enrich(result))
	default:
		http.Error(w, "method not allowed", 405)
	}
}

func (s *Server) handleRunSubroutes(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/v1/runs/")
	parts := strings.Split(rest, "/")
	if parts[0] == "" {
		http.Error(w, "run id required", 400)
		return
	}
	id := parts[0]
	if len(parts) >= 2 && parts[1] == "insights" {
		result, err := s.store.Load(id)
		if err != nil {
			http.Error(w, err.Error(), 404)
			return
		}
		writeJSON(w, buildInsights(result))
		return
	}
	if r.URL.Query().Get("format") != "" {
		result, err := s.store.Load(id)
		if err != nil {
			http.Error(w, err.Error(), 404)
			return
		}
		data, err := report.Format(result, r.URL.Query().Get("format"), nil)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		ct := "text/plain"
		switch r.URL.Query().Get("format") {
		case "json":
			ct = "application/json"
		case "junit":
			ct = "application/xml"
		case "md":
			ct = "text/markdown"
		}
		w.Header().Set("Content-Type", ct)
		_, _ = w.Write(data)
		return
	}
	result, err := s.store.Load(id)
	if err != nil {
		http.Error(w, err.Error(), 404)
		return
	}
	writeJSON(w, enrich(result))
}

func (s *Server) handlePlayground(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", 405)
		return
	}
	var req struct {
		Message  string          `json:"message"`
		Messages []string        `json:"messages"`
		Mode     string          `json:"mode"`
		History  []eval.Turn     `json:"history"`
		Target   string          `json:"target"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	tgtType := req.Target
	if tgtType == "" {
		tgtType = "mock"
	}
	tgt, err := target.BuildFromConfig(config.TargetConfig{Type: tgtType}, s.registry)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	mode := req.Mode
	if mode == "" {
		mode = eval.ModeSingleTurn
	}

	if mode == eval.ModeMultiTurn || len(req.Messages) > 0 {
		msgs := req.Messages
		if len(msgs) == 0 && req.Message != "" {
			msgs = []string{req.Message}
		}
		turns := make([]eval.UserTurn, 0, len(msgs))
		for _, m := range msgs {
			turns = append(turns, eval.UserTurn{Message: m})
		}
		resp, err := tgt.RunSession(r.Context(), target.SessionRequest{
			CaseID: "playground",
			Turns:  turns,
		})
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		bd := perf.Analyze(resp.Trajectory)
		writeJSON(w, map[string]any{
			"mode":            mode,
			"output":          resp.FinalOutput,
			"trajectory":      resp.Trajectory,
			"metrics":         resp.Metrics,
			"performance":     bd,
			"recommendations": perf.Recommend(bd, nil),
		})
		return
	}

	resp, err := tgt.RunTurn(r.Context(), target.TurnRequest{
		CaseID:  "playground",
		Message: req.Message,
		History: req.History,
	})
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	bd := perf.Analyze(resp.Trajectory)
	writeJSON(w, map[string]any{
		"mode":            mode,
		"output":          resp.FinalOutput,
		"trajectory":      resp.Trajectory,
		"metrics":         resp.Metrics,
		"performance":     bd,
		"recommendations": perf.Recommend(bd, nil),
	})
}

func (s *Server) handleGenerate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", 405)
		return
	}
	var req struct {
		TraceID     string `json:"trace_id"`
		FixturePath string `json:"fixture_path"`
		BulkIDs     []string `json:"trace_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	if len(req.BulkIDs) > 0 {
		cases := make([]*eval.Case, 0, len(req.BulkIDs))
		errors := make([]map[string]string, 0)
		for _, id := range req.BulkIDs {
			c, err := generate.FromTrace(r.Context(), generate.Options{
				TraceID: id, FixturePath: req.FixturePath,
			})
			if err != nil {
				errors = append(errors, map[string]string{"trace_id": id, "error": err.Error()})
				continue
			}
			cases = append(cases, c)
		}
		writeJSON(w, map[string]any{"cases": cases, "errors": errors})
		return
	}
	c, err := generate.FromTrace(r.Context(), generate.Options{
		TraceID: req.TraceID, FixturePath: req.FixturePath,
	})
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, c)
}

func (s *Server) handleProviders(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{
		"providers": s.registry.List(),
	})
}

func (s *Server) handleCompare(w http.ResponseWriter, r *http.Request) {
	baseline := r.URL.Query().Get("baseline")
	candidate := r.URL.Query().Get("candidate")
	if r.Method == http.MethodPost {
		var req struct {
			Baseline  string `json:"baseline"`
			Candidate string `json:"candidate"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.Baseline != "" {
			baseline = req.Baseline
		}
		if req.Candidate != "" {
			candidate = req.Candidate
		}
	}
	if baseline == "" || candidate == "" {
		http.Error(w, "baseline and candidate required", 400)
		return
	}
	b, err := s.store.Load(baseline)
	if err != nil {
		http.Error(w, err.Error(), 404)
		return
	}
	c, err := s.store.Load(candidate)
	if err != nil {
		http.Error(w, err.Error(), 404)
		return
	}
	writeJSON(w, store.Compare(b, c))
}

func (s *Server) streamSuite(w http.ResponseWriter, r *http.Request, suitePath string) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", 500)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	progress := make(chan runner.ProgressEvent, 64)
	done := make(chan struct{})
	var result *eval.RunResult
	var runErr error

	go func() {
		defer close(done)
		result, runErr = s.runSuite(r.Context(), suitePath, progress)
	}()

	send := func(event string, payload any) {
		data, _ := json.Marshal(payload)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, data)
		flusher.Flush()
	}

	send("start", map[string]string{"suite_path": suitePath})
	for {
		select {
		case <-r.Context().Done():
			return
		case ev, ok := <-progress:
			if !ok {
				goto finish
			}
			send(ev.Type, ev)
		case <-done:
			goto finish
		}
	}
finish:
	// drain remaining progress
	for {
		select {
		case ev, ok := <-progress:
			if !ok {
				goto end
			}
			send(ev.Type, ev)
		default:
			goto end
		}
	}
end:
	if runErr != nil {
		send("error", map[string]string{"message": runErr.Error()})
		return
	}
	send("complete", enrich(result))
}

func (s *Server) runSuite(ctx context.Context, suitePath string, progressOut chan<- runner.ProgressEvent) (*eval.RunResult, error) {
	closeProgress := func() {
		if progressOut != nil {
			close(progressOut)
			progressOut = nil
		}
	}
	suite, err := config.LoadSuite(suitePath)
	if err != nil {
		closeProgress()
		return nil, err
	}
	tgt, err := target.BuildFromConfig(suite.Target, s.registry)
	if err != nil {
		closeProgress()
		return nil, err
	}
	rn, err := runner.New(suite, tgt, s.registry, runner.Options{})
	if err != nil {
		closeProgress()
		return nil, err
	}

	activeID := fmt.Sprintf("active-%d", time.Now().UnixNano())
	s.mu.Lock()
	s.active[activeID] = &activeRun{ID: activeID, SuitePath: suitePath, StartedAt: time.Now(), Status: "running"}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.active, activeID)
		s.mu.Unlock()
	}()

	go func() {
		for ev := range rn.Progress() {
			if progressOut != nil {
				select {
				case progressOut <- ev:
				default:
				}
			}
		}
		if progressOut != nil {
			close(progressOut)
		}
	}()

	result, err := rn.Run(ctx)
	if err != nil {
		return nil, err
	}
	_, _ = s.store.Save(result)
	return result, nil
}

func summarize(r *eval.RunResult) RunSummary {
	var lat int64
	var score float64
	var scoreN int
	for _, c := range r.Cases {
		lat += c.Metrics.LatencyMs
		if c.Judge != nil {
			score += c.Judge.Overall
			scoreN++
		}
	}
	avgLat := int64(0)
	if len(r.Cases) > 0 {
		avgLat = lat / int64(len(r.Cases))
	}
	avgScore := 0.0
	if scoreN > 0 {
		avgScore = score / float64(scoreN)
	}
	return RunSummary{
		ID: r.ID, SuiteName: r.SuiteName, Passed: r.Passed,
		TotalCases: r.TotalCases, PassedCases: r.PassedCases, FailedCases: r.FailedCases,
		AvgLatency: avgLat, AvgScore: avgScore, StartedAt: r.StartedAt,
		DurationMs: r.Duration.Milliseconds(),
	}
}

func enrich(r *eval.RunResult) *RunDetail {
	return &RunDetail{RunResult: r, Insights: buildInsights(r)}
}

func buildInsights(r *eval.RunResult) *RunInsights {
	ins := &RunInsights{
		DimensionAvgs: make(map[string]float64),
		ByAgent:       make(map[string]int64),
		ByTool:        make(map[string]int64),
	}
	if r == nil || len(r.Cases) == 0 {
		return ins
	}
	var latencies []int64
	var scoreSum float64
	var scoreN int
	dimSums := map[string]float64{}
	dimNs := map[string]int{}
	var combined perf.Breakdown

	for _, c := range r.Cases {
		ins.LatencyByCase = append(ins.LatencyByCase, CaseLatencyPoint{
			CaseID: c.CaseID, LatencyMs: c.Metrics.LatencyMs, Passed: c.Passed,
		})
		latencies = append(latencies, c.Metrics.LatencyMs)
		ins.TotalCostUSD += c.Metrics.TotalCost
		ins.TokensIn += c.Metrics.TokensIn
		ins.TokensOut += c.Metrics.TokensOut
		if c.Judge != nil {
			scoreSum += c.Judge.Overall
			scoreN++
			ins.ScoreByCase = append(ins.ScoreByCase, CaseScorePoint{
				CaseID: c.CaseID, Score: c.Judge.Overall, Passed: c.Judge.Passed,
			})
			for _, d := range c.Judge.Dimensions {
				dimSums[d.Name] += d.Score
				dimNs[d.Name]++
			}
		}
		bd := perf.Analyze(c.Trajectory)
		for k, v := range bd.ByAgent {
			ins.ByAgent[k] += v
			combined.ByAgent = mergeMap(combined.ByAgent, k, v)
		}
		for k, v := range bd.ByTool {
			ins.ByTool[k] += v
			combined.ByTool = mergeMap(combined.ByTool, k, v)
		}
		combined.TotalLatencyMs += bd.TotalLatencyMs
		combined.SlowestSteps = append(combined.SlowestSteps, bd.SlowestSteps...)
	}
	if len(r.Cases) > 0 {
		ins.AvgLatencyMs = sum(latencies) / int64(len(latencies))
	}
	if scoreN > 0 {
		ins.AvgJudgeScore = scoreSum / float64(scoreN)
	}
	for k, v := range dimSums {
		ins.DimensionAvgs[k] = v / float64(dimNs[k])
	}
	sorted := append([]int64(nil), latencies...)
	sortInt64(sorted)
	ins.P50Ms = pct(sorted, 50)
	ins.P95Ms = pct(sorted, 95)
	ins.P99Ms = pct(sorted, 99)
	combined.P95Ms = ins.P95Ms
	ins.Recommendations = perf.Recommend(&combined, nil)
	return ins
}

func mergeMap(m map[string]int64, k string, v int64) map[string]int64 {
	if m == nil {
		m = make(map[string]int64)
	}
	m[k] += v
	return m
}

func sum(xs []int64) int64 {
	var t int64
	for _, x := range xs {
		t += x
	}
	return t
}

func sortInt64(xs []int64) {
	for i := 0; i < len(xs); i++ {
		for j := i + 1; j < len(xs); j++ {
			if xs[j] < xs[i] {
				xs[i], xs[j] = xs[j], xs[i]
			}
		}
	}
}

func pct(sorted []int64, p int) int64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := (p * len(sorted)) / 100
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}
