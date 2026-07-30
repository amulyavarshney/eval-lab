package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/amulyavarshney/eval-lab/internal/config"
	"github.com/amulyavarshney/eval-lab/internal/generate"
	"github.com/amulyavarshney/eval-lab/internal/provider"
	"github.com/amulyavarshney/eval-lab/internal/report"
	"github.com/amulyavarshney/eval-lab/internal/runner"
	"github.com/amulyavarshney/eval-lab/internal/scorer/judge"
	"github.com/amulyavarshney/eval-lab/internal/server"
	"github.com/amulyavarshney/eval-lab/internal/store"
	"github.com/amulyavarshney/eval-lab/internal/target"
	"github.com/amulyavarshney/eval-lab/pkg/eval"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var (
	jsonOutput bool
	configPath string
	storeDir   string
)

func main() {
	root := &cobra.Command{
		Use:   "eval",
		Short: "Go LLM Evaluation Framework",
		Long:  "Production-ready evaluation for single-turn and multi-turn agentic systems.",
	}
	root.PersistentFlags().BoolVar(&jsonOutput, "json", false, "Output JSON")
	root.PersistentFlags().StringVar(&configPath, "config", "", "Global config file")
	root.PersistentFlags().StringVar(&storeDir, "store", ".eval/results", "Results store directory")

	root.AddCommand(
		newRunCmd(),
		newBenchCmd(),
		newCompareCmd(),
		newGenerateCmd(),
		newImportCmd(),
		newJudgeCmd(),
		newReportCmd(),
		newServeCmd(),
		newProvidersCmd(),
		newRubricCmd(),
	)
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func loadConfig() (*config.Config, error) {
	return config.LoadConfig(configPath)
}

func loadStore() *store.Store {
	return store.New(storeDir)
}

func output(v any) {
	if jsonOutput {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(v)
		return
	}
	switch r := v.(type) {
	case *eval.RunResult:
		fmt.Printf("Run %s: %d/%d passed (%s)\n", r.ID, r.PassedCases, r.TotalCases, passStr(r.Passed))
	case *store.CompareResult:
		fmt.Printf("Compare: pass rate delta %+.2f, score delta %+.2f, latency delta %+dms\n",
			r.PassRateDelta, r.ScoreDelta, r.LatencyDelta)
	default:
		b, _ := json.MarshalIndent(v, "", "  ")
		fmt.Println(string(b))
	}
}

func passStr(p bool) string {
	if p {
		return "PASS"
	}
	return "FAIL"
}

func runSuite(ctx context.Context, suitePath string, opts runner.Options) (*eval.RunResult, error) {
	suite, err := config.LoadSuite(suitePath)
	if err != nil {
		return nil, err
	}
	cfg, err := loadConfig()
	if err != nil {
		return nil, err
	}
	reg, err := provider.BuildFromConfig(cfg)
	if err != nil {
		return nil, err
	}
	tgt, err := target.BuildFromConfig(suite.Target, reg)
	if err != nil {
		return nil, err
	}
	r, err := runner.New(suite, tgt, reg, opts)
	if err != nil {
		return nil, err
	}
	if !jsonOutput {
		go func() {
			for ev := range r.Progress() {
				if ev.Type == "case_done" && ev.Result != nil {
					fmt.Fprintf(os.Stderr, "[%s] %s\n", passStr(ev.Result.Passed), ev.CaseID)
				}
			}
		}()
	}
	result, err := r.Run(ctx)
	if err != nil && result == nil {
		return nil, err
	}
	st := loadStore()
	path, _ := st.Save(result)
	if !jsonOutput && path != "" {
		fmt.Fprintf(os.Stderr, "Results saved: %s\n", path)
	}
	ok, failures := store.CheckThresholds(result, suite.Thresholds)
	if !ok {
		for _, f := range failures {
			fmt.Fprintf(os.Stderr, "Threshold breach: %s\n", f)
		}
		return result, fmt.Errorf("threshold breach")
	}
	if !result.Passed {
		return result, fmt.Errorf("suite failed: %d/%d cases failed", result.FailedCases, result.TotalCases)
	}
	return result, nil
}

func newRunCmd() *cobra.Command {
	var suitePath, dir string
	var concurrency int
	var failFast bool
	cmd := &cobra.Command{
		Use:   "run",
		Short: "Run evaluation suite(s)",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
			defer cancel()
			opts := runner.Options{Concurrency: concurrency, FailFast: failFast}
			if dir != "" {
				entries, err := os.ReadDir(dir)
				if err != nil {
					return err
				}
				var lastResult *eval.RunResult
				for _, e := range entries {
					if e.IsDir() {
						continue
					}
					name := e.Name()
					if !strings.HasSuffix(name, ".yaml") && !strings.HasSuffix(name, ".yml") {
						continue
					}
					r, err := runSuite(ctx, filepath.Join(dir, name), opts)
					if err != nil {
						return err
					}
					lastResult = r
				}
				output(lastResult)
				return nil
			}
			if suitePath == "" {
				return fmt.Errorf("specify -c suite.yaml or --dir suites/")
			}
			result, err := runSuite(ctx, suitePath, opts)
			output(result)
			return err
		},
	}
	cmd.Flags().StringVarP(&suitePath, "config", "c", "", "Suite YAML file")
	cmd.Flags().StringVar(&dir, "dir", "", "Directory of suite files")
	cmd.Flags().IntVar(&concurrency, "concurrency", 0, "Worker concurrency")
	cmd.Flags().BoolVar(&failFast, "fail-fast-scorers", false, "Skip judge when deterministic scorers fail")
	return cmd
}

