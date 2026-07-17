package report

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"strings"
	"time"

	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/perf"
	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/store"
	"github.com/amulyavarshney/LLM_Evaluation_Go/pkg/eval"
)

// Format renders a run result in the given format.
func Format(result *eval.RunResult, format string, compare *store.CompareResult) ([]byte, error) {
	switch format {
	case "json":
		return json.MarshalIndent(result, "", "  ")
	case "md", "markdown":
		return []byte(ToMarkdown(result, compare)), nil
	case "junit":
		return ToJUnit(result)
	default:
		return nil, fmt.Errorf("unknown format: %s", format)
	}
}

// ToMarkdown generates a markdown report.
func ToMarkdown(result *eval.RunResult, compare *store.CompareResult) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("# Evaluation Report: %s\n\n", result.SuiteName))
	b.WriteString(fmt.Sprintf("**Run ID:** %s  \n", result.ID))
	b.WriteString(fmt.Sprintf("**Status:** %s  \n", passFail(result.Passed)))
	b.WriteString(fmt.Sprintf("**Cases:** %d passed / %d total  \n", result.PassedCases, result.TotalCases))
	b.WriteString(fmt.Sprintf("**Duration:** %s  \n\n", result.Duration.Round(time.Millisecond)))

	if compare != nil {
		b.WriteString("## Comparison\n\n")
		b.WriteString(fmt.Sprintf("- Pass rate delta: %+.2f\n", compare.PassRateDelta))
		b.WriteString(fmt.Sprintf("- Score delta: %+.2f\n", compare.ScoreDelta))
		b.WriteString(fmt.Sprintf("- Latency delta: %+dms\n\n", compare.LatencyDelta))
	}

	b.WriteString("## Cases\n\n")
	b.WriteString("| Case | Mode | Status | Latency | Judge Score |\n")
	b.WriteString("|------|------|--------|---------|-------------|\n")
	for _, c := range result.Cases {
		score := "-"
		if c.Judge != nil {
			score = fmt.Sprintf("%.2f", c.Judge.Overall)
		}
		b.WriteString(fmt.Sprintf("| %s | %s | %s | %dms | %s |\n",
			c.CaseID, c.Mode, passFail(c.Passed), c.Metrics.LatencyMs, score))
	}

	b.WriteString("\n## Performance Insights\n\n")
	for _, c := range result.Cases {
		if c.Trajectory == nil {
			continue
		}
		bd := perf.Analyze(c.Trajectory)
		recs := perf.Recommend(bd, nil)
		if len(recs) > 0 {
			b.WriteString(fmt.Sprintf("### %s\n", c.CaseID))
			b.WriteString(perf.FormatReport(bd, recs))
		}
	}
	return b.String()
}

func passFail(passed bool) string {
	if passed {
		return "PASS"
	}
	return "FAIL"
}

// JUnitTestSuite is XML structure for CI.
type JUnitTestSuite struct {
	XMLName  xml.Name       `xml:"testsuite"`
	Name     string         `xml:"name,attr"`
	Tests    int            `xml:"tests,attr"`
	Failures int            `xml:"failures,attr"`
	Time     float64        `xml:"time,attr"`
	Cases    []JUnitTestCase `xml:"testcase"`
}

// JUnitTestCase is a single test case in JUnit format.
type JUnitTestCase struct {
	Name      string `xml:"name,attr"`
	Classname string `xml:"classname,attr"`
	Time      float64 `xml:"time,attr"`
	Failure   *JUnitFailure `xml:"failure,omitempty"`
}

// JUnitFailure holds failure details.
type JUnitFailure struct {
	Message string `xml:"message,attr"`
	Text    string `xml:",chardata"`
}

// ToJUnit generates JUnit XML.
func ToJUnit(result *eval.RunResult) ([]byte, error) {
	suite := JUnitTestSuite{
		Name:     result.SuiteName,
		Tests:    result.TotalCases,
		Failures: result.FailedCases,
		Time:     result.Duration.Seconds(),
	}
	for _, c := range result.Cases {
		tc := JUnitTestCase{
			Name:      c.CaseID,
			Classname: result.SuiteName,
			Time:      c.Duration.Seconds(),
		}
		if !c.Passed {
			msg := c.Error
			if msg == "" {
				for _, s := range c.Scorers {
					if !s.Passed {
						msg = s.Message
						break
					}
				}
			}
			tc.Failure = &JUnitFailure{Message: "evaluation failed", Text: msg}
		}
		suite.Cases = append(suite.Cases, tc)
	}
	return xml.MarshalIndent(suite, "", "  ")
}
