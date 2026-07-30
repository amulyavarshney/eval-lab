# Eval Lab

[![Live Demo](https://img.shields.io/badge/demo-live-3DDC97?style=for-the-badge&logo=githubpages&logoColor=white)](https://amulyavarshney.github.io/eval-lab/)

**Production-ready Go framework for single- and multi-turn LLM / agent evaluation** — trajectory scoring, weighted LLM-as-judge, Langfuse trace-to-test, CLI-first DX, and an embedded **Eval Lab** dashboard.

> **Static demo** on GitHub Pages uses sample runs (no backend). For live suite execution, SSE progress, and real providers, run `./eval serve` locally.

**Repository:** [github.com/amulyavarshney/eval-lab](https://github.com/amulyavarshney/eval-lab)

---

## Architecture

```mermaid
flowchart TB
  subgraph CLI["CLI · eval"]
    run[run / bench]
    gen[generate / import]
    judge[judge / compare]
    serve[serve]
  end

  subgraph Core["Go core"]
    runner[Runner]
    target[Agent Target]
    scorers[Scorers + Judge]
    store[(Results Store)]
    perf[Perf Insights]
  end

  subgraph UI["Eval Lab dashboard"]
    spa[React SPA]
    api[REST + SSE]
  end

  subgraph External["Integrations"]
    lf[Langfuse / lftrace]
    llm[OpenAI · Anthropic · Gemini]
  end

  run --> runner
  bench --> runner
  serve --> api
  api --> runner
  runner --> target
  runner --> scorers
  runner --> store
  runner --> perf
  gen --> lf
  scorers --> llm
  spa --> api
  spa -.->|go:embed| serve
```

---

## Evaluation flows

### Single-turn

```mermaid
sequenceDiagram
  autonumber
  actor User
  participant Suite as Suite YAML
  participant Runner
  participant Target as Agent Target
  participant Judge as LLM Judge
  participant Store

  User->>Suite: eval run -c single_turn.yaml
  Suite->>Runner: load cases + rubric
  loop each case
    Runner->>Target: POST /v1/eval/turn
    Target-->>Runner: output + trajectory
    Runner->>Judge: score dimensions
    Judge-->>Runner: weighted overall
    Runner->>Runner: deterministic scorers + safety
  end
  Runner->>Store: persist RunResult
  Runner-->>User: pass/fail + thresholds
```

### Multi-turn / trajectory

```mermaid
sequenceDiagram
  autonumber
  participant Runner
  participant Target as Agent Target
  participant Traj as Trajectory matcher
  participant Judge

  Runner->>Target: POST /v1/eval/session
  Note over Target: user → assistant → tool → assistant …
  Target-->>Runner: full trajectory
  Runner->>Traj: strict | unordered | subset | superset
  Traj-->>Runner: match result
  Runner->>Judge: score coherence + hallucination
  Judge-->>Runner: dimension scores
```

### Judge dimensions

```mermaid
mindmap
  root((LLM Judge))
    Correctness
      factual accuracy
      tool grounding
    Completeness
      answers the ask
      follow-ups handled
    Relevance
      on-topic
      no drift
    Voice / Tone
      brand-safe
      helpful style
    Hallucination
      ungrounded claims
      invented tools
```

Weights and per-dimension floors are defined in `testdata/rubrics/default.yaml`.

---

## Quick start

```bash
git clone https://github.com/amulyavarshney/eval-lab.git
cd eval-lab

go mod download
go test ./...

# Rebuild embedded dashboard + CLI
make build

./eval run -c testdata/suites/single_turn.yaml
./eval run -c testdata/suites/multi_turn.yaml
./eval run --dir testdata/suites/

# Local dashboard + API
./eval serve --addr :8080
# → http://127.0.0.1:8080
```

### Dev UI against a running API

```bash
./eval serve --addr :8080   # terminal 1
cd web && npm run dev       # terminal 2 → http://127.0.0.1:5173
```

---

## CLI reference

| Command | Purpose |
|---------|---------|
| `eval run -c suite.yaml` | Run evaluation suite |
| `eval run --dir suites/` | Run multiple suites |
| `eval bench -c suite.yaml` | Run + compare to baseline |
| `eval compare --baseline A --candidate B` | Diff two runs |
| `eval generate from-trace --trace-id ID` | Langfuse trace → test case |
| `eval generate from-traces -f ids.txt` | Bulk trace → cases |
| `eval import langfuse --dataset-name N` | Dataset → local YAML |
| `eval judge -c case.yaml --rubric r.yaml` | Score one case |
| `eval report RUN --format md\|junit\|json` | Re-render report |
| `eval serve --addr :8080` | Dashboard + playground API |
| `eval providers` | List configured providers |
| `eval rubric validate FILE` | Validate rubric weights |

---

## Eval Lab dashboard

| View | Capabilities |
|------|----------------|
| **Runs** | Suite launcher with **SSE live progress** (local) / simulated progress (Pages demo) |
| **Run detail** | Charts, trajectory timeline, recommendations, Markdown/JUnit export |
| **Playground** | Single-turn and multi-turn trials |
| **Generate** | Langfuse trace → case (single + bulk) |
| **Compare** | Baseline vs candidate pass-rate / score / latency diffs |

---

## Configuration

Copy `.env.example` to `.env` for live provider keys:

| Variable | Purpose |
|----------|---------|
| `OPENAI_API_KEY` | OpenAI provider |
| `ANTHROPIC_API_KEY` | Anthropic provider |
| `GEMINI_API_KEY` | Google Gemini |
| `LANGFUSE_PUBLIC_KEY` | Langfuse trace import |
| `LANGFUSE_SECRET_KEY` | Langfuse trace import |

### Suite format

```yaml
name: my-suite
target:
  type: mock          # mock | http | llm
  base_url: http://localhost:9000
  provider: openai
judge:
  enabled: true
  provider: mock
rubric_file: testdata/rubrics/default.yaml
thresholds:
  min_pass_rate: 1.0
  min_overall_score: 3.5
  max_p95_ms: 5000
  max_cost_usd: 0.05
cases:
  - id: example
    mode: single_turn
    input: "Hello"
    expected:
      contains: ["help"]
```

### Agent target contract

- `POST /v1/eval/turn` — conversation state + user message → assistant response + trajectory
- `POST /v1/eval/session` (optional) — full multi-turn script → trajectory

---

## GitHub Pages (this repo)

The static demo is deployed from **this repository** via GitHub Actions — not the portfolio site.

| Mode | URL | Backend |
|------|-----|---------|
| Public demo | [amulyavarshney.github.io/eval-lab/](https://amulyavarshney.github.io/eval-lab/) | Static sample data (`VITE_DEMO=true`) |
| Local full stack | `http://127.0.0.1:8080` | `eval serve` API |

**One-time setup:** In repo **Settings → Pages**, set **Source** to **GitHub Actions**.

**Deploy locally:**

```bash
make pages
# outputs web/dist-pages/ (base path /eval-lab/)
```

**CI:** `.github/workflows/pages.yml` builds with `VITE_PAGES=true VITE_DEMO=true` and publishes `web/dist-pages`.

**Embedded binary assets:** `make web` writes to `internal/server/dist/` for `go:embed`.

---

## Project layout

```
cmd/eval/                 CLI entrypoint
pkg/eval/                 Public types (Case, Trajectory, Rubric, Result)
web/                      React + Vite dashboard source
internal/server/          REST API + SSE + go:embed dist/
internal/server/dist/     Built SPA (commit after npm run build)
testdata/                 Sample suites, rubrics, Langfuse fixtures
.github/workflows/        CI + Pages deploy
```

---

## Production notes

- Default concurrency: `runtime.NumCPU()` (max 64)
- Judge responses cached by content hash (rubric + trajectory + model)
- HTTP API restricts file reads to `testdata/` and `.eval/`; CORS limited to localhost dev origins
- POST bodies capped at 1 MB
- Secrets from environment only — never commit `.env`
- CI runs fully offline with mock target/provider
- Non-zero exit code on threshold breach or case failure

---

## License

MIT — see [LICENSE](LICENSE).
