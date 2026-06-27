import { Wifi, Container, ScanSearch, Moon, Sun, Download } from 'lucide-react'
import type { Host, ScanStatus } from '../lib/types'
import { triggerScan } from '../lib/api'

interface Props {
  scanStatus: ScanStatus
  search: string
  onSearch: (v: string) => void
  darkMode: boolean
  onDarkToggle: () => void
  activeTab: 'graph' | 'table'
  onTabChange: (t: 'graph' | 'table') => void
  layout: 'force' | 'hierarchical' | 'circular'
  onLayoutChange: (l: 'force' | 'hierarchical' | 'circular') => void
  hosts: Host[]
}

export default function Toolbar({
  scanStatus,
  search,
  onSearch,
  darkMode,
  onDarkToggle,
  activeTab,
  onTabChange,
  layout,
  onLayoutChange,
  hosts,
}: Props) {
  const scanning = scanStatus.running

  function exportCSV() {
    const rows = [
      ['IP', 'Hostname', 'MAC', 'OS', 'Ports', 'Online', 'Interface', 'Network', 'Last Seen'],
      ...hosts.map((h) => [
        h.ip, h.hostname, h.mac, h.os,
        h.ports.join(';'), String(h.online),
        h.interface, h.network, h.last_seen,
      ]),
    ]
    const csv = rows.map((r) => r.map((c) => `"${c}"`).join(',')).join('\n')
    const a = document.createElement('a')
    a.href = 'data:text/csv;charset=utf-8,' + encodeURIComponent(csv)
    a.download = 'neta-hosts.csv'
    a.click()
  }

  const btnBase = 'flex items-center gap-1.5 px-3 py-1.5 rounded text-sm font-medium transition-colors disabled:opacity-50'
  const scanBtn = `${btnBase} bg-blue-600 hover:bg-blue-700 text-white`
  const tabBtn = (active: boolean) =>
    `${btnBase} ${active ? 'bg-zinc-200 dark:bg-zinc-700' : 'hover:bg-zinc-100 dark:hover:bg-zinc-800'} text-zinc-700 dark:text-zinc-300`

  return (
    <header className="flex flex-wrap items-center gap-2 px-4 py-2 border-b border-zinc-200 dark:border-zinc-800 bg-white dark:bg-zinc-900">
      <span className="text-lg font-bold text-blue-500 mr-2">neta</span>

      {/* scan buttons */}
      <button className={scanBtn} disabled={scanning} onClick={() => triggerScan('fast')}>
        <Wifi size={14} /> Fast
      </button>
      <button className={scanBtn} disabled={scanning} onClick={() => triggerScan('docker')}>
        <Container size={14} /> Docker
      </button>
      <button className={scanBtn} disabled={scanning} onClick={() => triggerScan('deep')}>
        <ScanSearch size={14} /> Deep
      </button>
      {scanning && (
        <span className="text-xs text-zinc-500 dark:text-zinc-400 animate-pulse">
          scanning ({scanStatus.mode})…
        </span>
      )}

      <div className="flex-1" />

      {/* search */}
      <input
        type="search"
        placeholder="filter by IP / hostname / port"
        value={search}
        onChange={(e) => onSearch(e.target.value)}
        className="px-3 py-1 text-sm rounded border border-zinc-300 dark:border-zinc-700 bg-white dark:bg-zinc-800 text-zinc-900 dark:text-zinc-100 w-52 focus:outline-none focus:ring-1 focus:ring-blue-500"
      />

      {/* tab toggle */}
      <div className="flex rounded overflow-hidden border border-zinc-200 dark:border-zinc-700">
        <button className={tabBtn(activeTab === 'graph')} onClick={() => onTabChange('graph')}>Graph</button>
        <button className={tabBtn(activeTab === 'table')} onClick={() => onTabChange('table')}>Table</button>
      </div>

      {/* layout (graph only) */}
      {activeTab === 'graph' && (
        <select
          value={layout}
          onChange={(e) => onLayoutChange(e.target.value as 'force' | 'hierarchical' | 'circular')}
          className="text-sm px-2 py-1 rounded border border-zinc-200 dark:border-zinc-700 bg-white dark:bg-zinc-800 text-zinc-700 dark:text-zinc-300"
        >
          <option value="force">Force</option>
          <option value="hierarchical">Hierarchical</option>
          <option value="circular">Circular</option>
        </select>
      )}

      {/* export */}
      <button className={`${btnBase} text-zinc-600 dark:text-zinc-400 hover:bg-zinc-100 dark:hover:bg-zinc-800`} onClick={exportCSV}>
        <Download size={14} />
      </button>

      {/* dark toggle */}
      <button
        className={`${btnBase} text-zinc-600 dark:text-zinc-400 hover:bg-zinc-100 dark:hover:bg-zinc-800`}
        onClick={onDarkToggle}
      >
        {darkMode ? <Sun size={14} /> : <Moon size={14} />}
      </button>
    </header>
  )
}
