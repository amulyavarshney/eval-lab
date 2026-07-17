import { useState } from 'react'
import { api } from '../api'
import type { EvalCase } from '../types'

export default function GeneratePage() {
  const [traceId, setTraceId] = useState('trace-fixture-001')
  const [fixture, setFixture] = useState('testdata/langfuse/trace_fixture.json')
  const [bulk, setBulk] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [cases, setCases] = useState<EvalCase[]>([])
  const [bulkErrors, setBulkErrors] = useState<{ trace_id: string; error: string }[]>([])

  const generateOne = async () => {
    setBusy(true)
    setError('')
    setBulkErrors([])
    try {
      const res = await api.generate({
        trace_id: traceId,
        fixture_path: fixture || undefined,
      })
      setCases([res as EvalCase])
    } catch (e) {
      setError((e as Error).message)
    } finally {
      setBusy(false)
    }
  }

  const generateBulk = async () => {
    const ids = bulk.split(/[\n,]+/).map((s) => s.trim()).filter(Boolean)
    if (!ids.length) {
      setError('Add at least one trace id')
      return
    }
    setBusy(true)
    setError('')
    try {
      const res = await api.generate({
        trace_ids: ids,
        fixture_path: fixture || undefined,
      }) as { cases: EvalCase[]; errors: { trace_id: string; error: string }[] }
      setCases(res.cases || [])
      setBulkErrors(res.errors || [])
    } catch (e) {
      setError((e as Error).message)
    } finally {
      setBusy(false)
    }
  }

  const download = () => {
    const blob = new Blob([JSON.stringify(cases, null, 2)], { type: 'application/json' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = 'generated-cases.json'
    a.click()
    URL.revokeObjectURL(url)
  }

  return (
    <>
      <header className="page-header">
        <div>
          <h1>Generate from traces</h1>
          <p>Turn Langfuse manual-test traces into reviewable evaluation cases. Use the offline fixture without credentials.</p>
        </div>
      </header>

      <div className="grid-2">
        <div className="panel">
          <div className="panel-hd"><h2>Single trace</h2></div>
          <div className="panel-bd">
            <div className="field">
              <label>Trace ID</label>
              <input value={traceId} onChange={(e) => setTraceId(e.target.value)} />
            </div>
            <div className="field">
              <label>Fixture path (optional, offline)</label>
              <input value={fixture} onChange={(e) => setFixture(e.target.value)} placeholder="testdata/langfuse/trace_fixture.json" />
            </div>
            <button className="btn" disabled={busy} onClick={() => void generateOne()}>
              {busy ? 'Generating…' : 'Generate case'}
            </button>
          </div>
        </div>

        <div className="panel">
          <div className="panel-hd"><h2>Bulk upload</h2></div>
          <div className="panel-bd">
            <div className="field">
              <label>Trace IDs (comma or newline separated)</label>
              <textarea
                value={bulk}
                onChange={(e) => setBulk(e.target.value)}
                placeholder={'trace-fixture-001\ntrace-abc\ntrace-def'}
              />
            </div>
            <button className="btn" disabled={busy} onClick={() => void generateBulk()}>
              Generate bulk
            </button>
          </div>
        </div>
      </div>

      {error && <p style={{ color: 'var(--rose)', marginTop: '1rem' }}>{error}</p>}

      {bulkErrors.length > 0 && (
        <div className="panel" style={{ marginTop: '1rem' }}>
          <div className="panel-hd"><h2>Bulk errors</h2></div>
          <div className="panel-bd">
            {bulkErrors.map((e) => (
              <div key={e.trace_id} className="rec high">
                <div className="prio">{e.trace_id}</div>
                <div>{e.error}</div>
              </div>
            ))}
          </div>
        </div>
      )}

      {cases.length > 0 && (
        <div className="panel" style={{ marginTop: '1rem' }}>
          <div className="panel-hd">
            <h2>{cases.length} generated case{cases.length === 1 ? '' : 's'}</h2>
            <button className="btn ghost" onClick={download}>Download JSON</button>
          </div>
          <div className="panel-bd">
            <pre className="mono" style={{ margin: 0, whiteSpace: 'pre-wrap', fontSize: '0.8rem' }}>
              {JSON.stringify(cases, null, 2)}
            </pre>
          </div>
        </div>
      )}
    </>
  )
}
