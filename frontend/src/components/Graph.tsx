import { useEffect, useRef, useMemo } from 'react'
import { Network } from 'vis-network'
import { DataSet } from 'vis-data'
import type { Host } from '../lib/types'

interface Props {
  hosts: Host[]
  search: string
  layout: 'force' | 'hierarchical' | 'circular'
  gatewayIP?: string
}

const COLOR_ONLINE = '#22c55e'
const COLOR_OFFLINE = '#ef4444'
const COLOR_UNKNOWN = '#6b7280'

function hostColor(h: Host) {
  if (h.online) return COLOR_ONLINE
  if (h.last_seen) return COLOR_OFFLINE
  return COLOR_UNKNOWN
}

// Port exposure border color — only for bridge containers with published ports.
// This replaces the old direct container→host edge. Topology is container→bridge→host;
// the border encodes whether the host's iptables DNAT is world-exposed or restricted.
function exposureBorder(h: Host): string | null {
  if (h.scan_type !== 'docker' || h.network_mode === 'host' || !h.port_mappings?.length) return null
  if (h.port_bind_status === 'stale') return '#6b7280'
  if (h.port_mappings.some((m) => m.startsWith('0.0.0.0:'))) return '#ef4444'  // world-exposed
  if (h.port_mappings.every((m) => m.startsWith('127.0.0.1:'))) return '#22c55e' // loopback-only
  return '#f59e0b' // specific NIC
}

function nodeColorForHost(h: Host): string | { background: string; border: string } {
  const bg = hostColor(h)
  const border = exposureBorder(h)
  return border ? { background: bg, border } : bg
}

function nodeId(ip: string) { return `h:${ip}` }
function subnetId(cidr: string) { return `s:${cidr}` }

type NodeColor = string | { background: string; border: string }

function nodeLabel(h: Host, hostMachineIPs: Set<string>): string {
  const name = h.hostname || h.ip
  if (hostMachineIPs.has(h.ip)) return `${name}\n[host]`
  if (h.scan_type === 'docker') {
    if (h.compose_project) return `${name}\n[${h.compose_project}]`
    const net = h.interface.startsWith('docker:') ? h.interface.slice(7) : (h.network_mode || 'docker')
    return `${name}\n[${net}]`
  }
  return h.hostname ? `${h.ip}\n${h.hostname}` : h.ip
}

