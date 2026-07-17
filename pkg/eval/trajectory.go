package eval

import (
	"sort"
	"strconv"
)

// TrajectoryMatchMode constants.
const (
	MatchStrict    = "strict"
	MatchUnordered = "unordered"
	MatchSubset    = "subset"
	MatchSuperset  = "superset"
)

// TotalLatencyMs sums per-turn latency.
func (t *Trajectory) TotalLatencyMs() int64 {
	if t == nil {
		return 0
	}
	var total int64
	for _, turn := range t.Turns {
		total += turn.LatencyMs
		for _, tc := range turn.ToolCalls {
			total += tc.LatencyMs
		}
	}
	return total
}

// TotalCostUSD sums per-turn cost.
func (t *Trajectory) TotalCostUSD() float64 {
	if t == nil {
		return 0
	}
	var total float64
	for _, turn := range t.Turns {
		total += turn.CostUSD
	}
	return total
}

// TotalTokens returns input and output token counts.
func (t *Trajectory) TotalTokens() (in, out int) {
	if t == nil {
		return 0, 0
	}
	for _, turn := range t.Turns {
		in += turn.TokensIn
		out += turn.TokensOut
	}
	return in, out
}

// ToolNames extracts tool call names from trajectory.
func (t *Trajectory) ToolNames() []string {
	if t == nil {
		return nil
	}
	var names []string
	for _, turn := range t.Turns {
		for _, tc := range turn.ToolCalls {
			names = append(names, tc.Name)
		}
	}
	return names
}

// AgentSequence returns ordered agent IDs from assistant turns.
func (t *Trajectory) AgentSequence() []string {
	if t == nil {
		return nil
	}
	var agents []string
	for _, turn := range t.Turns {
		if turn.Role == "assistant" && turn.AgentID != "" {
			agents = append(agents, turn.AgentID)
		}
	}
	return agents
}

// FinalOutput returns the last assistant message content.
func (t *Trajectory) FinalOutput() string {
	if t == nil {
		return ""
	}
	for i := len(t.Turns) - 1; i >= 0; i-- {
		if t.Turns[i].Role == "assistant" {
			return t.Turns[i].Content
		}
	}
	return ""
}

// Match compares actual trajectory against expected using the given mode.
func Match(actual, expected *Trajectory, mode string) (bool, string) {
	if expected == nil || len(expected.Turns) == 0 {
		return true, "no expected trajectory"
	}
	if actual == nil {
		return false, "actual trajectory is nil"
	}
	if mode == "" {
		mode = MatchStrict
	}
	switch mode {
	case MatchStrict:
		return matchStrict(actual, expected)
	case MatchUnordered:
		return matchUnordered(actual, expected)
	case MatchSubset:
		return matchSubset(actual, expected)
	case MatchSuperset:
		return matchSuperset(actual, expected)
	default:
		return false, "unknown match mode: " + mode
	}
}

func matchStrict(actual, expected *Trajectory) (bool, string) {
	if len(actual.Turns) != len(expected.Turns) {
		return false, "turn count mismatch"
	}
	for i, exp := range expected.Turns {
		act := actual.Turns[i]
		if act.Role != exp.Role {
			return false, "role mismatch at turn " + itoa(i)
		}
		if exp.AgentID != "" && act.AgentID != exp.AgentID {
			return false, "agent mismatch at turn " + itoa(i)
		}
		if len(exp.ToolCalls) > 0 {
			if !toolCallsEqual(act.ToolCalls, exp.ToolCalls) {
				return false, "tool calls mismatch at turn " + itoa(i)
			}
		}
	}
	return true, "strict match"
}

func matchUnordered(actual, expected *Trajectory) (bool, string) {
	expTools := sortedToolNames(expected)
	actTools := sortedToolNames(actual)
	if !equalStringSlices(expTools, actTools) {
		return false, "tool names mismatch (unordered)"
	}
	expAgents := sortedAgents(expected)
	actAgents := sortedAgents(actual)
	if !equalStringSlices(expAgents, actAgents) {
		return false, "agent sequence mismatch (unordered)"
	}
	return true, "unordered match"
}

func matchSubset(actual, expected *Trajectory) (bool, string) {
	expTools := toolNameSet(expected)
	actTools := toolNameSet(actual)
	for name := range expTools {
		if !actTools[name] {
			return false, "missing expected tool: " + name
		}
	}
	return true, "subset match"
}

func matchSuperset(actual, expected *Trajectory) (bool, string) {
	expTools := toolNameSet(expected)
	actTools := toolNameSet(actual)
	for name := range actTools {
		if !expTools[name] {
			return false, "unexpected tool: " + name
		}
	}
	return true, "superset match"
}

func sortedToolNames(t *Trajectory) []string {
	names := t.ToolNames()
	sort.Strings(names)
	return names
}

func sortedAgents(t *Trajectory) []string {
	agents := t.AgentSequence()
	sort.Strings(agents)
	return agents
}

func toolNameSet(t *Trajectory) map[string]bool {
	set := make(map[string]bool)
	for _, name := range t.ToolNames() {
		set[name] = true
	}
	return set
}

func toolCallsEqual(a, b []ToolCall) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Name != b[i].Name {
			return false
		}
	}
	return true
}

func equalStringSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func itoa(i int) string {
	return strconv.Itoa(i)
}

// DetectLoop checks for repeated assistant content patterns.
func (t *Trajectory) DetectLoop(threshold int) bool {
	if t == nil || threshold <= 1 {
		return false
	}
	seen := make(map[string]int)
	for _, turn := range t.Turns {
		if turn.Role != "assistant" {
			continue
		}
		key := turn.Content
		if len(key) > 100 {
			key = key[:100]
		}
		seen[key]++
		if seen[key] >= threshold {
			return true
		}
	}
	return false
}
