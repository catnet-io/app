package handlers

import (
	"fmt"
	"net"
	"slices"
)

// largestNetworkBits is the smallest prefix the engine accepts: 65,536 addresses.
const largestNetworkBits = 16

// Network is an IPv4 network this computer is connected to.
type Network struct {
	Interface string `json:"interface"`
	CIDR      string `json:"cidr"`
	// IP is the address of this computer on the network.
	IP string `json:"ip"`
}

// GetNetworks lists the networks this computer can scan. The one that leads to
// the internet comes first.
func (a *AppHandlers) GetNetworks() ([]Network, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("failed to list network interfaces: %w", err)
	}

	networks := []Network{}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addresses, err := iface.Addrs()
		if err != nil {
			continue // The interface went away while we were reading the list.
		}
		networks = append(networks, scannable(iface.Name, addresses)...)
	}

	main := outboundIP()
	slices.SortStableFunc(networks, func(x, y Network) int {
		switch {
		case x.IP == main && y.IP != main:
			return -1
		case y.IP == main && x.IP != main:
			return 1
		default:
			return 0
		}
	})
	return networks, nil
}

// scannable returns the networks of an interface that have an IPv4 range of a
// size the engine accepts.
func scannable(name string, addresses []net.Addr) []Network {
	const pointToPointBits = 31
	var networks []Network
	for _, address := range addresses {
		ipnet, ok := address.(*net.IPNet)
		if !ok || ipnet.IP.To4() == nil || ipnet.IP.IsLinkLocalUnicast() {
			continue
		}
		bits, _ := ipnet.Mask.Size()
		if bits < largestNetworkBits || bits >= pointToPointBits {
			continue
		}
		network := net.IPNet{IP: ipnet.IP.Mask(ipnet.Mask), Mask: ipnet.Mask}
		networks = append(networks, Network{Interface: name, CIDR: network.String(), IP: ipnet.IP.String()})
	}
	return networks
}

// outboundIP returns the address this computer uses to reach the internet, or
// an empty string. Connecting a UDP socket sends no packet.
func outboundIP() string {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return ""
	}
	defer conn.Close()
	host, _, err := net.SplitHostPort(conn.LocalAddr().String())
	if err != nil {
		return ""
	}
	return host
}
