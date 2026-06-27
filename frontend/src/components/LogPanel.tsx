import { useEffect, useRef } from 'react'
import type { LogEntry } from '../lib/types'

const levelColor: Record<string, string> = {
  info: 'text-zinc-400',
  warn: 'text-yellow-400',
  error: 'text-red-400',
}

interface Props {
  logs: LogEntry[]
}

export default function LogPanel({ logs }: Props) {
  const bottomRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [logs])

  return (
    <div className="h-40 overflow-y-auto bg-zinc-950 border-t border-zinc-800 px-4 py-2 font-mono text-xs">
      {logs.length === 0 && <p className="text-zinc-600">No logs yet.</p>}
      {logs.map((l, i) => (
        <div key={l.id ?? i} className="flex gap-2 py-0.5">
          <span className="text-zinc-600 shrink-0">
            {l.created_at ? new Date(l.created_at).toLocaleTimeString() : ''}
          </span>
          <span className={`shrink-0 uppercase text-[10px] font-bold ${levelColor[l.level] ?? 'text-zinc-400'}`}>
            {l.level}
          </span>
          <span className="text-zinc-300">{l.message}</span>
        </div>
      ))}
      <div ref={bottomRef} />
    </div>
  )
}
