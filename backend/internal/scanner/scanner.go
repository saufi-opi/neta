package scanner

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"neta/internal/api"
	"neta/internal/db"
	"neta/internal/model"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Manager struct {
	db     *db.DB
	hub    *api.Hub
	mu     sync.Mutex
	status model.ScanStatus
}

func NewManager(d *db.DB, hub *api.Hub) *Manager {
	return &Manager{db: d, hub: hub}
}

func (m *Manager) Run(mode string) {
	m.mu.Lock()
	if m.status.Running {
		m.mu.Unlock()
		return
	}
	m.status = model.ScanStatus{Running: true, Mode: mode, StartedAt: time.Now()}
	m.mu.Unlock()

	m.hub.Broadcast(model.WSMessage{Type: "scan_start", Data: m.status})
	m.log("info", fmt.Sprintf("scan started: %s", mode))
	_ = m.db.ClearHosts()

	ifaces := nonLoopbackInterfaces()
	var found int
	ctx := context.Background()
	switch mode {
	case "fast":
		found = FastScan(ctx, ifaces, m.db, m.hub)
	case "docker":
		found = DockerScan(ctx, m.db, m.hub)
	case "deep":
		found = DeepScan(ctx, ifaces, m.db, m.hub)
	default:
		found = FastScan(ctx, ifaces, m.db, m.hub)
	}

	m.log("info", fmt.Sprintf("scan done: %s, found %d host(s)", mode, found))
	m.hub.Broadcast(model.WSMessage{Type: "scan_done", Data: map[string]any{"found": found, "mode": mode}})

	m.mu.Lock()
	m.status.Running = false
	m.mu.Unlock()
}

func (m *Manager) Status() model.ScanStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.status
}

func (m *Manager) log(level, msg string) {
	_ = m.db.AddLog(level, msg)
	m.hub.Broadcast(model.WSMessage{Type: "log", Data: model.LogEntry{
		Level: level, Message: msg, CreatedAt: time.Now(),
	}})
}

// StartScheduler runs a fast scan every interval.
// ponytail: hardcoded, add NETA_SCAN_INTERVAL env if needed
func (m *Manager) StartScheduler(ctx context.Context, interval time.Duration) {
	go func() {
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			select {
			case <-t.C:
				m.Run("fast")
			case <-ctx.Done():
				return
			}
		}
	}()
}

type netIface struct {
	Name    string
	Network string // CIDR
}

// NetworkInfo returns this machine's LAN IP and the default gateway IP.
// In WSL2 it queries PowerShell to get the real Windows network values.
func NetworkInfo() (machineIP, gatewayIP string) {
	machineIP = localMachineIP() // docker.go, same package
	gatewayIP = linuxDefaultGateway()
	if isWSL() {
		if gw := psOut(`(Get-NetRoute -DestinationPrefix '0.0.0.0/0' | Sort-Object RouteMetric | Select-Object -First 1).NextHop`); gw != "" {
			gatewayIP = gw
		}
		if ip := psOut(`(Get-NetIPAddress -AddressFamily IPv4 | Where-Object {$_.PrefixOrigin -ne 'WellKnown' -and $_.IPAddress -notlike '169.*'} | Sort-Object InterfaceMetric | Select-Object -First 1).IPAddress`); ip != "" {
			machineIP = ip
		}
	}
	return
}

func linuxDefaultGateway() string {
	f, err := os.Open("/proc/net/route")
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Scan() // skip header
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 3 || fields[1] != "00000000" {
			continue
		}
		hex := fields[2]
		if len(hex) != 8 {
			continue
		}
		// /proc/net/route stores gateway as little-endian hex
		b := [4]byte{}
		for i := range b {
			v, _ := strconv.ParseUint(hex[i*2:i*2+2], 16, 8)
			b[i] = byte(v)
		}
		return fmt.Sprintf("%d.%d.%d.%d", b[3], b[2], b[1], b[0])
	}
	return ""
}

func isWSL() bool {
	data, _ := os.ReadFile("/proc/version")
	s := strings.ToLower(string(data))
	return strings.Contains(s, "microsoft") || strings.Contains(s, "wsl")
}

func psOut(cmd string) string {
	out, err := exec.Command("powershell.exe", "-NoProfile", "-Command", cmd).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func nonLoopbackInterfaces() []netIface {
	ifaces, _ := net.Interfaces()
	var result []netIface
	for _, iface := range ifaces {
		if iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagUp == 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, addr := range addrs {
			if ipnet, ok := addr.(*net.IPNet); ok && ipnet.IP.To4() != nil {
				// use network address (mask host bits), not host address
				network := &net.IPNet{IP: ipnet.IP.Mask(ipnet.Mask), Mask: ipnet.Mask}
				result = append(result, netIface{Name: iface.Name, Network: network.String()})
			}
		}
	}
	return result
}
