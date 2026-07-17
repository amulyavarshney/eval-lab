package generate

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/langfuse"
	"github.com/amulyavarshney/LLM_Evaluation_Go/pkg/eval"
	"gopkg.in/yaml.v3"
)

// Options configures case generation.
type Options struct {
	TraceID    string
	FixturePath string
	OutPath    string
	Format     string // yaml, json
}

// FromTrace generates an eval case from a Langfuse trace ID.
func FromTrace(ctx context.Context, opts Options) (*eval.Case, error) {
	var trace *langfuse.Trace
	var observations []langfuse.Observation
	var err error

	if opts.FixturePath != "" {
		trace, observations, err = langfuse.LoadFixtureTrace(opts.FixturePath)
	} else {
		client := langfuse.NewClient()
		trace, observations, err = client.FetchTrace(ctx, opts.TraceID)
	}
	if err != nil {
		return nil, err
	}
	if trace == nil {
		return nil, fmt.Errorf("trace not found: %s", opts.TraceID)
	}
	return traceToCase(trace, observations, opts.TraceID), nil
}

// FromTracesFile generates cases from a file of trace IDs.
func FromTracesFile(ctx context.Context, filePath, outDir, format string) ([]*eval.Case, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	var ids []string
	trimmed := strings.TrimSpace(string(data))
	if strings.HasPrefix(trimmed, "[") {
		if err := json.Unmarshal(data, &ids); err != nil {
			return nil, err
		}
	} else {
		for _, line := range strings.Split(trimmed, "\n") {
			line = strings.TrimSpace(line)
			if line != "" && !strings.HasPrefix(line, "#") {
				ids = append(ids, line)
			}
		}
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}
	var cases []*eval.Case
	for _, id := range ids {
		c, err := FromTrace(ctx, Options{TraceID: id})
		if err != nil {
			return nil, fmt.Errorf("trace %s: %w", id, err)
		}
		cases = append(cases, c)
		ext := ".yaml"
		if format == "json" {
			ext = ".json"
		}
		outPath := filepath.Join(outDir, c.ID+ext)
		if err := WriteCase(c, outPath, format); err != nil {
			return nil, err
		}
	}
	return cases, nil
}

func traceToCase(trace *langfuse.Trace, observations []langfuse.Observation, traceID string) *eval.Case {
	id := traceID
	if len(id) > 12 {
		id = "trace-" + id[:8]
	}
	mode := eval.ModeSingleTurn
	var turns []eval.UserTurn
	var trajTurns []eval.Turn

	inputStr := anyToString(trace.Input)
	if len(observations) >= 2 {
		mode = eval.ModeMultiTurn
		for _, obs := range observations {
			if obs.Type == "GENERATION" {
				inStr := anyToString(obs.Input)
				outStr := anyToString(obs.Output)
				if inStr != "" {
					turns = append(turns, eval.UserTurn{Message: inStr})
					trajTurns = append(trajTurns,
						eval.Turn{Role: "user", Content: inStr},
						eval.Turn{Role: "assistant", Content: outStr},
					)
				}
			}
		}
	}

	c := &eval.Case{
		ID:    id,
		Mode:  mode,
		Input: inputStr,
		Turns: turns,
		Metadata: map[string]any{
			"source_trace_id": traceID,
			"trace_name":      trace.Name,
			"session_id":      trace.SessionID,
		},
	}
	if len(trajTurns) > 0 {
		c.Expected = &eval.Expectation{
			Trajectory: &eval.Trajectory{Turns: trajTurns},
		}
	}
	return c
}

func anyToString(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	b, _ := json.Marshal(v)
	return string(b)
}

// WriteCase writes a case to file.
func WriteCase(c *eval.Case, path, format string) error {
	var data []byte
	var err error
	if format == "json" {
		data, err = json.MarshalIndent(c, "", "  ")
	} else {
		data, err = yaml.Marshal(c)
	}
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// ImportDataset converts Langfuse dataset items to local cases.
func ImportDataset(ctx context.Context, datasetName, outPath string) ([]eval.Case, error) {
	client := langfuse.NewClient()
	items, err := client.FetchDatasetItems(ctx, datasetName)
	if err != nil {
		return nil, err
	}
	var cases []eval.Case
	for i, item := range items {
		c := eval.Case{
			ID:    fmt.Sprintf("dataset-%s-%d", datasetName, i+1),
			Mode:  eval.ModeSingleTurn,
			Input: item.Input,
			Metadata: map[string]any{
				"dataset":         datasetName,
				"dataset_item_id": item.ID,
			},
		}
		if item.Expected != nil {
			c.Expected = &eval.Expectation{Output: item.Expected}
		}
		cases = append(cases, c)
	}
	wrapper := struct {
		Cases []eval.Case `json:"cases" yaml:"cases"`
	}{Cases: cases}
	data, err := yaml.Marshal(wrapper)
	if err != nil {
		return nil, err
	}
	if outPath != "" {
		if err := os.WriteFile(outPath, data, 0o644); err != nil {
			return nil, err
		}
	}
	return cases, nil
}
