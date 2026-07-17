# Go LLM Evaluation Framework

Production-ready Go platform for **single-turn and multi-turn / multi-agent evaluation** with trajectory scoring, weighted LLM-as-judge, Langfuse trace-to-test generation, high-throughput parallel runs, CLI-first DX, and an embedded dashboard.

## Features

- **Single-turn + multi-turn** evaluation with trajectory capture (messages, tools, agents)
- **HTTP Agent Target** contract — framework-agnostic SUT integration
- **Weighted LLM-as-judge** — correctness, completeness, relevance, voice/tone, hallucination
- **Trajectory match modes** — strict, unordered, subset, superset
- **Safety validators** — PII, toxicity heuristics, jailbreak/refusal
- **Performance insights** — latency breakdown, bottleneck reports, baseline comparison
- **Langfuse integration** — generate tests from trace IDs, dataset import
- **Results store** — snapshots, compare/bench, JSON/Markdown/JUnit reports
- **Production dashboard (Eval Lab)** — React SPA with charts, trajectory timeline, SSE live progress, playground, generate, and compare

## Quick Start

```bash
# Install dependencies
go mod download

# Run tests (offline, mock providers)
go test ./...

# (Optional) rebuild the dashboard SPA after UI changes
cd web && npm ci && npm run build && cd ..

# Build CLI (embeds web/dist via go:embed)
go build -o eval ./cmd/eval

# Run single-turn mock suite
./eval run -c testdata/suites/single_turn.yaml

# Run multi-turn trajectory suite
./eval run -c testdata/suites/multi_turn.yaml

# Run all suites in directory
./eval run --dir testdata/suites/

# Start production dashboard + API
./eval serve --addr :8080
# open http://127.0.0.1:8080

# Generate test case from Langfuse trace fixture (offline)
./eval generate from-trace --trace-id trace-fixture-001 \
  --fixture testdata/langfuse/trace_fixture.json --out /tmp/case.yaml

# Validate rubric
./eval rubric validate testdata/rubrics/default.yaml

# Compare two runs
./eval compare --baseline run-xxx --candidate run-yyy

# JSON output for automation
./eval run -c testdata/suites/single_turn.yaml --json
```

## Configuration

Copy `.env.example` to `.env` and set provider keys for live evaluation:

| Variable | Purpose |
|----------|---------|
| `OPENAI_API_KEY` | OpenAI provider |
| `ANTHROPIC_API_KEY` | Anthropic provider |
| `GEMINI_API_KEY` | Google Gemini provider |
| `LANGFUSE_PUBLIC_KEY` | Langfuse trace import |
| `LANGFUSE_SECRET_KEY` | Langfuse trace import |

## Suite Format

```yaml
name: my-suite
target:
  type: mock          # mock | http | llm
  base_url: http://localhost:9000  # for http target
  provider: openai     # for llm target
judge:
  enabled: true
  provider: mock
rubric_file: testdata/rubrics/default.yaml
thresholds:
  min_pass_rate: 1.0
  max_p95_ms: 5000
cases:
  - id: my-case
    mode: single_turn   # or multi_turn
    input: "Hello"
    expected:
      contains: ["help"]
      max_latency_ms: 3000
      safety:
        no_pii: true
```

## Agent Target Contract

Your agent exposes:

- `POST /v1/eval/turn` — conversation state + user message → assistant response + trajectory
- `POST /v1/eval/session` (optional) — full multi-turn script → trajectory

## Dashboard (Eval Lab)

Production React SPA embedded in the Go binary (`eval serve`):

| View | Capabilities |
|------|----------------|
| **Runs** | Suite launcher with **SSE live progress**, run list, pass/latency/judge stats |
| **Run detail** | Charts (latency, scores, dimensions, agent/tool), trajectory timeline, recommendations, Markdown/JUnit export |
| **Playground** | Single-turn and multi-turn trials against the mock (or configured) target |
| **Generate** | Langfuse trace → case (single + bulk), offline fixture support, JSON download |
| **Compare** | Baseline vs candidate pass-rate / score / latency diffs |

```bash
# Dev UI against a running API
./eval serve --addr :8080   # terminal 1
cd web && npm run dev       # terminal 2 → http://127.0.0.1:5173 (proxies /api)

# Production embed rebuild
make build                  # npm build + go build
./eval serve --addr :8080
```

## CLI Reference

| Command | Purpose |
|---------|---------|
| `eval run -c suite.yaml` | Run evaluation suite |
| `eval run --dir suites/` | Run multiple suites |
| `eval bench -c suite.yaml` | Run + compare to baseline |
| `eval compare --baseline A --candidate B` | Diff two runs |
| `eval generate from-trace --trace-id ID` | Trace → test case |
| `eval generate from-traces -f ids.txt` | Bulk trace → cases |
| `eval import langfuse --dataset-name N` | Dataset → local YAML |
| `eval judge -c case.yaml --rubric r.yaml` | Score one case |
| `eval report RUN --format md\|junit\|json` | Re-render report |
| `eval serve --addr :8080` | Dashboard + playground |
| `eval providers` | List providers |
| `eval rubric validate FILE` | Validate rubric weights |

## Architecture

```
cmd/eval/                 CLI entrypoint
pkg/eval/                 Public types (Case, Trajectory, Rubric, Result)
web/                      React + Vite dashboard source (Eval Lab)
internal/server/          REST API + SSE + go:embed dist/
internal/server/dist/     Built SPA assets (committed for go build)
testdata/                 Sample suites, rubrics, fixtures
```

## Production Notes

- Default concurrency: `runtime.NumCPU()` (max 64)
- Judge responses cached by content hash (rubric + trajectory + model)
- Secrets from environment only — never commit `.env`
- CI runs fully offline with mock target/provider
- Non-zero exit code on threshold breach or case failure

## License

MIT
