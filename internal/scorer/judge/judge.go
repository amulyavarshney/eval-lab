package judge

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/prompt"
	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/provider"
	"github.com/amulyavarshney/LLM_Evaluation_Go/pkg/eval"
)

// Judge performs weighted multi-dimensional LLM-as-judge scoring.
type Judge struct {
	provider provider.Provider
	rubric   eval.Rubric
	cache    *Cache
}

// Cache stores judge responses keyed by content hash.
type Cache struct {
	mu   sync.RWMutex
	data map[string]*eval.JudgeResult
}

// NewCache creates an empty judge cache.
func NewCache() *Cache {
	return &Cache{data: make(map[string]*eval.JudgeResult)}
}

func (c *Cache) Get(key string) (*eval.JudgeResult, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.data[key]
	return v, ok
}

func (c *Cache) Set(key string, result *eval.JudgeResult) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = result
}

// New creates a judge with provider and rubric.
func New(p provider.Provider, rubric eval.Rubric, cache *Cache) *Judge {
	if cache == nil {
		cache = NewCache()
	}
	return &Judge{provider: p, rubric: rubric, cache: cache}
}

// Score evaluates a trajectory with the LLM judge.
func (j *Judge) Score(ctx context.Context, c eval.Case, traj *eval.Trajectory, output string) (*eval.JudgeResult, error) {
	cacheKey := j.cacheKey(c, traj, output)
	if cached, ok := j.cache.Get(cacheKey); ok {
		return cached, nil
	}
	promptText := prompt.BuildJudgePrompt(j.rubric, c, traj, output)
	resp, err := j.provider.Complete(ctx, provider.CompletionRequest{
		Messages: []provider.Message{
			{Role: "system", Content: "You are an expert LLM evaluator. Respond only with valid JSON."},
			{Role: "user", Content: promptText},
		},
		Temperature: 0,
		JSONMode:    true,
	})
	if err != nil {
		return nil, err
	}
	result, err := parseJudgeResponse(resp.Content, j.rubric)
	if err != nil {
		return nil, err
	}
	result.Model = resp.Model
	j.cache.Set(cacheKey, result)
	return result, nil
}

func (j *Judge) cacheKey(c eval.Case, traj *eval.Trajectory, output string) string {
	h := sha256.New()
	h.Write([]byte(c.ID))
	h.Write([]byte(output))
	if traj != nil {
		b, _ := json.Marshal(traj)
		h.Write(b)
	}
	rubB, _ := json.Marshal(j.rubric)
	h.Write(rubB)
	return hex.EncodeToString(h.Sum(nil))
}

func parseJudgeResponse(content string, rubric eval.Rubric) (*eval.JudgeResult, error) {
	content = strings.TrimSpace(content)
	// Extract JSON if wrapped in markdown
	if idx := strings.Index(content, "{"); idx >= 0 {
		if end := strings.LastIndex(content, "}"); end > idx {
			content = content[idx : end+1]
		}
	}
	var raw struct {
		Dimensions []eval.DimensionScore `json:"dimensions"`
		Overall    float64               `json:"overall"`
	}
	if err := json.Unmarshal([]byte(content), &raw); err != nil {
		return nil, fmt.Errorf("parse judge JSON: %w", err)
	}
	for i := range raw.Dimensions {
		dim := &raw.Dimensions[i]
		for _, rd := range rubric.Dimensions {
			if rd.Name == dim.Name {
				dim.Passed = rd.MinScore == 0 || dim.Score >= rd.MinScore
				break
			}
		}
	}
	overall := raw.Overall
	if overall == 0 {
		overall = rubric.AggregateScore(raw.Dimensions)
	}
	passed := rubric.CheckMinScores(raw.Dimensions)
	return &eval.JudgeResult{
		Dimensions: raw.Dimensions,
		Overall:    overall,
		Passed:     passed,
	}, nil
}
