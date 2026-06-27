import type { WSMessage } from './types'

type Handler = (msg: WSMessage) => void

const handlers = new Map<string, Set<Handler>>()
let socket: WebSocket | null = null
let backoff = 1000

function connect() {
  const proto = location.protocol === 'https:' ? 'wss' : 'ws'
  socket = new WebSocket(`${proto}://${location.host}/ws`)

  socket.onmessage = (e) => {
    try {
      const msg: WSMessage = JSON.parse(e.data as string)
      handlers.get(msg.type)?.forEach((h) => h(msg))
      handlers.get('*')?.forEach((h) => h(msg))
    } catch {
      // ignore malformed messages
    }
  }

  socket.onclose = () => {
    socket = null
    setTimeout(() => {
      backoff = Math.min(backoff * 2, 30000)
      connect()
    }, backoff)
  }

  socket.onopen = () => {
    backoff = 1000
  }
}

connect()

export function subscribe(type: string, handler: Handler): () => void {
  if (!handlers.has(type)) handlers.set(type, new Set())
  handlers.get(type)!.add(handler)
  return () => handlers.get(type)?.delete(handler)
}
