package handlers

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/catnet-io/engine/pkg/coreerr"
	"github.com/catnet-io/engine/pkg/events"
	"github.com/catnet-io/engine/pkg/profile"
	"github.com/catnet-io/engine/pkg/results"

	"github.com/catnet-io/app/internal/diff"
	"github.com/catnet-io/app/internal/inventory"
	"github.com/catnet-io/app/internal/store"
)

// fakeEngine answers for the hosts it has and reports the other addresses as
// silent, like the real engine.
type fakeEngine struct {
	hosts   map[string][]int
	profile profile.ScanProfile
	// beforeHost runs before the result of each address.
	beforeHost func(ip string)
	err        error
}

func (f *fakeEngine) ScanStream(ctx context.Context, ips []string, cfg profile.ScanProfile, out chan<- events.Event) error {
	f.profile = cfg
	out <- events.Event{Type: events.ScanStarted}
	for _, ip := range slices.Backward(ips) {
		if f.beforeHost != nil {
			f.beforeHost(ip)
		}
		ports, alive := f.hosts[ip]
		out <- events.Event{Type: events.HostDiscovered, Data: events.HostDiscoveredData{
			Host: results.HostResult{IP: ip, Alive: alive, OpenPorts: ports},
		}}
	}
	if ctx.Err() != nil {
		return coreerr.ErrCancelled
	}
	return f.err
}

type emitted struct {
	name string
	data any
}

func newTestHandlers(t *testing.T, engine *fakeEngine) (*AppHandlers, *[]emitted) {
	t.Helper()
	db, err := store.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	var sent []emitted
	a := NewAppHandlers()
	a.engine = engine
	a.store = db
	a.emit = func(name string, data ...any) { sent = append(sent, emitted{name, data[0]}) }
	return a, &sent
}

func scanLab(t *testing.T, a *AppHandlers) *ScanDetails {
	t.Helper()
	details, err := a.StartScan(" 10.0.0.0/28 ", []int{22, 80})
	if err != nil {
		t.Fatalf("StartScan() failed: %v", err)
	}
	return details
}

func TestStartScan(t *testing.T) {
	engine := &fakeEngine{hosts: map[string][]int{"10.0.0.9": {80, 22}, "10.0.0.10": nil}}
	a, sent := newTestHandlers(t, engine)

	details := scanLab(t, a)

	if !slices.Equal(engine.profile.DefaultPorts, []int{22, 80}) {
		t.Errorf("the engine received ports %v", engine.profile.DefaultPorts)
	}
	if len(details.Hosts) != 2 || details.Hosts[0].IP != "10.0.0.9" {
		t.Fatalf("got hosts %+v, want only the ones that answered, in address order", details.Hosts)
	}
	if details.Hosts[0].Services[0].Name != "SSH" {
		t.Errorf("got services %+v, want names", details.Hosts[0].Services)
	}
	summary := details.Summary
	if summary.Target != "10.0.0.0/28" || summary.AliveHosts != 2 || summary.TotalHosts != 14 || !summary.Complete() {
		t.Errorf("unexpected summary: %+v", summary)
	}

	var hosts []string
	lastProgress := 0
	for _, event := range *sent {
		switch event.name {
		case eventHost:
			hosts = append(hosts, event.data.(inventory.Host).IP)
		case eventProgress:
			lastProgress = event.data.(int)
		}
	}
	if len(hosts) != 2 {
		t.Errorf("the interface received hosts %v while scanning, want 2", hosts)
	}
	if lastProgress != 14 {
		t.Errorf("progress ended at %d, want 14", lastProgress)
	}
}

