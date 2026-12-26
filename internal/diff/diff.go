// Package diff finds what changed on a network between two scans of the same
// target.
package diff

import (
	"slices"

	"github.com/catnet-io/engine/pkg/results"

	"github.com/catnet-io/app/internal/inventory"
)

// Status says how a host changed.
type Status string

const (
	StatusNew     Status = "new"
	StatusGone    Status = "gone"
	StatusChanged Status = "changed"
)

// Snapshot is what one scan saw.
type Snapshot struct {
	// Devices are the hosts that answered.
	Devices []results.DeviceInfo
	// Ports are the ports the scan tested. Empty means unknown.
	Ports []int
	// Complete is false when the scan stopped before testing every address.
	Complete bool
}

// Change describes a host that is not the same in both scans.
type Change struct {
	Status Status              `json:"status"`
	Host   inventory.Host      `json:"host"`
	Opened []inventory.Service `json:"opened"`
	Closed []inventory.Service `json:"closed"`
}

// Compare lists what changed from before to after, in address order. It reports
// only what both scans had the chance to see: a host missing from a scan that
// was stopped is unknown, not gone, and a port that only one scan tested was
// neither opened nor closed.
func Compare(before, after Snapshot) []Change {
	oldHosts := byIP(before.Devices)
	newHosts := byIP(after.Devices)
	changes := []Change{}

	for ip, device := range newHosts {
		previous, existed := oldHosts[ip]
		if !existed {
			if before.Complete {
				changes = append(changes, newChange(StatusNew, device, nil, nil))
			}
			continue
		}
		opened := missingFrom(previous.OpenPorts, device.OpenPorts, before.Ports)
		closed := missingFrom(device.OpenPorts, previous.OpenPorts, after.Ports)
		if len(opened)+len(closed) > 0 {
			changes = append(changes, newChange(StatusChanged, device, opened, closed))
		}
	}

	if after.Complete {
		for ip, device := range oldHosts {
			if _, exists := newHosts[ip]; !exists {
				changes = append(changes, newChange(StatusGone, device, nil, nil))
			}
		}
	}

	slices.SortFunc(changes, func(a, b Change) int {
		return inventory.CompareIPs(a.Host.IP, b.Host.IP)
	})
	return changes
}

func newChange(status Status, device results.DeviceInfo, opened, closed []int) Change {
	return Change{
		Status: status,
		Host:   inventory.NewHost(device),
		Opened: inventory.Services(opened),
		Closed: inventory.Services(closed),
	}
}

func byIP(devices []results.DeviceInfo) map[string]results.DeviceInfo {
	hosts := make(map[string]results.DeviceInfo, len(devices))
	for _, device := range devices {
		if device.IsAlive {
			hosts[device.IP] = device
		}
	}
	return hosts
}

// missingFrom returns the ports of candidates that are not in ports, although
// the scan that produced ports tested them.
func missingFrom(ports, candidates, tested []int) []int {
	var missing []int
	for _, port := range candidates {
		if !slices.Contains(ports, port) && slices.Contains(tested, port) {
			missing = append(missing, port)
		}
	}
	return missing
}
