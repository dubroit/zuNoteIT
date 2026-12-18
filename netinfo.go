package main

import (
	"net"
	"sort"
	"strings"
)

type lanAddr struct {
	IP    string
	Iface string
}

// outboundIP asks the OS which local address it would use to reach the
// internet. Dialing UDP sends no packets; it only selects a route.
func outboundIP() string {
	c, err := net.Dial("udp4", "198.51.100.1:9")
	if err != nil {
		return ""
	}
	defer c.Close()
	if a, ok := c.LocalAddr().(*net.UDPAddr); ok {
		return a.IP.String()
	}
	return ""
}

var virtualHints = []string{"docker", "veth", "br-", "virbr", "vmnet", "vboxnet", "vethernet",
	"isatap", "teredo", "loopback", "hyper-v", "wsl", "podman", "cni", "flannel", "tun", "utun", "awdl", "llw", "bridge"}

func isVirtual(name string) bool {
	n := strings.ToLower(name)
	for _, h := range virtualHints {
		if strings.Contains(n, h) {
			return true
		}
	}
	return false
}

func isCGNAT(ip net.IP) bool {
	ip4 := ip.To4()
	return ip4 != nil && ip4[0] == 100 && ip4[1]&0xC0 == 64
}

// lanAddrs lists this computer's private IPv4 addresses, most likely first.
func lanAddrs() []lanAddr {
	primary := outboundIP()
	ifs, _ := net.Interfaces()
	var out []lanAddr
	for _, ifc := range ifs {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 || isVirtual(ifc.Name) {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			n, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip4 := n.IP.To4()
			if ip4 == nil || ip4.IsLinkLocalUnicast() || (!ip4.IsPrivate() && !isCGNAT(ip4)) {
				continue
			}
			out = append(out, lanAddr{IP: ip4.String(), Iface: ifc.Name})
		}
	}
	rank := func(a lanAddr) int {
		switch {
		case a.IP == primary:
			return 0
		case strings.HasPrefix(a.IP, "192.168."):
			return 1
		case strings.HasPrefix(a.IP, "10."):
			return 2
		case strings.HasPrefix(a.IP, "172."):
			return 3
		}
		return 4
	}
	sort.SliceStable(out, func(i, j int) bool { return rank(out[i]) < rank(out[j]) })
	return out
}
