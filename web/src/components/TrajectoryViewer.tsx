import type { Trajectory } from '../types'

function maxLatency(traj?: Trajectory) {
  if (!traj?.turns?.length) return 1
  return Math.max(1, ...traj.turns.map((t) => t.latency_ms || 0))
}

export default function TrajectoryViewer({ trajectory }: { trajectory?: Trajectory }) {
  if (!trajectory?.turns?.length) {
    return <div className="empty">No trajectory recorded for this case.</div>
  }
  const max = maxLatency(trajectory)

  return (
    <div className="timeline">
      {trajectory.turns.map((turn, i) => {
        const pct = Math.min(100, ((turn.latency_ms || 0) / max) * 100)
        return (
          <div className="turn" key={i}>
            <div className="turn-meta">
              <span className={`turn-role ${turn.role}`}>{turn.role}</span>
              {turn.agent_id && <span>agent: {turn.agent_id}</span>}
              <span>{turn.latency_ms || 0} ms</span>
              {(turn.tokens_in || turn.tokens_out) ? (
                <span>{turn.tokens_in || 0}→{turn.tokens_out || 0} tok</span>
              ) : null}
            </div>
            <div>
              <div className="turn-body">{turn.content || <span className="muted">(empty)</span>}</div>
              {turn.tool_calls?.map((tc, j) => (
                <span className="tool-chip" key={j}>
                  {tc.name}{tc.latency_ms ? ` · ${tc.latency_ms}ms` : ''}
                </span>
              ))}
              <div className="latency-bar"><i style={{ width: `${pct}%` }} /></div>
            </div>
          </div>
        )
      })}
    </div>
  )
}
