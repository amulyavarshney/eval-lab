import type {
  CompareResult,
  EvalCase,
  PlaygroundResponse,
  RunDetail,
  RunSummary,
  SuiteInfo,
} from './types'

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
  health: () => request<{ status: string; providers: string[] }>('/api/v1/health'),
  listRuns: () => request<RunSummary[]>('/api/v1/runs'),
  getRun: (id: string) => request<RunDetail>(`/api/v1/runs/${id}`),
  listSuites: () => request<SuiteInfo[]>('/api/v1/suites'),
  providers: () => request<{ providers: string[] }>('/api/v1/providers'),
  compare: (baseline: string, candidate: string) =>
    request<CompareResult>(`/api/v1/compare?baseline=${encodeURIComponent(baseline)}&candidate=${encodeURIComponent(candidate)}`),
  playground: (body: {
    message?: string
    messages?: string[]
    mode?: string
    target?: string
  }) =>
    request<PlaygroundResponse>('/api/v1/playground', {
      method: 'POST',
      body: JSON.stringify(body),
    }),
  generate: (body: { trace_id?: string; fixture_path?: string; trace_ids?: string[] }) =>
    request<EvalCase | { cases: EvalCase[]; errors: { trace_id: string; error: string }[] }>(
      '/api/v1/generate',
      { method: 'POST', body: JSON.stringify(body) },
    ),
  runSuite: (suite_path: string) =>
    request<RunDetail>('/api/v1/runs', {
      method: 'POST',
      body: JSON.stringify({ suite_path }),
    }),
}

export type StreamHandlers = {
  onEvent: (type: string, data: unknown) => void
  onError?: (err: Error) => void
  onDone?: () => void
}

/** Stream a suite run via SSE (POST with Accept: text/event-stream). */
export function streamSuiteRun(suitePath: string, handlers: StreamHandlers): () => void {
  const ctrl = new AbortController()
  ;(async () => {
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
  return () => ctrl.abort()
}
