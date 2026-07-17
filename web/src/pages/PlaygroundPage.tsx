import { useState } from 'react'
import { api } from '../api'
import type { PlaygroundResponse } from '../types'
import TrajectoryViewer from '../components/TrajectoryViewer'

export default function PlaygroundPage() {
  const [mode, setMode] = useState<'single_turn' | 'multi_turn'>('single_turn')
  const [message, setMessage] = useState('What is the weather in San Francisco?')
  const [messages, setMessages] = useState('What is the weather in San Francisco?\nShould I bring an umbrella?')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [result, setResult] = useState<PlaygroundResponse | null>(null)

  const send = async () => {
    setBusy(true)
    setError('')
    try {
      const body =
        mode === 'multi_turn'
          ? {
              mode,
              messages: messages.split('\n').map((s) => s.trim()).filter(Boolean),
              target: 'mock',
            }
          : { mode, message, target: 'mock' }
      const res = await api.playground(body)
      setResult(res)
    } catch (e) {
      setError((e as Error).message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <header className="page-header">
        <div>
          <h1>Playground</h1>
          <p>Try single-turn or multi-turn conversations against the mock agent target without writing a suite.</p>
        </div>
      </header>

      <div className="grid-2">
        <div className="panel">
          <div className="panel-hd">
            <h2>Input</h2>
            <div className="split-actions">
              <button
                className={`btn ghost ${mode === 'single_turn' ? '' : ''}`}
                style={mode === 'single_turn' ? { borderColor: 'var(--accent)' } : undefined}
                onClick={() => setMode('single_turn')}
              >
                Single-turn
              </button>
              <button
                className="btn ghost"
                style={mode === 'multi_turn' ? { borderColor: 'var(--accent)' } : undefined}
                onClick={() => setMode('multi_turn')}
              >
                Multi-turn
              </button>
            </div>
          </div>
          <div className="panel-bd">
            {mode === 'single_turn' ? (
              <div className="field">
                <label>Message</label>
                <textarea value={message} onChange={(e) => setMessage(e.target.value)} />
              </div>
            ) : (
              <div className="field">
                <label>User turns (one per line)</label>
                <textarea value={messages} onChange={(e) => setMessages(e.target.value)} rows={8} />
              </div>
            )}
            <button className="btn" disabled={busy} onClick={() => void send()}>
              {busy ? 'Sending…' : 'Send'}
            </button>
            {error && <p style={{ color: 'var(--rose)', marginTop: '0.75rem' }}>{error}</p>}
          </div>
        </div>

        <div className="panel">
          <div className="panel-hd"><h2>Metrics</h2></div>
          <div className="panel-bd">
            {!result ? (
              <div className="empty">Send a message to see latency, tokens, and recommendations.</div>
            ) : (
              <>
                <div className="stats" style={{ gridTemplateColumns: 'repeat(2, 1fr)', marginBottom: '1rem' }}>
                  <div className="stat">
                    <div className="label">Latency</div>
                    <div className="value">{result.metrics?.latency_ms ?? result.performance?.total_latency_ms ?? 0}</div>
                  </div>
                  <div className="stat">
                    <div className="label">P95</div>
                    <div className="value">{result.performance?.p95_ms ?? 0}</div>
                  </div>
                  <div className="stat">
                    <div className="label">Cost</div>
                    <div className="value">${(result.performance?.total_cost_usd ?? 0).toFixed(4)}</div>
                  </div>
                  <div className="stat">
                    <div className="label">Tokens</div>
                    <div className="value">{(result.performance?.tokens_in ?? 0)}/{(result.performance?.tokens_out ?? 0)}</div>
                  </div>
                </div>
                <div className="muted" style={{ marginBottom: '0.75rem' }}>
                  Output: <span style={{ color: 'var(--text)' }}>{String(result.output ?? '')}</span>
                </div>
                {result.recommendations?.map((r, i) => (
                  <div className={`rec ${r.priority}`} key={i}>
                    <div className="prio">{r.priority} · {r.category}</div>
                    <div>{r.message}</div>
                  </div>
                ))}
              </>
            )}
          </div>
        </div>
      </div>

      {result?.trajectory && (
        <div className="panel" style={{ marginTop: '1rem' }}>
          <div className="panel-hd"><h2>Trajectory</h2></div>
          <div className="panel-bd">
            <TrajectoryViewer trajectory={result.trajectory} />
          </div>
        </div>
      )}
    </>
  )
}
