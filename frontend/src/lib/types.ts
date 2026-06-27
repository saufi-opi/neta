export interface Host {
  id: number
  ip: string
  mac: string
  hostname: string
  os: string
  ports: number[]
  online: boolean
  interface: string
  network: string
  scan_type: string
  port_mappings: string[]   // e.g. ["0.0.0.0:8888→8888/tcp"]
  docker_host_ip: string    // non-empty for containers with port bindings
  network_mode: string      // "bridge","host","none",""
  port_bind_status: string  // "live","stale",""
  compose_project: string   // docker compose project name, if any
  last_seen: string
  created_at: string
}

export interface LogEntry {
  id: number
  level: 'info' | 'warn' | 'error'
  message: string
  created_at: string
}

export interface ScanStatus {
  running: boolean
  mode: string
  started_at?: string
}

export interface WSMessage {
  type: 'scan_start' | 'host_update' | 'scan_done' | 'log'
  data: unknown
}
