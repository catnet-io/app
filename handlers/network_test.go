package handlers

import (
	"net"
	"testing"
)

func address(t *testing.T, cidr string) net.Addr {
	t.Helper()
	ip, network, err := net.ParseCIDR(cidr)
	if err != nil {
		t.Fatal(err)
	}
	network.IP = ip
	return network
}

func TestScannable(t *testing.T) {
	networks := scannable("eth0", []net.Addr{
		address(t, "192.168.1.37/24"),
		address(t, "fe80::1/64"),
		address(t, "169.254.3.4/16"),
		address(t, "10.0.0.5/8"),
		address(t, "100.64.0.1/32"),
	})
	want := Network{Interface: "eth0", CIDR: "192.168.1.0/24", IP: "192.168.1.37"}
	if len(networks) != 1 || networks[0] != want {
		t.Errorf("got %+v, want only %+v", networks, want)
	}
}

func TestGetNetworks(t *testing.T) {
	networks, err := NewAppHandlers().GetNetworks()
	if err != nil {
		t.Fatal(err)
	}
	if networks == nil {
		t.Error("nil would reach the interface as null instead of an empty list")
	}
}

func TestCheckHostRejectsInvalidAddress(t *testing.T) {
	if _, err := NewAppHandlers().CheckHost("example.com"); err == nil {
		t.Error("a name is not an address")
	}
}
