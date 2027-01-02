package main

import (
	"net"
	"strings"
)

// lanIPs returns private IPv4 addresses of real LAN interfaces, best first.
// Tunnels, VPNs (e.g. Cloudflare WARP), docker and bridges are skipped.
func lanIPs() []string {
	skip := []string{"warp", "tun", "tap", "docker", "br-", "veth", "virbr", "tailscale", "wg", "zt", "vboxnet"}
	var preferred, other []string
	ifaces, _ := net.Interfaces()
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		name := strings.ToLower(ifc.Name)
		bad := false
		for _, s := range skip {
			if strings.Contains(name, s) {
				bad = true
				break
			}
		}
		if bad {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			ipn, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip := ipn.IP.To4()
			if ip == nil || !ip.IsPrivate() {
				continue
			}
			if ip[0] == 192 && ip[1] == 168 || ip[0] == 10 {
				preferred = append(preferred, ip.String())
			} else {
				other = append(other, ip.String())
			}
		}
	}
	return append(preferred, other...)
}
