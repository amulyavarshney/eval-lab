package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/amulyavarshney/LLM_Evaluation_Go/pkg/eval"
	"gopkg.in/yaml.v3"
)

// ProviderConfig configures an LLM provider.
type ProviderConfig struct {
	Name    string            `json:"name" yaml:"name"`
	Type    string            `json:"type" yaml:"type"` // openai, anthropic, gemini, compatible, mock
	Model   string            `json:"model" yaml:"model"`
	BaseURL string            `json:"base_url,omitempty" yaml:"base_url,omitempty"`
	APIKey  string            `json:"api_key,omitempty" yaml:"api_key,omitempty"`
	Extra   map[string]string `json:"extra,omitempty" yaml:"extra,omitempty"`
	Timeout time.Duration     `json:"timeout,omitempty" yaml:"timeout,omitempty"`
}

// TargetConfig configures the system under test.
type TargetConfig struct {
	Type    string            `json:"type" yaml:"type"` // http, llm, mock
	BaseURL string            `json:"base_url,omitempty" yaml:"base_url,omitempty"`
	Provider string           `json:"provider,omitempty" yaml:"provider,omitempty"`
	Headers map[string]string `json:"headers,omitempty" yaml:"headers,omitempty"`
	Timeout time.Duration     `json:"timeout,omitempty" yaml:"timeout,omitempty"`
}

// Thresholds defines CI pass/fail gates.
type Thresholds struct {
	MinPassRate   float64 `json:"min_pass_rate,omitempty" yaml:"min_pass_rate,omitempty"`
	MinOverallScore float64 `json:"min_overall_score,omitempty" yaml:"min_overall_score,omitempty"`
	MaxP95Ms      int64   `json:"max_p95_ms,omitempty" yaml:"max_p95_ms,omitempty"`
	MaxCostUSD    float64 `json:"max_cost_usd,omitempty" yaml:"max_cost_usd,omitempty"`
}

// Suite is the top-level evaluation suite configuration.
type Suite struct {
	Name        string            `json:"name" yaml:"name"`
	Description string            `json:"description,omitempty" yaml:"description,omitempty"`
	Target      TargetConfig      `json:"target" yaml:"target"`
	Judge       *JudgeConfig      `json:"judge,omitempty" yaml:"judge,omitempty"`
	Rubric      *eval.Rubric      `json:"rubric,omitempty" yaml:"rubric,omitempty"`
	RubricFile  string            `json:"rubric_file,omitempty" yaml:"rubric_file,omitempty"`
	Cases       []eval.Case       `json:"cases" yaml:"cases"`
	CasesFile   string            `json:"cases_file,omitempty" yaml:"cases_file,omitempty"`
	Thresholds  Thresholds        `json:"thresholds,omitempty" yaml:"thresholds,omitempty"`
	Concurrency int               `json:"concurrency,omitempty" yaml:"concurrency,omitempty"`
	Retries     int               `json:"retries,omitempty" yaml:"retries,omitempty"`
	FailFast    bool              `json:"fail_fast_scorers,omitempty" yaml:"fail_fast_scorers,omitempty"`
	Metadata    map[string]any    `json:"metadata,omitempty" yaml:"metadata,omitempty"`
}

// JudgeConfig configures the LLM-as-judge.
type JudgeConfig struct {
	Provider string `json:"provider" yaml:"provider"`
	Enabled  bool   `json:"enabled,omitempty" yaml:"enabled,omitempty"`
	Batch    bool   `json:"batch,omitempty" yaml:"batch,omitempty"`
}

// Config holds global application configuration.
type Config struct {
	Providers map[string]ProviderConfig `json:"providers" yaml:"providers"`
	StoreDir  string                    `json:"store_dir,omitempty" yaml:"store_dir,omitempty"`
}

