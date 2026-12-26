package diff

import (
	"testing"

	"github.com/catnet-io/engine/pkg/results"
)

var testedPorts = []int{22, 80, 443, 8080}

func up(ip string, ports ...int) results.DeviceInfo {
	return results.DeviceInfo{IP: ip, IsAlive: true, OpenPorts: ports}
}

func complete(devices ...results.DeviceInfo) Snapshot {
	return Snapshot{Devices: devices, Ports: testedPorts, Complete: true}
}

func TestCompare(t *testing.T) {
	before := complete(up("192.168.1.1", 80, 443), up("192.168.1.5", 22), up("192.168.1.10", 8080))
	after := complete(up("192.168.1.1", 80, 443), up("192.168.1.10", 80), up("192.168.1.9"))

	changes := Compare(before, after)

	want := []struct {
		ip     string
		status Status
	}{
		{"192.168.1.5", StatusGone},
		{"192.168.1.9", StatusNew},
		{"192.168.1.10", StatusChanged},
	}
	if len(changes) != len(want) {
		t.Fatalf("got %d changes, want %d: %+v", len(changes), len(want), changes)
	}
	for i, w := range want {
		if changes[i].Host.IP != w.ip || changes[i].Status != w.status {
			t.Errorf("change %d = %s %s, want %s %s",
				i, changes[i].Host.IP, changes[i].Status, w.ip, w.status)
		}
	}
	changed := changes[2]
	if len(changed.Opened) != 1 || changed.Opened[0].Port != 80 {
		t.Errorf("Opened = %+v, want port 80", changed.Opened)
	}
	if len(changed.Closed) != 1 || changed.Closed[0].Port != 8080 {
		t.Errorf("Closed = %+v, want port 8080", changed.Closed)
	}
}

func TestCompareIgnoresHostsThatNeverAnswered(t *testing.T) {
	dead := results.DeviceInfo{IP: "192.168.1.7"}
	if changes := Compare(complete(dead), complete()); len(changes) != 0 {
		t.Errorf("a silent address is not gone: %+v", changes)
	}
	if changes := Compare(complete(), complete(dead)); len(changes) != 0 {
		t.Errorf("a silent address is not new: %+v", changes)
	}
}

func TestCompareWithStoppedScans(t *testing.T) {
	stopped := Snapshot{Ports: testedPorts}
	full := complete(up("192.168.1.1"))

	if changes := Compare(full, stopped); len(changes) != 0 {
		t.Errorf("a host the stopped scan did not reach is not gone: %+v", changes)
	}
	if changes := Compare(stopped, full); len(changes) != 0 {
		t.Errorf("a host the stopped scan did not reach is not new: %+v", changes)
	}
}

func TestCompareIgnoresPortsOnlyOneScanTested(t *testing.T) {
	quick := Snapshot{Devices: []results.DeviceInfo{up("10.0.0.1", 22)}, Ports: []int{22}, Complete: true}
	common := complete(up("10.0.0.1", 22, 8080))

	if changes := Compare(quick, common); len(changes) != 0 {
		t.Errorf("port 8080 was not tested before, so it is not new: %+v", changes)
	}
	if changes := Compare(common, quick); len(changes) != 0 {
		t.Errorf("port 8080 was not tested after, so it is not closed: %+v", changes)
	}
}

func TestCompareWithoutChangesIsNotNil(t *testing.T) {
	if Compare(complete(), complete()) == nil {
		t.Error("nil would reach the interface as null instead of an empty list")
	}
}
