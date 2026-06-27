package scanner

import (
	"context"
	"fmt"
	"net"
	"neta/internal/api"
	"neta/internal/db"
	"neta/internal/model"
	"os/exec"
	"strings"
	"time"

	dockertypes "github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	dockernetwork "github.com/docker/docker/api/types/network"
	dockerclient "github.com/docker/docker/client"
)

func DockerScan(ctx context.Context, d *db.DB, hub *api.Hub) int {
	cli, err := dockerclient.NewClientWithOpts(dockerclient.FromEnv, dockerclient.WithAPIVersionNegotiation())
	if err != nil {
		hub.Broadcast(model.WSMessage{Type: "log", Data: model.LogEntry{
			Level: "warn", Message: "docker not available: " + err.Error(), CreatedAt: time.Now(),
		}})
		return 0
	}
	defer cli.Close()

	containers, err := cli.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		hub.Broadcast(model.WSMessage{Type: "log", Data: model.LogEntry{
			Level: "warn", Message: "docker list failed: " + err.Error(), CreatedAt: time.Now(),
		}})
		return 0
	}

	hostIP := localMachineIP()
	listeners := ssListeners() // nil if ss unavailable — validation skipped

	found := 0
	for _, ctr := range containers {
		netMode := string(ctr.HostConfig.NetworkMode)

		// Host-mode containers share the host network namespace — no bridge, no container IP
		if netMode == "host" {
			h := hostModeContainer(ctr, hostIP)
			if err := d.UpsertHost(h); err == nil {
				found++
				hub.Broadcast(model.WSMessage{Type: "host_update", Data: h})
			}
			continue
		}

		mappings := portMappings(ctr)
		bindStatus := validateMappings(mappings, listeners)

		for netName, netInfo := range ctr.NetworkSettings.Networks {
			if netInfo.IPAddress == "" {
				continue
			}
			h := hostFromContainer(ctr, netName, netInfo, mappings, hostIP, netMode, bindStatus)
			if err := d.UpsertHost(h); err == nil {
				found++
				hub.Broadcast(model.WSMessage{Type: "host_update", Data: h})
			}
		}
	}
	return found
}

func hostModeContainer(ctr dockertypes.Container, hostIP string) *model.Host {
	name := strings.TrimPrefix(ctr.Names[0], "/")
	return &model.Host{
		IP:             "hm:" + ctr.ID[:8],
		Hostname:       name,
		OS:             "container",
		Ports:          []int{},
		Online:         ctr.State == "running",
		Interface:      "docker:host",
		Network:        "",
		ScanType:       "docker",
		NetworkMode:    "host",
		PortMappings:   []string{},
		DockerHostIP:   hostIP,
		ComposeProject: ctr.Labels["com.docker.compose.project"],
		PortBindStatus: "",
		LastSeen:       time.Now(),
	}
}

func portMappings(ctr dockertypes.Container) []string {
	var mappings []string
	for _, p := range ctr.Ports {
		if p.PublicPort == 0 {
			continue
		}
		ip := p.IP
		if ip == "" {
			ip = "0.0.0.0"
		}
		mappings = append(mappings, fmt.Sprintf("%s:%d→%d/%s", ip, p.PublicPort, p.PrivatePort, p.Type))
	}
	return mappings
}

// validateMappings checks each host-side binding against ss listeners.
// Returns "live" if any binding is confirmed, "stale" if none match, "" if no data.
func validateMappings(mappings []string, listeners map[string]bool) string {
	if len(mappings) == 0 || listeners == nil {
		return ""
	}
	for _, m := range mappings {
		hostPart := strings.SplitN(m, "→", 2)[0] // e.g. "0.0.0.0:8080"
		if listeners[hostPart] {
			return "live"
		}
	}
	return "stale"
}

func hostFromContainer(ctr dockertypes.Container, netName string, netInfo *dockernetwork.EndpointSettings, mappings []string, hostIP, netMode, bindStatus string) *model.Host {
	name := strings.TrimPrefix(ctr.Names[0], "/")

	// Prefer the actual subnet CIDR over the network name for consistent diamond grouping
	subnet := containerSubnet(netInfo.IPAddress, netInfo.IPPrefixLen)
	if subnet == "" {
		subnet = netName
	}

	return &model.Host{
		IP:             netInfo.IPAddress,
		MAC:            netInfo.MacAddress,
		Hostname:       name,
		OS:             "container",
		Ports:          []int{},
		Online:         ctr.State == "running",
		Interface:      "docker:" + netName,
		Network:        subnet,
		ScanType:       "docker",
		NetworkMode:    netMode,
		PortMappings:   mappings,
		PortBindStatus: bindStatus,
		DockerHostIP:   hostIP,
		ComposeProject: ctr.Labels["com.docker.compose.project"],
		LastSeen:       time.Now(),
	}
}

// containerSubnet derives the network CIDR from a container's IP and prefix length.
func containerSubnet(ip string, prefixLen int) string {
	if prefixLen <= 0 {
		return ""
	}
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return ""
	}
	ip4 := parsed.To4()
	if ip4 == nil {
		return ""
	}
	mask := net.CIDRMask(prefixLen, 32)
	return (&net.IPNet{IP: ip4.Mask(mask), Mask: mask}).String()
}

// ssListeners runs ss -tulnp and returns a set of "addr:port" strings that are listening.
// Returns nil if ss is unavailable — callers treat nil as "skip validation".
func ssListeners() map[string]bool {
	out, err := exec.Command("ss", "-tulnp").Output()
	if err != nil {
		return nil
	}
	result := make(map[string]bool)
	lines := strings.Split(string(out), "\n")
	for _, line := range lines[1:] { // skip header
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}
		result[fields[4]] = true // Local Address:Port column
	}
	return result
}

// localMachineIP returns the first non-loopback IPv4 address of this machine.
func localMachineIP() string {
	ifaces, _ := net.Interfaces()
	for _, iface := range ifaces {
		if iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagUp == 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, addr := range addrs {
			if ipnet, ok := addr.(*net.IPNet); ok {
				if ip := ipnet.IP.To4(); ip != nil {
					return ip.String()
				}
			}
		}
	}
	return ""
}
