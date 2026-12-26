package handlers

import (
	"fmt"
	"net"
	"time"

	"github.com/catnet-io/engine/pkg/scan"

	"github.com/catnet-io/app/internal/inventory"
)

const (
	pingTimeoutMs = 1000
	portTimeoutMs = 500
)

// HostCheck is the state of one host at one moment.
type HostCheck struct {
	Time     string              `json:"time"`
	Pings    bool                `json:"pings"`
	Services []inventory.Service `json:"services"`
}

// CheckHost pings a host and tests all the common ports on it. The result is
// not saved to the history.
func (a *AppHandlers) CheckHost(ip string) (*HostCheck, error) {
	if net.ParseIP(ip) == nil {
		return nil, fmt.Errorf("%q is not an IP address", ip)
	}
	return &HostCheck{
		Time:     time.Now().Format(time.RFC3339),
		Pings:    scan.Ping(a.ctx, ip, pingTimeoutMs),
		Services: inventory.Services(scan.ScanPorts(a.ctx, ip, inventory.CommonPorts(), portTimeoutMs)),
	}, nil
}
