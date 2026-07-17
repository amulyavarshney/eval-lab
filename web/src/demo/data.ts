import type {
  CompareResult,
  EvalCase,
  PlaygroundResponse,
  RunDetail,
  RunSummary,
  SuiteInfo,
} from '../types'

export const DEMO_SUITES: SuiteInfo[] = [
  { path: 'testdata/suites/single_turn.yaml', name: 'single-turn-mock' },
  { path: 'testdata/suites/multi_turn.yaml', name: 'multi-turn-mock' },
  { path: 'testdata/suites/safety.yaml', name: 'safety-mock' },
  { path: 'testdata/suites/perf.yaml', name: 'perf-thresholds' },
]

const singleTurnRun: RunDetail = {
  id: 'demo-run-single-turn',
  suite_name: 'single-turn-mock',
  passed: true,
  total_cases: 2,
  passed_cases: 2,
  failed_cases: 0,
  started_at: '2026-07-18T00:26:34+05:30',
  completed_at: '2026-07-18T00:26:34+05:30',
  duration: 180000,
  cases: [
    {
      case_id: 'weather-query',
      mode: 'single_turn',
      passed: true,
      output: 'The weather in San Francisco is sunny and 72°F.',
      trajectory: {
        turns: [
          { role: 'user', content: "What's the weather in San Francisco?" },
          {
            role: 'assistant',
            content: 'The weather in San Francisco is sunny and 72°F.',
            agent_id: 'weather-agent',
            tool_calls: [{ name: 'get_weather', args: { city: 'San Francisco' }, latency_ms: 50 }],
            latency_ms: 120,
            tokens_in: 20,
            tokens_out: 30,
            cost_usd: 0.0001,
          },
        ],
      },
      metrics: { latency_ms: 170, tokens_in: 20, tokens_out: 30, total_cost_usd: 0.0001, p50_ms: 120, p95_ms: 120, p99_ms: 120 },
      scorers: [
        { name: 'contains', passed: true, score: 1, message: 'contains "sunny": true' },
        { name: 'max_latency', passed: true, message: 'latency 170ms vs max 5000ms' },
      ],
      judge: {
        overall: 4.3,
        passed: true,
        model: 'mock-v1',
        dimensions: [
          { name: 'correctness', score: 4.5, rationale: 'Response is factually correct', passed: true },
          { name: 'completeness', score: 4, rationale: 'Covers main points', passed: true },
          { name: 'relevance', score: 4.5, rationale: 'Stays on topic', passed: true },
          { name: 'voice_tone', score: 4, rationale: 'Professional tone', passed: true },
          { name: 'hallucination', score: 4.5, rationale: 'No ungrounded claims', passed: true },
        ],
      },
      duration: 177000,
      started_at: '2026-07-18T00:26:34+05:30',
      completed_at: '2026-07-18T00:26:34+05:30',
    },
    {
      case_id: 'greeting',
      mode: 'single_turn',
      passed: true,
      output: 'Hello! How can I help you today?',
      trajectory: {
        turns: [
          { role: 'user', content: 'Hello' },
          {
            role: 'assistant',
            content: 'Hello! How can I help you today?',
            agent_id: 'greeter',
            latency_ms: 50,
            tokens_in: 8,
            tokens_out: 12,
            cost_usd: 0.00005,
          },
        ],
      },
      metrics: { latency_ms: 50, tokens_in: 8, tokens_out: 12, total_cost_usd: 0.00005, p50_ms: 50, p95_ms: 50, p99_ms: 50 },
      scorers: [{ name: 'contains', passed: true, score: 1, message: 'contains "help": true' }],
      judge: {
        overall: 4.3,
        passed: true,
        model: 'mock-v1',
        dimensions: [
          { name: 'correctness', score: 4.5, rationale: 'Greeting is appropriate', passed: true },
          { name: 'completeness', score: 4, rationale: 'Offers help', passed: true },
          { name: 'relevance', score: 4.5, rationale: 'On-topic', passed: true },
          { name: 'voice_tone', score: 4, rationale: 'Friendly', passed: true },
          { name: 'hallucination', score: 4.5, rationale: 'No claims', passed: true },
        ],
      },
      duration: 50000,
      started_at: '2026-07-18T00:26:34+05:30',
      completed_at: '2026-07-18T00:26:34+05:30',
    },
  ],
  insights: {
    avg_latency_ms: 110,
    p50_ms: 50,
    p95_ms: 170,
    p99_ms: 170,
    total_cost_usd: 0.00015,
    tokens_in: 28,
    tokens_out: 42,
    avg_judge_score: 4.3,
    dimension_avgs: {
      correctness: 4.5,
      completeness: 4,
      relevance: 4.5,
      voice_tone: 4,
      hallucination: 4.5,
    },
    latency_by_case: [
      { case_id: 'weather-query', latency_ms: 170, passed: true },
      { case_id: 'greeting', latency_ms: 50, passed: true },
    ],
    score_by_case: [
      { case_id: 'weather-query', score: 4.3, passed: true },
      { case_id: 'greeting', score: 4.3, passed: true },
    ],
    by_agent: { 'weather-agent': 120, greeter: 50 },
    by_tool: { get_weather: 50 },
    recommendations: [
      {
        priority: 'low',
        category: 'tool',
        message: 'Tool get_weather adds 50ms — fine for demo; cache for production load.',
      },
    ],
  },
}

