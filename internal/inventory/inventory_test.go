package inventory

import (
	"slices"
	"testing"

	"github.com/catnet-io/engine/pkg/results"
)

func TestNewHostNamesServicesAndVendor(t *testing.T) {
	host := NewHost(results.DeviceInfo{
		IP: "192.168.1.12", MAC: "00:11:32:aa:bb:cc", OpenPorts: []int{445, 22, 49152},
	})

	if host.Vendor != "Synology" {
		t.Errorf("Vendor = %q, want Synology", host.Vendor)
	}
	if len(host.Services) != 3 {
		t.Fatalf("got %d services, want 3", len(host.Services))
	}
	ssh, smb, unknown := host.Services[0], host.Services[1], host.Services[2]
	if ssh.Name != "SSH" || ssh.Sensitive != "" {
		t.Errorf("port 22 = %+v, want SSH, not sensitive", ssh)
	}
	if smb.Name != "SMB" || smb.Sensitive == "" {
		t.Errorf("port 445 = %+v, want SMB with a reason", smb)
	}
	if unknown.Port != 49152 || unknown.Name != "" {
		t.Errorf("port 49152 = %+v, want no name", unknown)
	}
}

func TestNewHostKeepsVendorFromEngine(t *testing.T) {
	host := NewHost(results.DeviceInfo{MAC: "00:11:32:aa:bb:cc", Vendor: "Acme"})
	if host.Vendor != "Acme" {
		t.Errorf("Vendor = %q, want Acme", host.Vendor)
	}
}

func TestServicesIsNeverNil(t *testing.T) {
	if Services(nil) == nil {
		t.Error("nil would reach the interface as null instead of an empty list")
	}
}

func TestCommonPorts(t *testing.T) {
	ports := CommonPorts()
	for _, port := range QuickPorts() {
		if !slices.Contains(ports, port) {
			t.Errorf("port %d is in the quick list but not in the common one", port)
		}
	}
	for port := range sensitivePorts {
		if !slices.Contains(ports, port) {
			t.Errorf("sensitive port %d is not in the common list", port)
		}
	}
	if slices.Contains(ports, 5353) {
		t.Error("mDNS is UDP only and should not be in a TCP list")
	}
}

func TestCompareIPs(t *testing.T) {
	ips := []string{"10.0.0.10", "10.0.0.9", "9.0.0.1"}
	slices.SortFunc(ips, CompareIPs)
	if !slices.Equal(ips, []string{"9.0.0.1", "10.0.0.9", "10.0.0.10"}) {
		t.Errorf("wrong order: %v", ips)
	}
}
