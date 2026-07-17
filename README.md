# Eval Lab

**Production-ready Go framework for single- and multi-turn LLM / agent evaluation** — trajectory scoring, weighted LLM-as-judge, Langfuse trace-to-test, CLI-first DX, and an embedded dashboard.

**Live demo:** [https://amulyavarshney.github.io/eval-lab/](https://amulyavarshney.github.io/eval-lab/)

> Static demo on GitHub Pages uses sample runs (no backend). For live suite execution, SSE progress, and real providers, run `./eval serve` locally.

## Features

- **Single-turn + multi-turn** evaluation with trajectory capture (messages, tools, agents)
- **HTTP Agent Target** contract — framework-agnostic SUT integration
- **Weighted LLM-as-judge** — correctness, completeness, relevance, voice/tone, hallucination (custom weights + per-dimension floors)
- **Trajectory match modes** — strict, unordered, subset, superset
- **Safety validators** — PII, toxicity heuristics, jailbreak/refusal
- **Performance insights** — latency breakdown, bottleneck reports, baseline comparison
- **Langfuse integration** — generate tests from trace IDs (single + bulk), dataset import
- **Results store** — snapshots, compare/bench, JSON/Markdown/JUnit reports
- **Eval Lab dashboard** — charts, trajectory timeline, SSE live progress, playground, generate, compare

## Quick Start

```bash
go mod download
go test ./...

# Rebuild dashboard (embedded in the binary)
cd web && npm ci && npm run build && cd ..
go build -o eval ./cmd/eval

./eval run -c testdata/suites/single_turn.yaml
./eval run -c testdata/suites/multi_turn.yaml
./eval run --dir testdata/suites/

# Local dashboard + API
./eval serve --addr :8080
# open http://127.0.0.1:8080

# Trace → test case (offline fixture)
./eval generate from-trace --trace-id trace-fixture-001 \
  --fixture testdata/langfuse/trace_fixture.json --out /tmp/case.yaml

./eval rubric validate testdata/rubrics/default.yaml
./eval compare --baseline run-xxx --candidate run-yyy
./eval run -c testdata/suites/single_turn.yaml --json
```

## Live demo & GitHub Pages

The UI is published at **https://amulyavarshney.github.io/eval-lab/** from the portfolio site (`amulyavarshney/eval-lab`).

Rebuild and refresh the Pages deploy from this repo:

```bash
cd web && npm ci && npm run build:pages
# writes ../eval-lab (parent portfolio repo)
# commit + push the parent amulyavarshney repo to publish
```

| Mode | URL | Backend |
|------|-----|---------|
| Public demo | https://amulyavarshney.github.io/eval-lab/ | Static sample data |
| Local full stack | http://127.0.0.1:8080 | `eval serve` API |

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
  min_overall_score: 3.5
  max_p95_ms: 5000
cases:
  - id: example
    mode: single_turn
    input: "Hello"
    expected:
      contains: ["help"]
```

## Agent Target Contract

- `POST /v1/eval/turn` — conversation state + user message → assistant response + trajectory
- `POST /v1/eval/session` (optional) — full multi-turn script → trajectory

## Dashboard (Eval Lab)

| View | Capabilities |
|------|----------------|
| **Runs** | Suite launcher with **SSE live progress** (local) / simulated progress (Pages demo) |
| **Run detail** | Charts, trajectory timeline, recommendations, Markdown/JUnit export |
| **Playground** | Single-turn and multi-turn trials |
| **Generate** | Langfuse trace → case (single + bulk) |
| **Compare** | Baseline vs candidate pass-rate / score / latency diffs |

```bash
# Dev UI against a running API
./eval serve --addr :8080   # terminal 1
cd web && npm run dev       # terminal 2 → http://127.0.0.1:5173

make build                  # npm build + go build
make pages                  # build static demo into ../eval-lab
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
internal/server/dist/     Built SPA assets (embedded)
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
