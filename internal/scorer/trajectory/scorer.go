package trajectory

import (
	"fmt"

	"github.com/amulyavarshney/LLM_Evaluation_Go/pkg/eval"
)

// Score evaluates trajectory match against expectations.
func Score(actual *eval.Trajectory, exp *eval.Expectation) []eval.ScorerResult {
	if exp == nil || exp.Trajectory == nil {
		return nil
	}
	mode := exp.TrajectoryMatchMode
	if mode == "" {
		mode = eval.MatchStrict
	}
	passed, msg := eval.Match(actual, exp.Trajectory, mode)
	return []eval.ScorerResult{{
		Name:    "trajectory_match",
		Passed:  passed,
		Score:   boolScore(passed),
		Message: fmt.Sprintf("%s: %s", mode, msg),
		Details: map[string]any{"mode": mode},
	}}
}

// ScoreConversation evaluates multi-turn conversation quality heuristics.
func ScoreConversation(traj *eval.Trajectory) []eval.ScorerResult {
	var results []eval.ScorerResult
	if traj == nil {
		return results
	}
	loop := traj.DetectLoop(3)
	results = append(results, eval.ScorerResult{
		Name: "no_loop", Passed: !loop, Score: boolScore(!loop),
		Message: fmt.Sprintf("loop detected: %v", loop),
	})
	userTurns, asstTurns := 0, 0
	for _, t := range traj.Turns {
		switch t.Role {
		case "user":
			userTurns++
		case "assistant":
			asstTurns++
		}
	}
	balanced := userTurns > 0 && asstTurns > 0 && asstTurns >= userTurns
	results = append(results, eval.ScorerResult{
		Name: "conversation_balance", Passed: balanced, Score: boolScore(balanced),
		Message: fmt.Sprintf("user=%d assistant=%d", userTurns, asstTurns),
	})
	return results
}

func boolScore(passed bool) float64 {
	if passed {
		return 1.0
	}
	return 0.0
}