func newBenchCmd() *cobra.Command {
	var suitePath, baselineName string
	cmd := &cobra.Command{
		Use:   "bench",
		Short: "Run suite and compare to baseline snapshot",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
			defer cancel()
			result, err := runSuite(ctx, suitePath, runner.Options{})
			if err != nil && result == nil {
				return err
			}
			st := loadStore()
			if baselineName != "" {
				baselinePath := filepath.Join(st.Dir(), "snapshots", baselineName+".json")
				baseline, bErr := st.Load(baselinePath)
				if bErr == nil {
					cmp := store.Compare(baseline, result)
					output(cmp)
					if !cmp.Passed {
						return fmt.Errorf("bench regression detected")
					}
				}
			}
			_, _ = st.Snapshot(result.ID, baselineName)
			output(result)
			return err
		},
	}
	cmd.Flags().StringVarP(&suitePath, "config", "c", "", "Suite YAML file")
	cmd.Flags().StringVar(&baselineName, "baseline", "default", "Baseline snapshot name")
	return cmd
}

func newCompareCmd() *cobra.Command {
	var baseline, candidate string
	cmd := &cobra.Command{
		Use:   "compare",
		Short: "Compare two run results",
		RunE: func(cmd *cobra.Command, args []string) error {
			st := loadStore()
			b, err := st.Load(baseline)
			if err != nil {
				return err
			}
			c, err := st.Load(candidate)
			if err != nil {
				return err
			}
			cmp := store.Compare(b, c)
			output(cmp)
			if !cmp.Passed {
				return fmt.Errorf("comparison failed")
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&baseline, "baseline", "", "Baseline run ID")
	cmd.Flags().StringVar(&candidate, "candidate", "", "Candidate run ID")
	_ = cmd.MarkFlagRequired("baseline")
	_ = cmd.MarkFlagRequired("candidate")
	return cmd
}

func newGenerateCmd() *cobra.Command {
	gen := &cobra.Command{Use: "generate", Short: "Generate test cases from Langfuse traces"}
	var traceID, outPath, fixturePath, format string
	fromTrace := &cobra.Command{
		Use:   "from-trace",
		Short: "Generate case from a single trace ID",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := generate.FromTrace(context.Background(), generate.Options{
				TraceID: traceID, FixturePath: fixturePath, Format: format,
			})
			if err != nil {
				return err
			}
			if outPath != "" {
				if err := generate.WriteCase(c, outPath, format); err != nil {
					return err
				}
			}
			output(c)
			return nil
		},
	}
	fromTrace.Flags().StringVar(&traceID, "trace-id", "", "Langfuse trace ID")
	fromTrace.Flags().StringVar(&outPath, "out", "", "Output file path")
	fromTrace.Flags().StringVar(&fixturePath, "fixture", "", "Local fixture JSON (offline)")
	fromTrace.Flags().StringVar(&format, "format", "yaml", "Output format: yaml|json")

	var tracesFile, outDir string
	fromTraces := &cobra.Command{
		Use:   "from-traces",
		Short: "Bulk generate cases from trace ID file",
		RunE: func(cmd *cobra.Command, args []string) error {
			if outDir == "" {
				outDir = "testdata/datasets/generated"
			}
			cases, err := generate.FromTracesFile(context.Background(), tracesFile, outDir, format)
			if err != nil {
				return err
			}
			output(map[string]any{"count": len(cases), "dir": outDir})
			return nil
		},
	}
	fromTraces.Flags().StringVarP(&tracesFile, "file", "f", "", "Trace IDs file (.txt or .json)")
	fromTraces.Flags().StringVar(&outDir, "out-dir", "", "Output directory")
	fromTraces.Flags().StringVar(&format, "format", "yaml", "Output format")

	gen.AddCommand(fromTrace, fromTraces)
	return gen
}

func newImportCmd() *cobra.Command {
	var datasetName, outPath string
	cmd := &cobra.Command{
		Use:   "import langfuse",
		Short: "Import Langfuse dataset to local cases",
		RunE: func(cmd *cobra.Command, args []string) error {
			if outPath == "" {
				outPath = fmt.Sprintf("testdata/datasets/%s.yaml", datasetName)
			}
			cases, err := generate.ImportDataset(context.Background(), datasetName, outPath)
			if err != nil {
				return err
			}
			output(map[string]any{"count": len(cases), "path": outPath})
			return nil
		},
	}
	cmd.Flags().StringVar(&datasetName, "dataset-name", "", "Langfuse dataset name")
	cmd.Flags().StringVar(&outPath, "out", "", "Output file path")
	_ = cmd.MarkFlagRequired("dataset-name")
	return cmd
}

func newJudgeCmd() *cobra.Command {
	var casePath, rubricPath string
	cmd := &cobra.Command{
		Use:   "judge",
		Short: "Score a single case with LLM judge",
		RunE: func(cmd *cobra.Command, args []string) error {
			data, err := os.ReadFile(casePath)
			if err != nil {
				return err
			}
			var c eval.Case
			if err := yaml.Unmarshal(data, &c); err != nil {
				return fmt.Errorf("parse case: %w", err)
			}
			cfg, err := loadConfig()
			if err != nil {
				return err
			}
			reg, err := provider.BuildFromConfig(cfg)
			if err != nil {
				return err
			}
			rubric, err := config.LoadRubric(rubricPath)
			if err != nil {
				def := eval.DefaultRubric()
				rubric = &def
			}
			p, err := reg.Get("mock")
			if err != nil {
				return err
			}
			j := judge.New(p, *rubric, judge.NewCache())
			tgt := target.NewMock()
			msg := fmt.Sprintf("%v", c.Input)
			if c.Mode == eval.ModeMultiTurn && len(c.Turns) > 0 {
				msg = c.Turns[0].Message
			}
			resp, err := tgt.RunTurn(context.Background(), target.TurnRequest{
				CaseID: c.ID, Message: msg,
			})
			if err != nil {
				return err
			}
			outputStr := resp.Trajectory.FinalOutput()
			result, err := j.Score(context.Background(), c, resp.Trajectory, outputStr)
			if err != nil {
				return err
			}
			output(result)
			return nil
		},
	}
	cmd.Flags().StringVarP(&casePath, "case", "c", "", "Case YAML/JSON file")
	cmd.Flags().StringVarP(&rubricPath, "rubric", "r", "testdata/rubrics/default.yaml", "Rubric YAML file")
	_ = cmd.MarkFlagRequired("case")
	return cmd
}

func newReportCmd() *cobra.Command {
	var format string
	cmd := &cobra.Command{
		Use:   "report [run-id]",
		Short: "Re-render a run report",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			st := loadStore()
			result, err := st.Load(args[0])
			if err != nil {
				return err
			}
			data, err := report.Format(result, format, nil)
			if err != nil {
				return err
			}
			fmt.Print(string(data))
			return nil
		},
	}
	cmd.Flags().StringVar(&format, "format", "md", "Report format: md|json|junit")
	return cmd
}

func newServeCmd() *cobra.Command {
	var addr string
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Start dashboard and playground server",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig()
			if err != nil {
				return err
			}
			if storeDir != "" {
				cfg.StoreDir = storeDir
			}
			srv, err := server.New(addr, cfg)
			if err != nil {
				return err
			}
			return srv.ListenAndServe()
		},
	}
	cmd.Flags().StringVar(&addr, "addr", ":8080", "Listen address")
	return cmd
}

func newProvidersCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "providers",
		Short: "List configured providers",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig()
			if err != nil {
				return err
			}
			reg, err := provider.BuildFromConfig(cfg)
			if err != nil {
				return err
			}
			output(reg.List())
			return nil
		},
	}
}

func newRubricCmd() *cobra.Command {
	rubric := &cobra.Command{Use: "rubric", Short: "Rubric utilities"}
	validate := &cobra.Command{
		Use:   "validate [rubric-file]",
		Short: "Validate a rubric file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := config.LoadRubric(args[0])
			if err != nil {
				return err
			}
			output(map[string]any{"valid": true, "name": r.Name, "dimensions": len(r.Dimensions)})
			return nil
		},
	}
	rubric.AddCommand(validate)
	return rubric
}
