package handlers

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/catnet-io/engine/pkg/coreerr"
	"github.com/catnet-io/engine/pkg/events"
	"github.com/catnet-io/engine/pkg/profile"
	"github.com/catnet-io/engine/pkg/results"
	"github.com/catnet-io/engine/pkg/targets"

	"github.com/catnet-io/app/internal/inventory"
	"github.com/catnet-io/app/internal/store"
)

// Events sent while a scan runs.
const (
	eventHost     = "scan_host"     // inventory.Host, for each host that answers
	eventProgress = "scan_progress" // int, addresses tested so far
	eventWarning  = "scan_warning"  // string
)

// progressInterval limits how often a large scan redraws the interface.
const progressInterval = 100 * time.Millisecond

var errScanRunning = errors.New("a scan is already running")

// PortLists are the ready-made choices of ports to test.
type PortLists struct {
	Quick  []int `json:"quick"`
	Common []int `json:"common"`
}

// GetPortLists returns the ready-made choices of ports to test.
func (a *AppHandlers) GetPortLists() PortLists {
	return PortLists{Quick: inventory.QuickPorts(), Common: inventory.CommonPorts()}
}

// CountTargets returns how many addresses a target has, or an error that
// explains why the target is not valid.
func (a *AppHandlers) CountTargets(target string) (int, error) {
	ips, err := targets.ParseRange(target)
	return len(ips), err
}

// StartScan scans a target and returns when the scan ends or is stopped. A
// stopped scan is not an error: it returns what was found until then.
func (a *AppHandlers) StartScan(target string, ports []int) (*ScanDetails, error) {
	target = strings.TrimSpace(target)
	ips, err := targets.ParseRange(target)
	if err != nil {
		return nil, err
	}

	ctx, err := a.beginScan()
	if err != nil {
		return nil, err
	}
	defer a.endScan()

	cfg := profile.DefaultProfile()
	cfg.DefaultPorts = ports

	record := store.ScanRecord{ScanSummary: store.ScanSummary{
		Target:     target,
		TotalHosts: len(ips),
		Ports:      ports,
		StartTime:  now(),
	}}

	eventChan := make(chan events.Event)
	done := make(chan struct{})
	go func() {
		defer close(done)
		a.collect(ctx, eventChan, &record)
	}()
	err = a.engine.ScanStream(ctx, ips, cfg, eventChan)
	close(eventChan)
	<-done

	if err != nil && !errors.Is(err, coreerr.ErrCancelled) {
		return nil, fmt.Errorf("the scan failed: %w", err)
	}

	record.EndTime = now()
	record.AliveHosts = len(record.Devices)
	slices.SortFunc(record.Devices, func(x, y results.DeviceInfo) int {
		return inventory.CompareIPs(x.IP, y.IP)
	})
	a.keep(&record)
	return a.describe(&record)
}

// StopScan stops the running scan, if there is one.
func (a *AppHandlers) StopScan() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.stopScan != nil {
		a.stopScan()
	}
}

func (a *AppHandlers) beginScan() (context.Context, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.stopScan != nil {
		return nil, errScanRunning
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.stopScan = cancel
	return ctx, nil
}

func (a *AppHandlers) endScan() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.stopScan()
	a.stopScan = nil
}

// collect reads the events of a scan into record and forwards to the interface
// what it shows. Results that arrive after a stop are ignored, because the
// tests of those hosts were cut short.
func (a *AppHandlers) collect(ctx context.Context, eventChan <-chan events.Event, record *store.ScanRecord) {
	var lastProgress time.Time
	for ev := range eventChan {
		if ctx.Err() != nil {
			continue
		}
		switch data := ev.Data.(type) {
		case events.HostDiscoveredData:
			record.ScannedHosts++
			if data.Host.Alive {
				device := data.Host.ToDeviceInfo()
				record.Devices = append(record.Devices, device)
				a.emit(eventHost, inventory.NewHost(device))
			}
			if time.Since(lastProgress) >= progressInterval || record.ScannedHosts == record.TotalHosts {
				lastProgress = time.Now()
				a.emit(eventProgress, record.ScannedHosts)
			}
		case events.WarningData:
			a.emit(eventWarning, data.Message)
		}
	}
}

func now() string {
	return time.Now().Format(time.RFC3339)
}
