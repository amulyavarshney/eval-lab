export interface RunSummary {
  id: string
  suite_name: string
  passed: boolean
  total_cases: number
  passed_cases: number
  failed_cases: number
  avg_latency_ms: number
  avg_score: number
  started_at: string
  duration_ms: number
}

export interface ToolCall {
  id?: string
  name: string
  args?: Record<string, unknown>
  result?: unknown
  latency_ms?: number
}

export interface Turn {
  role: string
  content: string
  agent_id?: string
  tool_calls?: ToolCall[]
  latency_ms?: number
  tokens_in?: number
  tokens_out?: number
  cost_usd?: number
}

export interface Trajectory {
  turns: Turn[]
}

export interface DimensionScore {
  name: string
  score: number
  rationale?: string
  passed: boolean
}

export interface JudgeResult {
  dimensions: DimensionScore[]
  overall: number
  passed: boolean
  model?: string
}

export interface ScorerResult {
  name: string
  passed: boolean
  score?: number
  message?: string
}

export interface Metrics {
  latency_ms: number
  tokens_in?: number
  tokens_out?: number
  total_cost_usd?: number
  p50_ms?: number
  p95_ms?: number
  p99_ms?: number
}

export interface CaseResult {
  case_id: string
  mode: string
  passed: boolean
  output?: unknown
  trajectory?: Trajectory
  metrics: Metrics
  scorers: ScorerResult[]
  judge?: JudgeResult
  error?: string
  duration: number
  started_at: string
  completed_at: string
}

export interface Recommendation {
  priority: string
  category: string
  message: string
  impact?: string
  metric_value?: number
}

export interface RunInsights {
  avg_latency_ms: number
  p50_ms: number
  p95_ms: number
  p99_ms: number
  total_cost_usd: number
  tokens_in: number
  tokens_out: number
  avg_judge_score: number
  dimension_avgs: Record<string, number>
  latency_by_case: { case_id: string; latency_ms: number; passed: boolean }[]
  score_by_case: { case_id: string; score: number; passed: boolean }[]
  by_agent: Record<string, number>
  by_tool: Record<string, number>
  recommendations: Recommendation[]
}

export interface RunDetail {
  id: string
  suite_name: string
  passed: boolean
  total_cases: number
  passed_cases: number
  failed_cases: number
  cases: CaseResult[]
  started_at: string
  completed_at: string
  duration: number
  insights?: RunInsights
}

export interface SuiteInfo {
  path: string
  name: string
}

export interface PerfBreakdown {
  total_latency_ms: number
  p50_ms: number
  p95_ms: number
  p99_ms: number
  by_turn: { index: number; role: string; agent_id?: string; latency_ms: number }[]
  by_tool: Record<string, number>
  by_agent: Record<string, number>
  slowest_steps: { type: string; name: string; latency_ms: number }[]
  total_cost_usd: number
  tokens_in: number
  tokens_out: number
}

export interface PlaygroundResponse {
  mode: string
  output: unknown
  trajectory?: Trajectory
  metrics: Metrics
  performance?: PerfBreakdown
  recommendations?: Recommendation[]
}

export interface EvalCase {
  id: string
  mode: string
  input?: unknown
  turns?: { message: string }[]
  expected?: unknown
  metadata?: Record<string, unknown>
}

export interface CompareResult {
  baseline_id: string
  candidate_id: string
  score_delta: number
  latency_delta_ms: number
  pass_rate_delta: number
  case_diffs: {
    case_id: string
    baseline_passed: boolean
    candidate_passed: boolean
    score_delta?: number
    latency_delta_ms?: number
  }[]
  passed: boolean
}
