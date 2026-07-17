import {
  Bar,
  BarChart,
  CartesianGrid,
  Cell,
  Legend,
  Line,
  LineChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts'
import type { RunInsights } from '../types'

const tipStyle = {
  background: '#0c1c19',
  border: '1px solid rgba(61,220,151,0.28)',
  borderRadius: 10,
  color: '#e8f5ef',
}

export default function InsightsCharts({ insights }: { insights?: RunInsights }) {
  if (!insights) return null

  const latencyData = (insights.latency_by_case || []).map((d) => ({
    name: d.case_id,
    latency: d.latency_ms,
    passed: d.passed,
  }))
  const scoreData = (insights.score_by_case || []).map((d) => ({
    name: d.case_id,
    score: Number(d.score.toFixed(2)),
  }))
  const dimData = Object.entries(insights.dimension_avgs || {}).map(([name, score]) => ({
    name,
    score: Number(score.toFixed(2)),
  }))
  const agentData = Object.entries(insights.by_agent || {}).map(([name, ms]) => ({ name, ms }))
  const toolData = Object.entries(insights.by_tool || {}).map(([name, ms]) => ({ name, ms }))

  return (
    <div className="grid-stack">
      <div className="grid-2">
        <div className="panel">
          <div className="panel-hd"><h2>Latency by case</h2></div>
          <div className="panel-bd chart-wrap">
            <ResponsiveContainer width="100%" height="100%">
              <BarChart data={latencyData}>
                <CartesianGrid stroke="rgba(61,220,151,0.08)" vertical={false} />
                <XAxis dataKey="name" tick={{ fill: '#8aa89a', fontSize: 11 }} />
                <YAxis tick={{ fill: '#8aa89a', fontSize: 11 }} />
                <Tooltip contentStyle={tipStyle} />
                <Bar dataKey="latency" radius={[6, 6, 0, 0]}>
                  {latencyData.map((d, i) => (
                    <Cell key={i} fill={d.passed ? '#3ddc97' : '#f07178'} />
                  ))}
                </Bar>
              </BarChart>
            </ResponsiveContainer>
          </div>
        </div>
        <div className="panel">
          <div className="panel-hd"><h2>Judge score by case</h2></div>
          <div className="panel-bd chart-wrap">
            <ResponsiveContainer width="100%" height="100%">
              <LineChart data={scoreData}>
                <CartesianGrid stroke="rgba(61,220,151,0.08)" vertical={false} />
                <XAxis dataKey="name" tick={{ fill: '#8aa89a', fontSize: 11 }} />
                <YAxis domain={[0, 5]} tick={{ fill: '#8aa89a', fontSize: 11 }} />
                <Tooltip contentStyle={tipStyle} />
                <Line type="monotone" dataKey="score" stroke="#5ec8e8" strokeWidth={2} dot={{ r: 4, fill: '#3ddc97' }} />
              </LineChart>
            </ResponsiveContainer>
          </div>
        </div>
      </div>

      {(dimData.length > 0 || agentData.length > 0 || toolData.length > 0) && (
        <div className="grid-2">
          <div className="panel">
            <div className="panel-hd"><h2>Dimension averages</h2></div>
            <div className="panel-bd chart-wrap">
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={dimData}>
                  <CartesianGrid stroke="rgba(61,220,151,0.08)" vertical={false} />
                  <XAxis dataKey="name" tick={{ fill: '#8aa89a', fontSize: 11 }} />
                  <YAxis domain={[0, 5]} tick={{ fill: '#8aa89a', fontSize: 11 }} />
                  <Tooltip contentStyle={tipStyle} />
                  <Bar dataKey="score" fill="#f0b429" radius={[6, 6, 0, 0]} />
                </BarChart>
              </ResponsiveContainer>
            </div>
          </div>
          <div className="panel">
            <div className="panel-hd"><h2>Agent / tool latency</h2></div>
            <div className="panel-bd chart-wrap">
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={[...agentData, ...toolData]}>
                  <CartesianGrid stroke="rgba(61,220,151,0.08)" vertical={false} />
                  <XAxis dataKey="name" tick={{ fill: '#8aa89a', fontSize: 11 }} />
                  <YAxis tick={{ fill: '#8aa89a', fontSize: 11 }} />
                  <Tooltip contentStyle={tipStyle} />
                  <Legend />
                  <Bar dataKey="ms" fill="#5ec8e8" radius={[6, 6, 0, 0]} name="ms" />
                </BarChart>
              </ResponsiveContainer>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
