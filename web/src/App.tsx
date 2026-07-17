import { NavLink, Route, Routes } from 'react-router-dom'
import { useEffect, useState } from 'react'
import { api, demoModeActive } from './api'
import RunsPage from './pages/RunsPage'
import RunDetailPage from './pages/RunDetailPage'
import PlaygroundPage from './pages/PlaygroundPage'
import GeneratePage from './pages/GeneratePage'
import ComparePage from './pages/ComparePage'

export default function App() {
  const [providers, setProviders] = useState<string[]>([])
  const [status, setStatus] = useState('…')

  useEffect(() => {
    api.health()
      .then((h) => {
        setStatus(h.status)
        setProviders(h.providers || [])
      })
      .catch(() => setStatus('offline'))
  }, [])

  const demo = demoModeActive() || status === 'demo'

  return (
    <div className="app-shell">
      <aside className="sidebar">
        <div className="brand">
          <div className="brand-mark">Eval <span>Lab</span></div>
          <div className="brand-sub">Single-turn · multi-turn · trajectories</div>
        </div>
        <nav className="nav">
          <NavLink to="/" end>Runs</NavLink>
          <NavLink to="/playground">Playground</NavLink>
          <NavLink to="/generate">Generate</NavLink>
          <NavLink to="/compare">Compare</NavLink>
        </nav>
        <div className="sidebar-foot">
          <strong>{demo ? 'Static demo' : `API ${status}`}</strong>
          {demo
            ? 'Browse sample runs on GitHub Pages. Run ./eval serve for live evals.'
            : `Providers: ${providers.length ? providers.join(', ') : 'none'}`}
        </div>
      </aside>
      <main className="content">
        <Routes>
          <Route path="/" element={<RunsPage />} />
          <Route path="/runs/:id" element={<RunDetailPage />} />
          <Route path="/playground" element={<PlaygroundPage />} />
          <Route path="/generate" element={<GeneratePage />} />
          <Route path="/compare" element={<ComparePage />} />
        </Routes>
      </main>
    </div>
  )
}
