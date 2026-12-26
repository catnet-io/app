// Package inventory turns raw scan results into what a person reads: who the
// host is, which services it offers and which of them deserve a second look.
package inventory

import (
	"bytes"
	"net"
	"slices"

	"github.com/catnet-io/engine/pkg/oui"
	"github.com/catnet-io/engine/pkg/profile"
	"github.com/catnet-io/engine/pkg/results"
)

const dockerAPIPort = 2375

// Service is an open TCP port. The name comes from the port number, not from
// talking to the service.
type Service struct {
	Port int `json:"port"`
	// Name is empty when the port has no well-known service.
	Name string `json:"name"`
	// Sensitive explains why the service deserves attention. It is empty for
	// the others. It is not a vulnerability report.
	Sensitive string `json:"sensitive"`
}

// Host is a device that answered the scan.
type Host struct {
	IP       string    `json:"ip"`
	Hostname string    `json:"hostname"`
	MAC      string    `json:"mac"`
	Vendor   string    `json:"vendor"`
	Services []Service `json:"services"`
}

// sensitivePorts is shared with catnet-io/tui. Keep both lists equal.
var sensitivePorts = map[int]string{
	21:            "FTP usually sends passwords and files without encryption.",
	23:            "Telnet sends everything, including passwords, without encryption.",
	139:           "Windows file sharing. Check who is allowed to connect.",
	445:           "Windows file sharing. Check who is allowed to connect.",
	1433:          "Database reachable from the network. Usually only applications need it.",
	1521:          "Database reachable from the network. Usually only applications need it.",
	dockerAPIPort: "The Docker API without encryption can give full control of the host.",
	3306:          "Database reachable from the network. Usually only applications need it.",
	3389:          "Remote desktop. Check who is allowed to connect.",
	5432:          "Database reachable from the network. Usually only applications need it.",
	5900:          "Remote screen control, often with weak or no encryption.",
	6379:          "Redis often runs without a password.",
	9200:          "Elasticsearch often runs without a password.",
	11211:         "Memcached has no password by default.",
	27017:         "Database reachable from the network. Usually only applications need it.",
}

// udpOnlyPorts have a name in the engine, but a TCP scan cannot find them.
var udpOnlyPorts = []int{67, 68, 69, 123, 137, 138, 161, 514, 5353}

// NewHost describes a device found by the engine.
func NewHost(device results.DeviceInfo) Host {
	host := Host{
		IP:       device.IP,
		Hostname: device.Hostname,
		MAC:      device.MAC,
		Vendor:   device.Vendor,
		Services: Services(device.OpenPorts),
	}
	if host.Vendor == "" {
		host.Vendor = oui.Lookup(device.MAC)
	}
	return host
}

// Services describes a list of open ports, in ascending order.
func Services(ports []int) []Service {
	sorted := slices.Sorted(slices.Values(ports))
	services := make([]Service, 0, len(sorted))
	for _, port := range slices.Compact(sorted) {
		services = append(services, Service{
			Port:      port,
			Name:      serviceName(port),
			Sensitive: sensitivePorts[port],
		})
	}
	return services
}

// QuickPorts are the engine's default ports.
func QuickPorts() []int {
	return slices.Sorted(slices.Values(profile.DefaultProfile().DefaultPorts))
}

// CommonPorts are all the TCP ports that have a well-known service.
func CommonPorts() []int {
	const lastPort = 65535
	var ports []int
	for port := 1; port <= lastPort; port++ {
		if serviceName(port) != "" && !slices.Contains(udpOnlyPorts, port) {
			ports = append(ports, port)
		}
	}
	return ports
}

// CompareIPs orders addresses by number, so that .9 comes before .10.
func CompareIPs(a, b string) int {
	return bytes.Compare(net.ParseIP(a).To16(), net.ParseIP(b).To16())
}

func serviceName(port int) string {
	if port == dockerAPIPort {
		return "Docker API"
	}
	return results.WellKnownServiceName(port)
}
