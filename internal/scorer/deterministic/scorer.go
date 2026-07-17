package deterministic

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/amulyavarshney/LLM_Evaluation_Go/pkg/eval"
)

// Score runs deterministic assertions against output.
func Score(output string, exp *eval.Expectation) []eval.ScorerResult {
	if exp == nil {
		return nil
	}
	var results []eval.ScorerResult
	if exp.Equals != "" {
		passed := output == exp.Equals
		results = append(results, eval.ScorerResult{
			Name: "equals", Passed: passed, Score: boolScore(passed),
			Message: fmt.Sprintf("expected %q, got %q", exp.Equals, output),
		})
	}
	for _, sub := range exp.Contains {
		passed := strings.Contains(output, sub)
		results = append(results, eval.ScorerResult{
			Name: "contains", Passed: passed, Score: boolScore(passed),
			Message: fmt.Sprintf("contains %q: %v", sub, passed),
		})
	}
	if exp.Regex != "" {
		re, err := regexp.Compile(exp.Regex)
		passed := err == nil && re.MatchString(output)
		msg := fmt.Sprintf("regex %q match: %v", exp.Regex, passed)
		if err != nil {
			msg = err.Error()
		}
		results = append(results, eval.ScorerResult{
			Name: "regex", Passed: passed, Score: boolScore(passed), Message: msg,
		})
	}
	if exp.JSONSchema != "" {
		passed, msg := validateJSON(output)
		results = append(results, eval.ScorerResult{
			Name: "json_schema", Passed: passed, Score: boolScore(passed), Message: msg,
		})
	}
	if exp.MaxLatencyMs > 0 {
		// latency checked separately by runner with metrics
	}
	return results
}

func boolScore(passed bool) float64 {
	if passed {
		return 1.0
	}
	return 0.0
}

func validateJSON(output string) (bool, string) {
	var v any
	if err := json.Unmarshal([]byte(output), &v); err != nil {
		return false, "invalid JSON: " + err.Error()
	}
	return true, "valid JSON"
}

// AllPassed returns true if all scorer results passed.
func AllPassed(results []eval.ScorerResult) bool {
	for _, r := range results {
		if !r.Passed {
			return false
		}
	}
	return true
}
