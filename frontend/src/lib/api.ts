import type { Host, LogEntry, ScanStatus } from './types'

const base = '/api'

export async function getHosts(): Promise<Host[]> {
  const r = await fetch(`${base}/hosts`)
  return r.json()
}

export async function deleteHost(id: number): Promise<void> {
  await fetch(`${base}/hosts/${id}`, { method: 'DELETE' })
}

export async function triggerScan(mode: 'fast' | 'docker' | 'deep'): Promise<void> {
  await fetch(`${base}/scan`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ mode }),
  })
}

export async function getScanStatus(): Promise<ScanStatus> {
  const r = await fetch(`${base}/scan/status`)
  return r.json()
}

export async function getLogs(limit = 100): Promise<LogEntry[]> {
  const r = await fetch(`${base}/logs?limit=${limit}`)
  return r.json()
}

export async function getNetworkInfo(): Promise<{ machine_ip: string; gateway_ip: string }> {
  const r = await fetch(`${base}/network/info`)
  return r.json()
}
