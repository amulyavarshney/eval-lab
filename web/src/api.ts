import type {
  CompareResult,
  EvalCase,
  PlaygroundResponse,
  RunDetail,
  RunSummary,
  SuiteInfo,
} from './types'
import {
  DEMO_SUITES,
  demoCompare,
  demoGenerate,
  demoGetRun,
  demoPlayground,
  demoSummaries,
} from './demo/data'

/** True when built for GitHub Pages or when the API is unreachable. */
let forceDemo: boolean | null = null

export function isPagesDemoBuild(): boolean {
  return import.meta.env.VITE_DEMO === 'true' || import.meta.env.BASE_URL.includes('eval-lab')
}

export async function ensureDemoMode(): Promise<boolean> {
  if (forceDemo !== null) return forceDemo
  if (isPagesDemoBuild()) {
    forceDemo = true
    return true
  }
  try {
    const res = await fetch('/api/v1/health', { method: 'GET' })
    forceDemo = !res.ok
  } catch {
    forceDemo = true
  }
  return forceDemo
}

export function demoModeActive(): boolean {
  return forceDemo === true || isPagesDemoBuild()
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, {
    ...init,
    headers: {
      'Content-Type': 'application/json',
      ...(init?.headers || {}),
    },
  })
  if (!res.ok) {
    const text = await res.text()
    throw new Error(text || res.statusText)
  }
  return res.json() as Promise<T>
}

export const api = {
  health: async () => {
    if (await ensureDemoMode()) {
      return { status: 'demo', providers: ['mock (static)'] }
    }
    return request<{ status: string; providers: string[] }>('/api/v1/health')
  },
  listRuns: async (): Promise<RunSummary[]> => {
    if (await ensureDemoMode()) return demoSummaries()
    return request<RunSummary[]>('/api/v1/runs')
  },
  getRun: async (id: string): Promise<RunDetail> => {
    if (await ensureDemoMode()) {
      const run = demoGetRun(id)
      if (!run) throw new Error('Run not found in demo dataset')
      return run
    }
    return request<RunDetail>(`/api/v1/runs/${id}`)
  },
  listSuites: async (): Promise<SuiteInfo[]> => {
    if (await ensureDemoMode()) return DEMO_SUITES
    return request<SuiteInfo[]>('/api/v1/suites')
  },
  providers: async () => {
    if (await ensureDemoMode()) return { providers: ['mock (static)'] }
    return request<{ providers: string[] }>('/api/v1/providers')
  },
  compare: async (baseline: string, candidate: string) => {
    if (await ensureDemoMode()) return demoCompare(baseline, candidate)
    return request<CompareResult>(
      `/api/v1/compare?baseline=${encodeURIComponent(baseline)}&candidate=${encodeURIComponent(candidate)}`,
    )
  },
  playground: async (body: {
    message?: string
    messages?: string[]
    mode?: string
    target?: string
  }) => {
    if (await ensureDemoMode()) {
      const multi = body.mode === 'multi_turn' || Boolean(body.messages?.length)
      const msg = multi
        ? (body.messages || []).join('\n') || body.message || 'Hello'
        : body.message || 'Hello'
      return demoPlayground(msg, multi)
    }
    return request<PlaygroundResponse>('/api/v1/playground', {
      method: 'POST',
      body: JSON.stringify(body),
    })
  },
  generate: async (body: { trace_id?: string; fixture_path?: string; trace_ids?: string[] }) => {
    if (await ensureDemoMode()) {
      if (body.trace_ids?.length) {
        return {
          cases: body.trace_ids.map((id) => demoGenerate(id)),
          errors: [] as { trace_id: string; error: string }[],
        }
      }
      return demoGenerate(body.trace_id || 'trace-fixture-001')
    }
    return request<EvalCase | { cases: EvalCase[]; errors: { trace_id: string; error: string }[] }>(
      '/api/v1/generate',
      { method: 'POST', body: JSON.stringify(body) },
    )
  },
  runSuite: async (suite_path: string) => {
    if (await ensureDemoMode()) {
      return demoGetRun('demo-run-single-turn') as RunDetail
    }
    return request<RunDetail>('/api/v1/runs', {
      method: 'POST',
      body: JSON.stringify({ suite_path }),
    })
  },
}

export type StreamHandlers = {
  onEvent: (type: string, data: unknown) => void
  onError?: (err: Error) => void
  onDone?: () => void
}

/** Stream a suite run via SSE, or simulate progress in static demo mode. */
export function streamSuiteRun(suitePath: string, handlers: StreamHandlers): () => void {
  let cancelled = false

  ;(async () => {
    if (await ensureDemoMode()) {
      const run = suitePath.includes('multi')
        ? demoGetRun('demo-run-multi-turn')
        : demoGetRun('demo-run-single-turn')
      if (!run) {
        handlers.onError?.(new Error('Demo run missing'))
        return
      }
      handlers.onEvent('start', { suite_path: suitePath, total: run.total_cases })
      for (let i = 0; i < run.cases.length; i++) {
        if (cancelled) return
        await new Promise((r) => setTimeout(r, 350))
        handlers.onEvent('case_start', {
          case_id: run.cases[i].case_id,
          index: i + 1,
          total: run.total_cases,
        })
        await new Promise((r) => setTimeout(r, 350))
        handlers.onEvent('case_done', {
          case_id: run.cases[i].case_id,
          index: i + 1,
          total: run.total_cases,
        })
      }
      if (cancelled) return
      handlers.onEvent('complete', run)
      handlers.onDone?.()
      return
    }

    const ctrl = new AbortController()
    const abort = () => ctrl.abort()
    // expose abort via cancelled flag wrapper below
    ;(streamSuiteRun as unknown as { _abort?: () => void })._abort = abort

    try {
      const res = await fetch('/api/v1/runs', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Accept: 'text/event-stream',
        },
        body: JSON.stringify({ suite_path: suitePath, stream: true }),
        signal: ctrl.signal,
      })
      if (!res.ok || !res.body) {
        throw new Error(await res.text())
      }
      const reader = res.body.getReader()
      const decoder = new TextDecoder()
      let buffer = ''
      while (true) {
        const { done, value } = await reader.read()
        if (done) break
        buffer += decoder.decode(value, { stream: true })
        const chunks = buffer.split('\n\n')
        buffer = chunks.pop() || ''
        for (const chunk of chunks) {
          const lines = chunk.split('\n')
          let event = 'message'
          let data = ''
          for (const line of lines) {
            if (line.startsWith('event:')) event = line.slice(6).trim()
            if (line.startsWith('data:')) data += line.slice(5).trim()
          }
          if (data) {
            try {
              handlers.onEvent(event, JSON.parse(data))
            } catch {
              handlers.onEvent(event, data)
            }
          }
        }
      }
      handlers.onDone?.()
    } catch (e) {
      if ((e as Error).name !== 'AbortError') {
        handlers.onError?.(e as Error)
      }
    }
  })()

  return () => {
    cancelled = true
    ;(streamSuiteRun as unknown as { _abort?: () => void })._abort?.()
  }
}
