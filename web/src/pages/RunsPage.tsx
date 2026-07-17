import { useEffect, useMemo, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { api, streamSuiteRun } from '../api'
import type { RunSummary, SuiteInfo } from '../types'

export default function RunsPage() {
  const nav = useNavigate()
  const [runs, setRuns] = useState<RunSummary[]>([])
  const [suites, setSuites] = useState<SuiteInfo[]>([])
  const [suitePath, setSuitePath] = useState('')
  const [loading, setLoading] = useState(true)
  const [running, setRunning] = useState(false)
  const [progress, setProgress] = useState({ index: 0, total: 0, caseId: '', message: '' })
  const [error, setError] = useState('')

  const load = async () => {
    setLoading(true)
    setError('')
    try {
      const [r, s] = await Promise.all([api.listRuns(), api.listSuites()])
      setRuns(r || [])
      setSuites(s || [])
      if (!suitePath && s?.[0]) setSuitePath(s[0].path)
    } catch (e) {
      setError((e as Error).message)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => { void load() }, [])

  const stats = useMemo(() => {
    const total = runs.length
    const passed = runs.filter((r) => r.passed).length
    const avgLat = total ? Math.round(runs.reduce((a, r) => a + r.avg_latency_ms, 0) / total) : 0
    const scored = runs.filter((r) => r.avg_score > 0)
    const avgScore = scored.length
      ? scored.reduce((a, r) => a + r.avg_score, 0) / scored.length
      : 0
    return { total, passed, avgLat, avgScore }
  }, [runs])

  const startRun = () => {
    if (!suitePath || running) return
    setRunning(true)
    setError('')
    setProgress({ index: 0, total: 0, caseId: '', message: 'Starting…' })
    const stop = streamSuiteRun(suitePath, {
      onEvent: (type, data) => {
        const d = data as {
          index?: number
          total?: number
          case_id?: string
          message?: string
          id?: string
        }
        if (type === 'case_start' || type === 'case_done' || type === 'start') {
          setProgress({
            index: d.index || 0,
            total: d.total || 0,
            caseId: d.case_id || '',
            message: type === 'case_done' ? `Finished ${d.case_id}` : `Running ${d.case_id || 'suite'}…`,
          })
        }
        if (type === 'complete' && d.id) {
          setRunning(false)
          void load().then(() => nav(`/runs/${d.id}`))
        }
        if (type === 'error') {
          setRunning(false)
          setError(d.message || 'Run failed')
        }
      },
      onError: (err) => {
        setRunning(false)
        setError(err.message)
      },
      onDone: () => setRunning(false),
    })
    return () => stop()
  }

  const pct = progress.total > 0 ? Math.round((progress.index / progress.total) * 100) : running ? 8 : 0

  return (
    <>
      <header className="page-header">
        <div>
          <h1>Evaluation runs</h1>
          <p>Inspect suite results, launch new mock or live evaluations, and open trajectories.</p>
        </div>
        <div className="split-actions">
          <button className="btn ghost" onClick={() => void load()} disabled={loading || running}>Refresh</button>
        </div>
      </header>

      <div className="stats">
        <div className="stat"><div className="label">Runs</div><div className="value">{stats.total}</div></div>
        <div className="stat"><div className="label">Passing</div><div className="value">{stats.passed}</div><div className="hint">of listed</div></div>
        <div className="stat"><div className="label">Avg latency</div><div className="value">{stats.avgLat}<span className="muted" style={{ fontSize: '0.9rem' }}> ms</span></div></div>
        <div className="stat"><div className="label">Avg judge</div><div className="value">{stats.avgScore.toFixed(2)}</div></div>
      </div>

      <div className="panel" style={{ marginBottom: '1rem' }}>
        <div className="panel-hd">
          <h2>Launch suite</h2>
          <button className="btn" disabled={!suitePath || running} onClick={startRun}>
            {running ? 'Running…' : 'Run with live progress'}
          </button>
        </div>
        <div className="panel-bd">
          <div className="field">
            <label>Suite</label>
            <select value={suitePath} onChange={(e) => setSuitePath(e.target.value)} disabled={running}>
              {suites.map((s) => (
                <option key={s.path} value={s.path}>{s.name} — {s.path}</option>
              ))}
            </select>
          </div>
          {(running || progress.message) && (
            <>
              <div className="progress-rail"><i style={{ width: `${pct}%` }} /></div>
              <div className="muted mono">
                {progress.message}
                {progress.total > 0 ? ` (${progress.index}/${progress.total})` : ''}
              </div>
            </>
          )}
          {error && <p style={{ color: 'var(--rose)', marginTop: '0.75rem' }}>{error}</p>}
        </div>
      </div>

      <div className="panel">
        <div className="panel-hd"><h2>Recent runs</h2></div>
        <div className="panel-bd">
          {loading ? (
            <div className="empty">Loading runs…</div>
          ) : runs.length === 0 ? (
            <div className="empty">
              <strong>No runs yet</strong>
              Launch a suite above or run <span className="mono">./eval run -c testdata/suites/single_turn.yaml</span>
            </div>
          ) : (
            <div className="run-list">
              {runs.map((r) => (
                <Link key={r.id} to={`/runs/${r.id}`} className="run-row">
                  <div>
                    <div className="title">{r.suite_name}</div>
                    <div className="meta mono">{r.id}</div>
                  </div>
                  <div>
                    <span className={`badge ${r.passed ? 'pass' : 'fail'}`}>{r.passed ? 'PASS' : 'FAIL'}</span>
                    <div className="meta">{r.passed_cases}/{r.total_cases} cases</div>
                  </div>
                  <div>
                    <div>{r.avg_latency_ms} ms</div>
                    <div className="meta">avg latency</div>
                  </div>
                  <div>
                    <div>{r.avg_score ? r.avg_score.toFixed(2) : '—'}</div>
                    <div className="meta">judge</div>
                  </div>
                  <div className="muted" style={{ fontSize: '0.78rem' }}>
                    {r.started_at ? new Date(r.started_at).toLocaleString() : ''}
                  </div>
                </Link>
              ))}
            </div>
          )}
        </div>
      </div>
    </>
  )
}
