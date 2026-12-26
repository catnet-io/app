package handlers

import (
	"errors"
	"fmt"

	"github.com/catnet-io/app/internal/diff"
	"github.com/catnet-io/app/internal/inventory"
	"github.com/catnet-io/app/internal/store"
	"github.com/catnet-io/engine/pkg/profile"
)

// unsavedScanID identifies the scan kept in memory when it was not saved.
const unsavedScanID = 0

var errNoDatabase = errors.New("the history database is not available")

// ScanDetails is everything the interface shows about a scan.
type ScanDetails struct {
	Summary store.ScanSummary `json:"summary"`
	Hosts   []inventory.Host  `json:"hosts"`
	// ComparedTo is the previous complete scan of the same target, or null.
	ComparedTo *store.ScanSummary `json:"compared_to"`
	Changes    []diff.Change      `json:"changes"`
}

// GetScans returns the history of scans, newest first.
func (a *AppHandlers) GetScans() ([]store.ScanSummary, error) {
	if a.store == nil {
		return nil, errNoDatabase
	}
	return a.store.GetScans()
}

// GetScan returns a scan from the history.
func (a *AppHandlers) GetScan(scanID int64) (*ScanDetails, error) {
	record, err := a.find(scanID)
	if err != nil {
		return nil, err
	}
	return a.describe(record)
}

// DeleteScan removes a scan from the history.
func (a *AppHandlers) DeleteScan(scanID int64) error {
	if a.store == nil {
		return errNoDatabase
	}
	return a.store.DeleteScan(scanID)
}

// SaveProfile saves a favorite scan profile
func (a *AppHandlers) SaveProfile(name string, prof profile.ScanProfile) (int64, error) {
	if a.store == nil {
		return 0, errNoDatabase
	}
	return a.store.SaveProfile(name, prof)
}

// GetProfiles retrieves all saved profiles
func (a *AppHandlers) GetProfiles() ([]store.ProfileSummary, error) {
	if a.store == nil {
		return nil, errNoDatabase
	}
	return a.store.GetProfiles()
}

// DeleteProfile deletes a saved profile
func (a *AppHandlers) DeleteProfile(id int64) error {
	if a.store == nil {
		return errNoDatabase
	}
	return a.store.DeleteProfile(id)
}

// keep saves a scan. If that is not possible, it keeps the scan in memory, so
// that the person can still see and export it.
func (a *AppHandlers) keep(record *store.ScanRecord) {
	err := errNoDatabase
	if a.store != nil {
		record.ID, err = a.store.SaveScan(*record)
	}
	if err != nil {
		a.emit(eventWarning, fmt.Sprintf("This scan was not saved to the history: %v", err))
		record.ID = unsavedScanID
		a.mu.Lock()
		a.unsaved = record
		a.mu.Unlock()
	}
}

func (a *AppHandlers) find(scanID int64) (*store.ScanRecord, error) {
	if scanID == unsavedScanID {
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.unsaved == nil {
			return nil, errors.New("scan not found")
		}
		return a.unsaved, nil
	}
	if a.store == nil {
		return nil, errNoDatabase
	}
	return a.store.GetScan(scanID)
}

func (a *AppHandlers) describe(record *store.ScanRecord) (*ScanDetails, error) {
	details := &ScanDetails{
		Summary: record.ScanSummary,
		Hosts:   make([]inventory.Host, 0, len(record.Devices)),
		Changes: []diff.Change{},
	}
	for _, device := range record.Devices {
		details.Hosts = append(details.Hosts, inventory.NewHost(device))
	}
	if a.store == nil || record.ID == unsavedScanID {
		return details, nil
	}

	previous, err := a.store.PreviousScan(record.ID)
	if err != nil {
		return nil, err
	}
	if previous != nil {
		details.ComparedTo = &previous.ScanSummary
		details.Changes = diff.Compare(snapshot(previous), snapshot(record))
	}
	return details, nil
}

func snapshot(record *store.ScanRecord) diff.Snapshot {
	return diff.Snapshot{
		Devices:  record.Devices,
		Ports:    record.Ports,
		Complete: record.Complete(),
	}
}
