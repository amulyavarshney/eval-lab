import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { api } from '../api'
import type { CaseResult, RunDetail } from '../types'
import InsightsCharts from '../components/InsightsCharts'
import TrajectoryViewer from '../components/TrajectoryViewer'

export default function RunDetailPage() {
  const { id = '' } = useParams()
  const [run, setRun] = useState<RunDetail | null>(null)
  const [selected, setSelected] = useState<CaseResult | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {
    if (!id) return
    api.getRun(id)
      .then((r) => {
        setRun(r)
        setSelected(r.cases?.[0] || null)
      })
      .catch((e) => setError((e as Error).message))
  }, [id])

  if (error) {
    return (
      <div className="empty">
        <strong>Failed to load run</strong>
        {error}
        <div style={{ marginTop: '1rem' }}><Link className="btn" to="/">Back to runs</Link></div>
      </div>
    )
  }
  if (!run) return <div className="empty">Loading run…</div>

  const ins = run.insights

  return (
    <>
      <header className="page-header">
        <div>
          <p className="muted" style={{ marginBottom: '0.35rem' }}>
            <Link to="/">← Runs</Link>
          </p>
          <h1>{run.suite_name}</h1>
          <p className="mono">{run.id}</p>
        </div>
        <div className="split-actions">
          <span className={`badge ${run.passed ? 'pass' : 'fail'}`}>{run.passed ? 'PASS' : 'FAIL'}</span>
          <a className="btn ghost" href={`/api/v1/runs/${run.id}?format=md`} target="_blank" rel="noreferrer">Markdown</a>
          <a className="btn ghost" href={`/api/v1/runs/${run.id}?format=junit`} target="_blank" rel="noreferrer">JUnit</a>
        </div>
      </header>

      <div className="stats">
        <div className="stat">
          <div className="label">Cases</div>
          <div className="value">{run.passed_cases}/{run.total_cases}</div>
        </div>
        <div className="stat">
          <div className="label">Avg latency</div>
          <div className="value">{ins?.avg_latency_ms ?? 0}<span className="muted" style={{ fontSize: '0.9rem' }}> ms</span></div>
          <div className="hint">p95 {ins?.p95_ms ?? 0} ms</div>
        </div>
        <div className="stat">
          <div className="label">Judge</div>
          <div className="value">{(ins?.avg_judge_score ?? 0).toFixed(2)}</div>
        </div>
        <div className="stat">
          <div className="label">Cost</div>
          <div className="value">${(ins?.total_cost_usd ?? 0).toFixed(4)}</div>
          <div className="hint">{ins?.tokens_in ?? 0} / {ins?.tokens_out ?? 0} tok</div>
        </div>
      </div>

      <InsightsCharts insights={ins} />

      <div className="grid-2" style={{ marginTop: '1rem' }}>
        <div className="panel">
          <div className="panel-hd"><h2>Cases</h2></div>
          <div className="panel-bd" style={{ paddingTop: 0 }}>
            <table className="table">
              <thead>
                <tr>
                  <th>Case</th>
                  <th>Mode</th>
                  <th>Status</th>
                  <th>Latency</th>
                  <th>Judge</th>
                </tr>
              </thead>
              <tbody>
                {run.cases?.map((c) => (
                  <tr
                    key={c.case_id}
                    onClick={() => setSelected(c)}
                    style={selected?.case_id === c.case_id ? { background: 'rgba(61,220,151,0.08)' } : undefined}
                  >
                    <td className="mono">{c.case_id}</td>
                    <td>{c.mode}</td>
                    <td><span className={`badge ${c.passed ? 'pass' : 'fail'}`}>{c.passed ? 'PASS' : 'FAIL'}</span></td>
                    <td>{c.metrics?.latency_ms ?? 0} ms</td>
                    <td>{c.judge ? c.judge.overall.toFixed(2) : '—'}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>

        <div className="grid-stack">
          <div className="panel">
            <div className="panel-hd">
              <h2>Recommendations</h2>
            </div>
            <div className="panel-bd">
              {!ins?.recommendations?.length ? (
                <div className="muted">No performance recommendations for this run.</div>
              ) : (
                ins.recommendations.map((r, i) => (
                  <div className={`rec ${r.priority}`} key={i}>
                    <div className="prio">{r.priority} · {r.category}</div>
                    <div>{r.message}</div>
                  </div>
                ))
              )}
            </div>
          </div>
        </div>
      </div>

      {selected && (
        <div className="panel" style={{ marginTop: '1rem' }}>
          <div className="panel-hd">
            <h2>Case detail — {selected.case_id}</h2>
            <span className={`badge ${selected.passed ? 'pass' : 'fail'}`}>{selected.passed ? 'PASS' : 'FAIL'}</span>
          </div>
          <div className="panel-bd grid-stack">
            {selected.judge && (
              <div>
                <h3 style={{ margin: '0 0 0.65rem', fontSize: '0.9rem' }}>Judge dimensions</h3>
                <div className="dim-grid">
                  {selected.judge.dimensions.map((d) => (
                    <div className="dim-card" key={d.name}>
                      <div className="name">{d.name.replace('_', ' ')}</div>
                      <div className="score">{d.score.toFixed(1)}</div>
                      <div className="why">{d.rationale || (d.passed ? 'Passed floor' : 'Below min')}</div>
                    </div>
                  ))}
                </div>
              </div>
            )}

            {selected.scorers?.length > 0 && (
              <div>
                <h3 style={{ margin: '0 0 0.65rem', fontSize: '0.9rem' }}>Scorers</h3>
                <table className="table">
                  <thead>
                    <tr><th>Name</th><th>Status</th><th>Message</th></tr>
                  </thead>
                  <tbody>
                    {selected.scorers.map((s) => (
                      <tr key={s.name} style={{ cursor: 'default' }}>
                        <td className="mono">{s.name}</td>
                        <td><span className={`badge ${s.passed ? 'pass' : 'fail'}`}>{s.passed ? 'PASS' : 'FAIL'}</span></td>
                        <td className="muted">{s.message}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}

            <div>
              <h3 style={{ margin: '0 0 0.65rem', fontSize: '0.9rem' }}>Trajectory</h3>
              <TrajectoryViewer trajectory={selected.trajectory} />
            </div>
          </div>
        </div>
      )}
    </>
  )
}
