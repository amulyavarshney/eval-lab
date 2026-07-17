import { useEffect, useState } from 'react'
import { api } from '../api'
import type { CompareResult, RunSummary } from '../types'

export default function ComparePage() {
  const [runs, setRuns] = useState<RunSummary[]>([])
  const [baseline, setBaseline] = useState('')
  const [candidate, setCandidate] = useState('')
  const [result, setResult] = useState<CompareResult | null>(null)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    api.listRuns()
      .then((r) => {
        setRuns(r || [])
        if (r?.[1]) setBaseline(r[1].id)
        if (r?.[0]) setCandidate(r[0].id)
      })
      .catch((e) => setError((e as Error).message))
  }, [])

  const compare = async () => {
    if (!baseline || !candidate) return
    setBusy(true)
    setError('')
    try {
      setResult(await api.compare(baseline, candidate))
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
          <h1>Compare runs</h1>
          <p>Diff pass rate, judge score, and latency between a baseline and a candidate agent/model version.</p>
        </div>
      </header>

      <div className="panel" style={{ marginBottom: '1rem' }}>
        <div className="panel-hd">
          <h2>Select runs</h2>
          <button className="btn" disabled={busy || !baseline || !candidate} onClick={() => void compare()}>
            {busy ? 'Comparing…' : 'Compare'}
          </button>
        </div>
        <div className="panel-bd grid-2">
          <div className="field">
            <label>Baseline</label>
            <select value={baseline} onChange={(e) => setBaseline(e.target.value)}>
              {runs.map((r) => (
                <option key={r.id} value={r.id}>{r.suite_name} — {r.id}</option>
              ))}
            </select>
          </div>
          <div className="field">
            <label>Candidate</label>
            <select value={candidate} onChange={(e) => setCandidate(e.target.value)}>
              {runs.map((r) => (
                <option key={r.id} value={r.id}>{r.suite_name} — {r.id}</option>
              ))}
            </select>
          </div>
        </div>
        {error && <p style={{ color: 'var(--rose)', padding: '0 1.15rem 1rem' }}>{error}</p>}
      </div>

      {result && (
        <>
          <div className="stats">
            <div className="stat">
              <div className="label">Pass rate Δ</div>
              <div className="value">{(result.pass_rate_delta * 100).toFixed(1)}%</div>
            </div>
            <div className="stat">
              <div className="label">Score Δ</div>
              <div className="value">{result.score_delta >= 0 ? '+' : ''}{result.score_delta.toFixed(2)}</div>
            </div>
            <div className="stat">
              <div className="label">Latency Δ</div>
              <div className="value">{result.latency_delta_ms} ms</div>
            </div>
            <div className="stat">
              <div className="label">Gate</div>
              <div className="value">
                <span className={`badge ${result.passed ? 'pass' : 'fail'}`}>{result.passed ? 'OK' : 'REGRESS'}</span>
              </div>
            </div>
          </div>

          <div className="panel">
            <div className="panel-hd"><h2>Case diffs</h2></div>
            <div className="panel-bd" style={{ paddingTop: 0 }}>
              <table className="table">
                <thead>
                  <tr>
                    <th>Case</th>
                    <th>Baseline</th>
                    <th>Candidate</th>
                    <th>Score Δ</th>
                    <th>Latency Δ</th>
                  </tr>
                </thead>
                <tbody>
                  {result.case_diffs?.map((d) => (
                    <tr key={d.case_id} style={{ cursor: 'default' }}>
                      <td className="mono">{d.case_id}</td>
                      <td><span className={`badge ${d.baseline_passed ? 'pass' : 'fail'}`}>{d.baseline_passed ? 'PASS' : 'FAIL'}</span></td>
                      <td><span className={`badge ${d.candidate_passed ? 'pass' : 'fail'}`}>{d.candidate_passed ? 'PASS' : 'FAIL'}</span></td>
                      <td>{d.score_delta != null ? d.score_delta.toFixed(2) : '—'}</td>
                      <td>{d.latency_delta_ms != null ? `${d.latency_delta_ms} ms` : '—'}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        </>
      )}
    </>
  )
}
