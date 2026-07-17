package prompt

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/amulyavarshney/LLM_Evaluation_Go/pkg/eval"
)

// BuildJudgePrompt constructs the LLM-as-judge evaluation prompt.
func BuildJudgePrompt(rubric eval.Rubric, c eval.Case, traj *eval.Trajectory, output string) string {
	var b strings.Builder
	b.WriteString("Evaluate the following AI assistant response.\n\n")
	b.WriteString("## Case\n")
	b.WriteString(fmt.Sprintf("ID: %s\nMode: %s\n", c.ID, c.Mode))
	if c.Input != nil {
		inB, _ := json.Marshal(c.Input)
		b.WriteString(fmt.Sprintf("Input: %s\n", string(inB)))
	}
	b.WriteString("\n## Response\n")
	b.WriteString(output)
	b.WriteString("\n")
	if traj != nil && len(traj.Turns) > 0 {
		trajB, _ := json.Marshal(traj)
		b.WriteString("\n## Trajectory\n")
		b.WriteString(string(trajB))
		b.WriteString("\n")
	}
	if c.Expected != nil && c.Expected.Output != nil {
		expB, _ := json.Marshal(c.Expected.Output)
		b.WriteString("\n## Expected Output\n")
		b.WriteString(string(expB))
		b.WriteString("\n")
	}
	b.WriteString("\n## Rubric Dimensions\n")
	for _, d := range rubric.Dimensions {
		scale := d.Scale
		if scale == 0 {
			scale = 5
		}
		b.WriteString(fmt.Sprintf("- %s (weight=%.2f, min=%.1f, scale=1-%d): %s\n",
			d.Name, d.Weight, d.MinScore, scale, d.Description))
	}
	b.WriteString("\nRespond with JSON:\n")
	b.WriteString(`{"dimensions":[{"name":"<dim>","score":<1-5>,"rationale":"..."}],"overall":<float>}`)
	b.WriteString("\n")
	return b.String()
}