func TestStartScanComparesWithPrevious(t *testing.T) {
	engine := &fakeEngine{hosts: map[string][]int{"10.0.0.1": {22}, "10.0.0.2": nil}}
	a, _ := newTestHandlers(t, engine)

	first := scanLab(t, a)
	if first.ComparedTo != nil || len(first.Changes) != 0 {
		t.Errorf("the first scan has nothing to compare with: %+v", first)
	}

	engine.hosts = map[string][]int{"10.0.0.1": {22, 80}, "10.0.0.3": nil}
	second := scanLab(t, a)
	if second.ComparedTo == nil || second.ComparedTo.ID != first.Summary.ID {
		t.Fatalf("compared to %+v, want the first scan", second.ComparedTo)
	}
	var statuses []diff.Status
	for _, change := range second.Changes {
		statuses = append(statuses, change.Status)
	}
	if !slices.Equal(statuses, []diff.Status{diff.StatusChanged, diff.StatusGone, diff.StatusNew}) {
		t.Errorf("got changes %v", statuses)
	}

	reopened, err := a.GetScan(second.Summary.ID)
	if err != nil {
		t.Fatalf("GetScan() failed: %v", err)
	}
	if len(reopened.Hosts) != 2 || len(reopened.Changes) != 3 {
		t.Errorf("the saved scan is different: %+v", reopened)
	}
}

func TestStopScanKeepsWhatWasFound(t *testing.T) {
	engine := &fakeEngine{hosts: map[string][]int{"10.0.0.14": {22}, "10.0.0.1": {22}}}
	a, _ := newTestHandlers(t, engine)
	engine.beforeHost = func(ip string) {
		if ip == "10.0.0.5" {
			a.StopScan()
		}
	}

	details := scanLab(t, a)

	if len(details.Hosts) != 1 || details.Hosts[0].IP != "10.0.0.14" {
		t.Errorf("got %+v, want the host found before the stop", details.Hosts)
	}
	// The result before the stop may or may not be read in time to count.
	if scanned := details.Summary.ScannedHosts; scanned != 8 && scanned != 9 {
		t.Errorf("got %d addresses scanned, want 8 or 9 of 14", scanned)
	}

	engine.beforeHost = nil
	if next := scanLab(t, a); !next.Summary.Complete() {
		t.Error("a new scan should run normally after a stop")
	}
}

func TestStartScanErrors(t *testing.T) {
	engine := &fakeEngine{err: errors.New("boom")}
	a, _ := newTestHandlers(t, engine)

	if _, err := a.StartScan("not a target", nil); err == nil {
		t.Error("an invalid target should fail")
	}
	if _, err := a.StartScan("10.0.0.1", nil); err == nil {
		t.Error("an engine failure should reach the interface")
	}
	if scans, _ := a.GetScans(); len(scans) != 0 {
		t.Error("a failed scan should not be saved")
	}

	engine.err = nil
	engine.beforeHost = func(string) {
		if _, err := a.StartScan("10.0.0.2", nil); !errors.Is(err, errScanRunning) {
			t.Errorf("a second scan returned %v, want %v", err, errScanRunning)
		}
	}
	if _, err := a.StartScan("10.0.0.1", nil); err != nil {
		t.Errorf("StartScan() failed: %v", err)
	}
}

func TestScanWithoutDatabase(t *testing.T) {
	a, sent := newTestHandlers(t, &fakeEngine{hosts: map[string][]int{"10.0.0.1": {22}}})
	a.store = nil

	details := scanLab(t, a)

	if len(details.Hosts) != 1 {
		t.Errorf("got %+v, want one host", details.Hosts)
	}
	if last := (*sent)[len(*sent)-1]; last.name != eventWarning {
		t.Errorf("the person was not told that the scan was not saved: %+v", last)
	}
	if reopened, err := a.GetScan(details.Summary.ID); err != nil || len(reopened.Hosts) != 1 {
		t.Errorf("the scan was lost: %+v, %v", reopened, err)
	}
}

func TestCountTargets(t *testing.T) {
	a := NewAppHandlers()
	if count, err := a.CountTargets("192.168.1.0/24"); err != nil || count != 254 {
		t.Errorf("CountTargets() = %d, %v; want 254", count, err)
	}
	if _, err := a.CountTargets("192.168.1"); err == nil {
		t.Error("an incomplete address should fail")
	}
}