// LoadSuite reads a suite from YAML or JSON file.
func LoadSuite(path string) (*Suite, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read suite: %w", err)
	}
	var suite Suite
	if err := yaml.Unmarshal(data, &suite); err != nil {
		return nil, fmt.Errorf("parse suite: %w", err)
	}
	suiteDir := filepath.Dir(path)
	if suite.RubricFile != "" && !filepath.IsAbs(suite.RubricFile) {
		candidate := filepath.Join(suiteDir, suite.RubricFile)
		if _, err := os.Stat(candidate); err == nil {
			suite.RubricFile = candidate
		}
	}
	if suite.CasesFile != "" && !filepath.IsAbs(suite.CasesFile) {
		suite.CasesFile = filepath.Join(suiteDir, suite.CasesFile)
	}
	if err := suite.Validate(path); err != nil {
		return nil, err
	}
	return &suite, nil
}

// Validate checks suite configuration.
func (s *Suite) Validate(suitePath string) error {
	if s.Name == "" {
		return fmt.Errorf("suite name is required")
	}
	if s.Target.Type == "" {
		s.Target.Type = "mock"
	}
	if len(s.Cases) == 0 && s.CasesFile != "" {
		cases, err := LoadCases(s.CasesFile)
		if err != nil {
			return err
		}
		s.Cases = cases
	}
	if len(s.Cases) == 0 {
		return fmt.Errorf("suite must have at least one case")
	}
	if s.Rubric == nil && s.RubricFile != "" {
		rubric, err := LoadRubric(s.RubricFile)
		if err != nil {
			return fmt.Errorf("rubric: %w", err)
		}
		s.Rubric = rubric
	}
	if s.Rubric == nil && s.Judge != nil && s.Judge.Enabled {
		defaultR := eval.DefaultRubric()
		s.Rubric = &defaultR
	}
	if s.Rubric != nil {
		if err := s.Rubric.Validate(); err != nil {
			return fmt.Errorf("rubric: %w", err)
		}
	}
	for i, c := range s.Cases {
		if c.ID == "" {
			return fmt.Errorf("case[%d]: id is required", i)
		}
		if c.Mode == "" {
			s.Cases[i].Mode = eval.ModeSingleTurn
		}
	}
	if s.Concurrency <= 0 {
		s.Concurrency = runtime.NumCPU()
	}
	if s.Concurrency > 64 {
		s.Concurrency = 64
	}
	return nil
}

// LoadCases loads cases from a file.
func LoadCases(path string) ([]eval.Case, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cases []eval.Case
	if err := yaml.Unmarshal(data, &cases); err != nil {
		var wrapper struct {
			Cases []eval.Case `yaml:"cases"`
		}
		if err2 := yaml.Unmarshal(data, &wrapper); err2 != nil {
			return nil, fmt.Errorf("parse cases: %w", err)
		}
		cases = wrapper.Cases
	}
	return cases, nil
}

// LoadRubric loads a rubric from YAML.
func LoadRubric(path string) (*eval.Rubric, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var rubric eval.Rubric
	if err := yaml.Unmarshal(data, &rubric); err != nil {
		return nil, fmt.Errorf("parse rubric: %w", err)
	}
	if err := rubric.Validate(); err != nil {
		return nil, err
	}
	return &rubric, nil
}

// LoadConfig loads global config from file or returns defaults.
func LoadConfig(path string) (*Config, error) {
	cfg := &Config{
		Providers: map[string]ProviderConfig{
			"mock": {Name: "mock", Type: "mock", Model: "mock-v1"},
		},
		StoreDir: ".eval/results",
	}
	if path == "" {
		return cfg, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, err
	}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	resolveEnv(cfg)
	return cfg, nil
}

func resolveEnv(cfg *Config) {
	for name, p := range cfg.Providers {
		if p.APIKey != "" && len(p.APIKey) > 4 && p.APIKey[:4] == "env:" {
			key := os.Getenv(p.APIKey[4:])
			p.APIKey = key
			cfg.Providers[name] = p
		}
	}
}

// ResolveProviderAPIKey reads API key from env var name.
func ResolveProviderAPIKey(envVar string) string {
	if envVar == "" {
		return ""
	}
	return os.Getenv(envVar)
}