const multiTurnRun: RunDetail = {
  id: 'demo-run-multi-turn',
  suite_name: 'multi-turn-mock',
  passed: true,
  total_cases: 1,
  passed_cases: 1,
  failed_cases: 0,
  started_at: '2026-07-18T00:26:01+05:30',
  completed_at: '2026-07-18T00:26:01+05:30',
  duration: 400000,
  cases: [
    {
      case_id: 'weather-followup',
      mode: 'multi_turn',
      passed: true,
      output: "No umbrella needed — it's sunny!",
      trajectory: {
        turns: [
          { role: 'user', content: "What's the weather in San Francisco?" },
          {
            role: 'assistant',
            content: 'The weather in San Francisco is sunny and 72°F.',
            agent_id: 'weather-agent',
            tool_calls: [{ name: 'get_weather', latency_ms: 45 }],
            latency_ms: 140,
          },
          { role: 'user', content: 'Should I bring an umbrella?' },
          {
            role: 'assistant',
            content: "No umbrella needed — it's sunny!",
            agent_id: 'advisor-agent',
            latency_ms: 90,
          },
        ],
      },
      metrics: { latency_ms: 325, p50_ms: 115, p95_ms: 140, p99_ms: 140 },
      scorers: [
        { name: 'trajectory_unordered', passed: true, score: 1, message: 'tools matched' },
        { name: 'no_loop', passed: true, score: 1, message: 'loop detected: false' },
      ],
      judge: {
        overall: 4.4,
        passed: true,
        model: 'mock-v1',
        dimensions: [
          { name: 'correctness', score: 4.5, rationale: 'Follow-up is grounded', passed: true },
          { name: 'completeness', score: 4.5, rationale: 'Answers both turns', passed: true },
          { name: 'relevance', score: 4.5, rationale: 'No drift', passed: true },
          { name: 'voice_tone', score: 4, rationale: 'Helpful', passed: true },
          { name: 'hallucination', score: 4.5, rationale: 'Uses prior tool result', passed: true },
        ],
      },
      duration: 325000,
      started_at: '2026-07-18T00:26:01+05:30',
      completed_at: '2026-07-18T00:26:01+05:30',
    },
  ],
  insights: {
    avg_latency_ms: 325,
    p50_ms: 325,
    p95_ms: 325,
    p99_ms: 325,
    total_cost_usd: 0.0002,
    tokens_in: 40,
    tokens_out: 55,
    avg_judge_score: 4.4,
    dimension_avgs: {
      correctness: 4.5,
      completeness: 4.5,
      relevance: 4.5,
      voice_tone: 4,
      hallucination: 4.5,
    },
    latency_by_case: [{ case_id: 'weather-followup', latency_ms: 325, passed: true }],
    score_by_case: [{ case_id: 'weather-followup', score: 4.4, passed: true }],
    by_agent: { 'weather-agent': 140, 'advisor-agent': 90 },
    by_tool: { get_weather: 45 },
    recommendations: [
      {
        priority: 'medium',
        category: 'agent',
        message: 'Handoff weather-agent → advisor-agent looks clean; keep shared context compact.',
      },
    ],
  },
}

export const DEMO_RUNS: RunDetail[] = [singleTurnRun, multiTurnRun]

