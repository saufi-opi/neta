import { useEffect, useState } from 'react'
import type { Host, LogEntry, ScanStatus, WSMessage } from './lib/types'
import { getHosts, getLogs, getScanStatus, getNetworkInfo } from './lib/api'
import { subscribe } from './lib/ws'
import Toolbar from './components/Toolbar'
import Graph from './components/Graph'
import HostsTable from './components/HostsTable'
import LogPanel from './components/LogPanel'

export default function App() {
  const [hosts, setHosts] = useState<Host[]>([])
  const [logs, setLogs] = useState<LogEntry[]>([])
  const [scanStatus, setScanStatus] = useState<ScanStatus>({ running: false, mode: '' })
  const [darkMode, setDarkMode] = useState(true)
  const [search, setSearch] = useState('')
  const [activeTab, setActiveTab] = useState<'graph' | 'table'>('graph')
  const [layout, setLayout] = useState<'force' | 'hierarchical' | 'circular'>('force')
  const [gatewayIP, setGatewayIP] = useState('')

  // apply dark mode class to html
  useEffect(() => {
    document.documentElement.classList.toggle('dark', darkMode)
  }, [darkMode])

  // initial data load
  useEffect(() => {
    getHosts().then(setHosts)
    getLogs(200).then((l) => setLogs(l.reverse()))
    getScanStatus().then(setScanStatus)
    getNetworkInfo().then((info) => setGatewayIP(info.gateway_ip))
  }, [])

  // WebSocket subscriptions
  useEffect(() => {
    const unsubs = [
      subscribe('host_update', (msg: WSMessage) => {
        const h = msg.data as Host
        setHosts((prev) => {
          const idx = prev.findIndex((x) => x.ip === h.ip)
          if (idx >= 0) { const next = [...prev]; next[idx] = h; return next }
          return [...prev, h]
        })
      }),
      subscribe('scan_start', (msg: WSMessage) => setScanStatus(msg.data as ScanStatus)),
      subscribe('scan_done', () => setScanStatus((s) => ({ ...s, running: false }))),
      subscribe('log', (msg: WSMessage) => {
        const entry = msg.data as LogEntry
        setLogs((prev) => {
          const next = [...prev, entry]
          return next.length > 200 ? next.slice(-200) : next
        })
      }),
    ]
    return () => unsubs.forEach((u) => u())
  }, [])

  function handleDeleted(id: number) {
    setHosts((prev) => prev.filter((h) => h.id !== id))
  }

  return (
    <div className="flex flex-col h-screen bg-zinc-950 text-zinc-100">
      <Toolbar
        scanStatus={scanStatus}
        search={search}
        onSearch={setSearch}
        darkMode={darkMode}
        onDarkToggle={() => setDarkMode((d) => !d)}
        activeTab={activeTab}
        onTabChange={setActiveTab}
        layout={layout}
        onLayoutChange={setLayout}
        hosts={hosts}
      />
      <div className="flex-1 overflow-hidden">
        {activeTab === 'graph' ? (
          <Graph hosts={hosts} search={search} layout={layout} gatewayIP={gatewayIP} />
        ) : (
          <HostsTable hosts={hosts} search={search} onDeleted={handleDeleted} />
        )}
      </div>
      <LogPanel logs={logs} />
    </div>
  )
}