export default function Graph({ hosts, search, layout, gatewayIP }: Props) {
  const hostMachineIPs = useMemo(
    () => new Set(hosts.filter((h) => h.docker_host_ip).map((h) => h.docker_host_ip)),
    [hosts],
  )
  const containerRef = useRef<HTMLDivElement>(null)
  const networkRef = useRef<Network | null>(null)
  const nodesRef = useRef(new DataSet<{ id: string; label: string; color: NodeColor; size: number; shape: string; font?: { color: string }; borderWidth?: number; title?: string }>())
  const edgesRef = useRef(new DataSet<{ id: string; from: string; to: string; color?: { color: string }; dashes?: boolean; width?: number; label?: string; font?: { size: number; color: string } }>())

  // init network once
  useEffect(() => {
    if (!containerRef.current) return
    networkRef.current = new Network(
      containerRef.current,
      { nodes: nodesRef.current, edges: edgesRef.current },
      {
        physics: { stabilization: { iterations: 100 } },
        nodes: { font: { size: 12, color: '#e4e4e7' } },
        edges: { color: { color: '#52525b' }, smooth: { enabled: true, type: 'dynamic', roundness: 0.5 } },
        interaction: { hover: true, tooltipDelay: 200 },
      },
    )
    return () => networkRef.current?.destroy()
  }, [])

  // update nodes/edges when hosts change
  useEffect(() => {
    const nodes = nodesRef.current
    const edges = edgesRef.current

    // collect unique subnets
    const subnets = new Set(hosts.map((h) => h.network).filter(Boolean))

    // add/update subnet nodes
    subnets.forEach((cidr) => {
      const id = subnetId(cidr)
      const node = { id, label: cidr, color: '#3b82f6', size: 30, shape: 'diamond', font: { color: '#e4e4e7' } }
      if (nodes.get(id)) nodes.update(node)
      else nodes.add(node)
    })

    // Docker bridge subnets are attached to the host machine — draw diamond → host edge.
    // This shows: bridge is hosted on this machine, not floating independently.
    const dockerSubnets = new Map<string, string>() // subnet CIDR → host IP
    hosts.forEach((h) => {
      if (h.scan_type === 'docker' && h.network_mode !== 'host' && h.docker_host_ip && h.network) {
        dockerSubnets.set(h.network, h.docker_host_ip)
      }
    })
    dockerSubnets.forEach((hostIP, subnet) => {
      const eid = `sd:${subnet}`
      const edge = { id: eid, from: subnetId(subnet), to: nodeId(hostIP), color: { color: '#3b82f6' }, width: 1, dashes: false }
      if (edges.get(eid)) edges.update(edge)
      else edges.add(edge)
    })

    // add/update host nodes
    hosts.forEach((h) => {
      const id = nodeId(h.ip)
      const isHostNet = h.network_mode === 'host'
      const label = nodeLabel(h, hostMachineIPs)
      const size = Math.min(20 + h.ports.length * 3, 60)
      const border = exposureBorder(h)
      const title = [
        `IP: ${h.ip}`,
        h.hostname && `Host: ${h.hostname}`,
        h.mac && `MAC: ${h.mac}`,
        h.os && `OS: ${h.os}`,
        h.network_mode && `Net mode: ${h.network_mode}`,
        h.ports.length && `Ports: ${h.ports.join(', ')}`,
        h.port_mappings?.length && `Mapped: ${h.port_mappings.join(', ')}`,
        h.port_bind_status && `Bind: ${h.port_bind_status}`,
        `Status: ${h.online ? 'online' : 'offline'}`,
      ].filter(Boolean).join('\n')

      const node = {
        id, label, size, shape: 'dot' as const, title,
        color: nodeColorForHost(h),
        borderWidth: border ? 2 : 1,
        font: { color: '#e4e4e7' },
      }
      if (nodes.get(id)) nodes.update(node)
      else nodes.add(node)

      // edge to subnet (host-mode containers bypass the bridge entirely)
      if (h.network && !isHostNet) {
        const eid = `e:${h.ip}`
        if (!edges.get(eid)) edges.add({ id: eid, from: nodeId(h.ip), to: subnetId(h.network) })
      }

      // Only --network host containers get a direct edge to the host node.
      // Bridge containers connect via the bridge diamond → host edge (already drawn above).
      if (isHostNet && h.docker_host_ip) {
        const eid = `pm:${h.ip}`
        const edge = {
          id: eid, from: nodeId(h.ip), to: nodeId(h.docker_host_ip),
          color: { color: '#f97316' }, dashes: false, width: 2,
          label: 'host-net', font: { size: 9, color: '#f97316' },
        }
        if (edges.get(eid)) edges.update(edge)
        else edges.add(edge)
      }
    })

    // Internet node + gateway marking
    if (gatewayIP) {
      const gwId = nodeId(gatewayIP)
      // Add gateway node if FastScan hasn't discovered it yet (common in WSL2)
      if (!nodes.get(gwId)) {
        nodes.add({ id: gwId, label: gatewayIP, color: '#f59e0b', size: 25, shape: 'dot', font: { color: '#e4e4e7' } })
      } else {
        nodes.update({ id: gwId, color: '#f59e0b', size: 25 })
      }
      // Internet node (star, indigo)
      const inetNode = { id: 'internet', label: 'Internet', color: '#6366f1', size: 35, shape: 'star' as const, font: { color: '#e4e4e7' } }
      if (nodes.get('internet')) nodes.update(inetNode)
      else nodes.add(inetNode)
      // WAN edge: Internet → gateway
      const wan = { id: 'wan', from: 'internet', to: gwId, color: { color: '#6366f1' }, width: 2, dashes: false }
      if (edges.get('wan')) edges.update(wan)
      else edges.add(wan)
    }

    // remove stale nodes and their edges
    const knownIPs = new Set(hosts.map((h) => nodeId(h.ip)))
    if (gatewayIP) knownIPs.add(nodeId(gatewayIP)) // keep gateway even if not yet in hosts
    const knownSubnets = new Set(hosts.map((h) => subnetId(h.network)).filter(Boolean))
    nodes.getIds().forEach((id) => {
      const sid = String(id)
      if (sid.startsWith('h:') && !knownIPs.has(sid)) {
        nodes.remove(id)
        edges.remove(`e:${sid.slice(2)}`)
        edges.remove(`pm:${sid.slice(2)}`)
      }
      if (sid.startsWith('s:') && !knownSubnets.has(sid)) {
        nodes.remove(id)
        edges.remove(`sd:${sid.slice(2)}`)
      }
    })
  }, [hosts, gatewayIP, hostMachineIPs])

  // apply search highlighting
  useEffect(() => {
    const q = search.toLowerCase()
    const nodes = nodesRef.current
    nodes.getIds().forEach((id) => {
      const sid = String(id)
      if (!sid.startsWith('h:')) return
      const h = hosts.find((x) => nodeId(x.ip) === sid)
      if (!h) return
      const match = !q ||
        h.ip.includes(q) ||
        h.hostname.toLowerCase().includes(q) ||
        h.ports.some((p) => String(p).includes(q))
      nodes.update({
        id: sid,
        borderWidth: match && q ? 3 : (exposureBorder(h) ? 2 : 1),
        color: match && q
          ? { background: hostColor(h), border: '#facc15' }
          : (!q ? nodeColorForHost(h) : '#3f3f46'),
      })
    })
  }, [search, hosts])

  // change layout
  useEffect(() => {
    const net = networkRef.current
    if (!net) return
    if (layout === 'hierarchical') {
      net.setOptions({ layout: { hierarchical: { enabled: true, direction: 'UD' } }, physics: { enabled: false } })
    } else if (layout === 'circular') {
      net.setOptions({ layout: { hierarchical: { enabled: false } }, physics: { enabled: false } })
      const ids = nodesRef.current.getIds()
      const n = ids.length
      ids.forEach((id, i) => {
        const angle = (2 * Math.PI * i) / n
        const r = Math.max(200, n * 25)
        net.moveNode(String(id), r * Math.cos(angle), r * Math.sin(angle))
      })
    } else {
      net.setOptions({ layout: { hierarchical: { enabled: false } }, physics: { stabilization: false, enabled: true } })
    }
  }, [layout])

  return <div ref={containerRef} className="w-full h-full bg-zinc-950" />
}
