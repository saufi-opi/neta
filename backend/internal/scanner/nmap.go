package scanner

import (
	"context"
	"encoding/xml"
	"neta/internal/api"
	"neta/internal/db"
	"neta/internal/model"
	"os/exec"
	"time"
)

type nmapRun struct {
	Hosts []nmapHost `xml:"host"`
}

type nmapHost struct {
	Addresses []nmapAddress `xml:"address"`
	Ports     nmapPorts     `xml:"ports"`
	OS        nmapOS        `xml:"os"`
}

type nmapAddress struct {
	Addr     string `xml:"addr,attr"`
	AddrType string `xml:"addrtype,attr"`
}

type nmapPorts struct {
	Ports []nmapPort `xml:"port"`
}

type nmapPort struct {
	Protocol string    `xml:"protocol,attr"`
	PortID   int       `xml:"portid,attr"`
	State    nmapState `xml:"state"`
}

type nmapState struct {
	State string `xml:"state,attr"`
}

type nmapOS struct {
	Matches []nmapOSMatch `xml:"osmatch"`
}

type nmapOSMatch struct {
	Name string `xml:"name,attr"`
}

func DeepScan(ctx context.Context, ifaces []netIface, d *db.DB, hub *api.Hub) int {
	if _, err := exec.LookPath("nmap"); err != nil {
		hub.Broadcast(model.WSMessage{Type: "log", Data: model.LogEntry{
			Level: "warn", Message: "nmap not found, skipping deep scan", CreatedAt: time.Now(),
		}})
		return 0
	}

	found := 0
	for _, iface := range ifaces {
		hosts, err := runNmap(ctx, iface)
		if err != nil {
			continue
		}
		for _, h := range hosts {
			if err := d.UpsertHost(h); err == nil {
				found++
				hub.Broadcast(model.WSMessage{Type: "host_update", Data: h})
			}
		}
	}
	return found
}

func runNmap(ctx context.Context, iface netIface) ([]*model.Host, error) {
	out, err := exec.CommandContext(ctx, "nmap", "-sV", "--open", "-oX", "-", iface.Network).Output()
	if err != nil {
		return nil, err
	}
	var run nmapRun
	if err := xml.Unmarshal(out, &run); err != nil {
		return nil, err
	}
	var hosts []*model.Host
	for _, nh := range run.Hosts {
		h := &model.Host{
			Online:    true,
			Interface: iface.Name,
			Network:   iface.Network,
			ScanType:  "deep",
			LastSeen:  time.Now(),
			Ports:     []int{},
		}
		for _, addr := range nh.Addresses {
			switch addr.AddrType {
			case "ipv4":
				h.IP = addr.Addr
			case "mac":
				h.MAC = addr.Addr
			}
		}
		for _, p := range nh.Ports.Ports {
			if p.State.State == "open" {
				h.Ports = append(h.Ports, p.PortID)
			}
		}
		if len(nh.OS.Matches) > 0 {
			h.OS = nh.OS.Matches[0].Name
		}
		if h.IP != "" {
			h.Hostname = reverseDNS(h.IP)
			hosts = append(hosts, h)
		}
	}
	return hosts, nil
}
