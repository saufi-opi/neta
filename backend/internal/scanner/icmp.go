package scanner

import (
	"bufio"
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"neta/internal/api"
	"neta/internal/db"
	"neta/internal/model"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

func FastScan(ctx context.Context, ifaces []netIface, d *db.DB, hub *api.Hub) int {
	var found int
	for _, iface := range ifaces {
		ips := cidrHosts(iface.Network)
		sem := make(chan struct{}, 50)
		var mu sync.Mutex
		var wg sync.WaitGroup
		for _, ip := range ips {
			select {
			case <-ctx.Done():
				return found
			default:
			}
			sem <- struct{}{}
			wg.Add(1)
			go func(ip string) {
				defer func() { <-sem; wg.Done() }()
				cmd := exec.CommandContext(ctx, "ping", "-c1", "-W1", "-q", ip)
				if err := cmd.Run(); err != nil {
					return
				}
				hostname := reverseDNS(ip)
				h := &model.Host{
					IP:        ip,
					Hostname:  hostname,
					Online:    true,
					Interface: iface.Name,
					Network:   iface.Network,
					ScanType:  "fast",
					LastSeen:  time.Now(),
					Ports:     []int{},
				}
				if err := d.UpsertHost(h); err == nil {
					mu.Lock()
					found++
					mu.Unlock()
					hub.Broadcast(model.WSMessage{Type: "host_update", Data: h})
				}
			}(ip)
		}
		wg.Wait()
		enrichMACs(d, hub, iface.Name, iface.Network)
	}
	return found
}

func enrichMACs(d *db.DB, hub *api.Hub, ifaceName, network string) {
	f, err := openARP()
	if err != nil {
		return
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	scanner.Scan() // skip header
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 4 {
			continue
		}
		ip, mac := fields[0], fields[3]
		if mac == "00:00:00:00:00:00" {
			continue
		}
		hosts, err := d.GetHosts()
		if err != nil {
			continue
		}
		for _, h := range hosts {
			if h.IP == ip {
				h.MAC = mac
				_ = d.UpsertHost(&h)
				hub.Broadcast(model.WSMessage{Type: "host_update", Data: &h})
				break
			}
		}
	}
}

func reverseDNS(ip string) string {
	names, err := net.LookupAddr(ip)
	if err != nil || len(names) == 0 {
		return ""
	}
	return strings.TrimSuffix(names[0], ".")
}

func openARP() (*os.File, error) { return os.Open("/proc/net/arp") }

// cidrHosts returns all host IPs in a CIDR (excludes network + broadcast).
func cidrHosts(cidr string) []string {
	_, ipnet, err := net.ParseCIDR(cidr)
	if err != nil {
		return nil
	}
	ones, bits := ipnet.Mask.Size()
	size := 1 << uint(bits-ones)
	if size <= 2 {
		return nil
	}
	base := binary.BigEndian.Uint32(ipnet.IP.To4())
	var ips []string
	for i := 1; i < size-1; i++ {
		b := make([]byte, 4)
		binary.BigEndian.PutUint32(b, base+uint32(i))
		ips = append(ips, fmt.Sprintf("%d.%d.%d.%d", b[0], b[1], b[2], b[3]))
	}
	return ips
}