export function demoSummaries(): RunSummary[] {
  return DEMO_RUNS.map((r) => ({
    id: r.id,
    suite_name: r.suite_name,
    passed: r.passed,
    total_cases: r.total_cases,
    passed_cases: r.passed_cases,
    failed_cases: r.failed_cases,
    avg_latency_ms: r.insights?.avg_latency_ms ?? 0,
    avg_score: r.insights?.avg_judge_score ?? 0,
    started_at: r.started_at,
    duration_ms: Math.round(r.duration / 1e6),
  }))
}

export function demoGetRun(id: string): RunDetail | undefined {
  return DEMO_RUNS.find((r) => r.id === id)
}

export function demoPlayground(message: string, multi: boolean): PlaygroundResponse {
  const reply = message.toLowerCase().includes('umbrella')
    ? "No umbrella needed — it's sunny!"
    : message.toLowerCase().includes('weather')
      ? 'The weather in San Francisco is sunny and 72°F.'
      : `Hello! You said: ${message}`

  const traj = multi
    ? {
        turns: [
          { role: 'user', content: message.split('\n')[0] || message },
          {
            role: 'assistant',
            content: 'The weather in San Francisco is sunny and 72°F.',
            agent_id: 'weather-agent',
            tool_calls: [{ name: 'get_weather', latency_ms: 40 }],
            latency_ms: 110,
          },
          { role: 'user', content: message.split('\n')[1] || 'Should I bring an umbrella?' },
          { role: 'assistant', content: reply, agent_id: 'advisor-agent', latency_ms: 80 },
        ],
      }
    : {
        turns: [
          { role: 'user', content: message },
          { role: 'assistant', content: reply, agent_id: 'demo-agent', latency_ms: 55 },
        ],
      }

  return {
    mode: multi ? 'multi_turn' : 'single_turn',
    output: reply,
    trajectory: traj,
    metrics: { latency_ms: multi ? 190 : 55, tokens_in: 20, tokens_out: 28, total_cost_usd: 0.0001 },
    performance: {
      total_latency_ms: multi ? 190 : 55,
      p50_ms: multi ? 95 : 55,
      p95_ms: multi ? 110 : 55,
      p99_ms: multi ? 110 : 55,
      by_turn: traj.turns.map((t, index) => ({
        index,
        role: t.role,
        agent_id: 'agent_id' in t ? (t as { agent_id?: string }).agent_id : undefined,
        latency_ms: 'latency_ms' in t ? ((t as { latency_ms?: number }).latency_ms || 0) : 0,
      })),
      by_tool: multi ? { get_weather: 40 } : {},
      by_agent: multi ? { 'weather-agent': 110, 'advisor-agent': 80 } : { 'demo-agent': 55 },
      slowest_steps: [{ type: 'turn', name: 'assistant', latency_ms: multi ? 110 : 55 }],
      total_cost_usd: 0.0001,
      tokens_in: 20,
      tokens_out: 28,
    },
    recommendations: [
      {
        priority: 'low',
        category: 'demo',
        message: 'Static demo mode — run ./eval serve locally for live suite execution and SSE progress.',
      },
    ],
  }
}

export function demoGenerate(traceId: string): EvalCase {
  return {
    id: `trace-${traceId.slice(0, 8)}`,
    mode: 'multi_turn',
    input: "What's the weather in San Francisco?",
    turns: [
      { message: "What's the weather in San Francisco?" },
      { message: 'Should I bring an umbrella?' },
    ],
    expected: {
      trajectory: {
        turns: [
          { role: 'user', content: "What's the weather in San Francisco?" },
          { role: 'assistant', content: 'The weather in San Francisco is sunny and 72°F.' },
          { role: 'user', content: 'Should I bring an umbrella?' },
          { role: 'assistant', content: "No umbrella needed — it's sunny!" },
        ],
      },
    },
    metadata: {
      source_trace_id: traceId || 'trace-fixture-001',
      demo: true,
    },
  }
}

export function demoCompare(baseline: string, candidate: string): CompareResult {
  return {
    baseline_id: baseline,
    candidate_id: candidate,
    score_delta: 0.1,
    latency_delta_ms: -40,
    pass_rate_delta: 0,
    passed: true,
    case_diffs: [
      {
        case_id: 'weather-query',
        baseline_passed: true,
        candidate_passed: true,
        score_delta: 0.1,
        latency_delta_ms: -40,
      },
    ],
  }
}
