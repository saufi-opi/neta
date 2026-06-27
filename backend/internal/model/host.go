package model

import "time"

type Host struct {
	ID           int64     `json:"id"`
	IP           string    `json:"ip"`
	MAC          string    `json:"mac"`
	Hostname     string    `json:"hostname"`
	OS           string    `json:"os"`
	Ports        []int     `json:"ports"`
	Online       bool      `json:"online"`
	Interface    string    `json:"interface"`
	Network      string    `json:"network"`
	ScanType     string    `json:"scan_type"`
	PortMappings   []string `json:"port_mappings"`    // e.g. ["0.0.0.0:8888→8888/tcp"]
	DockerHostIP   string   `json:"docker_host_ip"`   // set for containers with port bindings
	NetworkMode    string   `json:"network_mode"`     // "bridge","host","none",""
	PortBindStatus string   `json:"port_bind_status"` // "live","stale",""
	ComposeProject string   `json:"compose_project"`  // docker compose project name, if any
	LastSeen       time.Time `json:"last_seen"`
	CreatedAt    time.Time `json:"created_at"`
}

type LogEntry struct {
	ID        int64     `json:"id"`
	Level     string    `json:"level"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

type ScanStatus struct {
	Running   bool      `json:"running"`
	Mode      string    `json:"mode"`
	StartedAt time.Time `json:"started_at,omitempty"`
}

type WSMessage struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}
