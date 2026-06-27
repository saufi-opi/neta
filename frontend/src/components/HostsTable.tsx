import { useState, useMemo } from 'react'
import { Trash2 } from 'lucide-react'
import type { Host } from '../lib/types'
import { deleteHost } from '../lib/api'

function hostLabel(h: Host, hostMachineIPs: Set<string>): { text: string; cls: string } {
  if (hostMachineIPs.has(h.ip)) return { text: 'host', cls: 'text-orange-300 bg-orange-900/40' }
  if (h.scan_type === 'docker') {
    if (h.compose_project) return { text: h.compose_project, cls: 'text-purple-300 bg-purple-900/40' }
    const net = h.interface.startsWith('docker:') ? h.interface.slice(7) : (h.network_mode || 'docker')
    return { text: net, cls: 'text-blue-300 bg-blue-900/40' }
  }
  return { text: 'LAN', cls: 'text-zinc-400 bg-zinc-800' }
}

interface Props {
  hosts: Host[]
  search: string
  onDeleted: (id: number) => void
}

type SortKey = keyof Pick<Host, 'ip' | 'hostname' | 'os' | 'online' | 'last_seen'>

export default function HostsTable({ hosts, search, onDeleted }: Props) {
  const [sortKey, setSortKey] = useState<SortKey>('ip')
  const [sortDir, setSortDir] = useState<'asc' | 'desc'>('asc')

  const hostMachineIPs = useMemo(
    () => new Set(hosts.filter((h) => h.docker_host_ip).map((h) => h.docker_host_ip)),
    [hosts],
  )

  const q = search.toLowerCase()
  const filtered = hosts.filter(
    (h) =>
      !q ||
      h.ip.includes(q) ||
      h.hostname.toLowerCase().includes(q) ||
      h.os.toLowerCase().includes(q) ||
      h.ports.some((p) => String(p).includes(q)),
  )

  const sorted = [...filtered].sort((a, b) => {
    const av = String(a[sortKey] ?? '')
    const bv = String(b[sortKey] ?? '')
    return sortDir === 'asc' ? av.localeCompare(bv) : bv.localeCompare(av)
  })

  function sort(key: SortKey) {
    if (key === sortKey) setSortDir((d) => (d === 'asc' ? 'desc' : 'asc'))
    else { setSortKey(key); setSortDir('asc') }
  }

  const th = (key: SortKey, label: string) => (
    <th
      key={key}
      onClick={() => sort(key)}
      className="px-3 py-2 text-left text-xs font-semibold text-zinc-400 uppercase cursor-pointer select-none hover:text-zinc-200 whitespace-nowrap"
    >
      {label} {sortKey === key ? (sortDir === 'asc' ? '↑' : '↓') : ''}
    </th>
  )

  async function handleDelete(id: number) {
    await deleteHost(id)
    onDeleted(id)
  }

  return (
    <div className="overflow-auto h-full">
      <table className="w-full text-sm text-zinc-300">
        <thead className="sticky top-0 bg-zinc-900 border-b border-zinc-800">
          <tr>
            <th className="px-3 py-2 text-left text-xs font-semibold text-zinc-400 uppercase">Type</th>
            {th('ip', 'IP')}
            {th('hostname', 'Hostname')}
            <th className="px-3 py-2 text-left text-xs font-semibold text-zinc-400 uppercase">MAC</th>
            {th('os', 'OS')}
            <th className="px-3 py-2 text-left text-xs font-semibold text-zinc-400 uppercase">Ports</th>
            <th className="px-3 py-2 text-left text-xs font-semibold text-zinc-400 uppercase">Mapped</th>
            {th('online', 'Status')}
            <th className="px-3 py-2 text-left text-xs font-semibold text-zinc-400 uppercase">Interface</th>
            <th className="px-3 py-2 text-left text-xs font-semibold text-zinc-400 uppercase">Network</th>
            {th('last_seen', 'Last Seen')}
            <th className="px-3 py-2 w-8" />
          </tr>
        </thead>
        <tbody>
          {sorted.map((h) => (
            <tr key={h.id} className="border-b border-zinc-800/50 hover:bg-zinc-800/30 transition-colors">
              <td className="px-3 py-2">
                {(() => { const l = hostLabel(h, hostMachineIPs); return <span className={`inline-block px-1.5 py-0.5 rounded text-xs font-medium ${l.cls}`}>{l.text}</span> })()}
              </td>
              <td className="px-3 py-2 font-mono">{h.ip}</td>
              <td className="px-3 py-2 text-zinc-400">{h.hostname || '—'}</td>
              <td className="px-3 py-2 font-mono text-zinc-500 text-xs">{h.mac || '—'}</td>
              <td className="px-3 py-2 text-zinc-400">{h.os || '—'}</td>
              <td className="px-3 py-2 text-zinc-400 text-xs">{h.ports.length ? h.ports.join(', ') : '—'}</td>
              <td className="px-3 py-2 text-xs">
                {h.port_mappings?.length ? h.port_mappings.map((m, i) => (
                  <span key={i} className={`inline-block mr-1 ${m.startsWith('0.0.0.0:') ? 'text-green-400' : 'text-yellow-400'}`}>{m}</span>
                )) : '—'}
              </td>
              <td className="px-3 py-2">
                <span className={`inline-flex items-center gap-1 text-xs font-medium ${h.online ? 'text-green-400' : 'text-red-400'}`}>
                  <span className={`w-1.5 h-1.5 rounded-full ${h.online ? 'bg-green-400' : 'bg-red-400'}`} />
                  {h.online ? 'online' : 'offline'}
                </span>
              </td>
              <td className="px-3 py-2 text-zinc-500 text-xs">{h.interface || '—'}</td>
              <td className="px-3 py-2 text-zinc-500 text-xs font-mono">{h.network || '—'}</td>
              <td className="px-3 py-2 text-zinc-500 text-xs">{h.last_seen ? new Date(h.last_seen).toLocaleString() : '—'}</td>
              <td className="px-3 py-2">
                <button
                  onClick={() => handleDelete(h.id)}
                  className="text-zinc-600 hover:text-red-400 transition-colors"
                >
                  <Trash2 size={13} />
                </button>
              </td>
            </tr>
          ))}
          {sorted.length === 0 && (
            <tr>
              <td colSpan={12} className="px-3 py-8 text-center text-zinc-600">
                No hosts found. Run a scan to discover your network.
              </td>
            </tr>
          )}
        </tbody>
      </table>
    </div>
  )
}
