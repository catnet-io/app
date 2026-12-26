package store

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/catnet-io/engine/pkg/profile"
	"github.com/catnet-io/engine/pkg/results"
)

func openTestStore(t *testing.T) ScanStore {
	t.Helper()
	db, err := NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("failed to open memory db: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func scanOf(target string, scanned, total int, devices ...results.DeviceInfo) ScanRecord {
	return ScanRecord{
		ScanSummary: ScanSummary{
			StartTime: "2026-12-01T10:00:00Z", EndTime: "2026-12-01T10:01:00Z",
			Target: target, TotalHosts: total, ScannedHosts: scanned, AliveHosts: len(devices),
			Ports: []int{22, 80},
		},
		Devices: devices,
	}
}

func save(t *testing.T, db ScanStore, record ScanRecord) int64 {
	t.Helper()
	id, err := db.SaveScan(record)
	if err != nil {
		t.Fatalf("failed to save scan: %v", err)
	}
	return id
}

func TestStore_SaveAndGet(t *testing.T) {
	db := openTestStore(t)
	id := save(t, db, scanOf("192.168.1.0/24", 254, 254,
		results.DeviceInfo{IP: "192.168.1.1", IsAlive: true, Hostname: "router", MAC: "AA:BB:CC", OpenPorts: []int{80, 443}},
		results.DeviceInfo{IP: "192.168.1.10", IsAlive: true},
	))

	scans, err := db.GetScans()
	if err != nil || len(scans) != 1 {
		t.Fatalf("GetScans() = %v, %v; want one scan", scans, err)
	}
	if !scans[0].Complete() || len(scans[0].Ports) != 2 || scans[0].StartTime != "2026-12-01T10:00:00Z" {
		t.Errorf("summary did not survive the round trip: %+v", scans[0])
	}

	record, err := db.GetScan(id)
	if err != nil {
		t.Fatalf("GetScan() failed: %v", err)
	}
	if len(record.Devices) != 2 || record.Devices[0].Hostname != "router" || len(record.Devices[0].OpenPorts) != 2 {
		t.Errorf("devices did not survive the round trip: %+v", record.Devices)
	}

	if err := db.DeleteScan(id); err != nil {
		t.Fatalf("DeleteScan() failed: %v", err)
	}
	if _, err := db.GetScan(id); err == nil {
		t.Error("GetScan() found a deleted scan")
	}
}

func TestStore_PreviousScan(t *testing.T) {
	db := openTestStore(t)
	first := save(t, db, scanOf("10.0.0.0/24", 254, 254))
	save(t, db, scanOf("10.0.0.0/24", 90, 254))
	save(t, db, scanOf("10.9.9.0/24", 254, 254))
	last := save(t, db, scanOf("10.0.0.0/24", 254, 254))

	previous, err := db.PreviousScan(last)
	if err != nil {
		t.Fatalf("PreviousScan() failed: %v", err)
	}
	if previous == nil || previous.ID != first {
		t.Errorf("got %+v, want scan %d: same target and complete", previous, first)
	}

	previous, err = db.PreviousScan(first)
	if err != nil || previous != nil {
		t.Errorf("the first scan has no previous one, got %+v, %v", previous, err)
	}
}

func TestStore_MigratesOldDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "store.db")
	old, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = old.Exec(`
		CREATE TABLE scans (id INTEGER PRIMARY KEY AUTOINCREMENT, start_time DATETIME, end_time DATETIME,
			target TEXT, total_hosts INTEGER, alive_hosts INTEGER);
		CREATE TABLE devices (id INTEGER PRIMARY KEY AUTOINCREMENT, scan_id INTEGER, ip TEXT, hostname TEXT,
			mac TEXT, open_ports TEXT, is_alive BOOLEAN);
		INSERT INTO scans VALUES (1, '2026-01-01 10:00:00+00:00', '2026-01-01 10:01:00+00:00', '10.0.0.1, 10.0.0.2', 2, 1);
		INSERT INTO devices VALUES (1, 1, '10.0.0.1', '', '', 'null', 1), (2, 1, '10.0.0.2', '', '', 'null', 0);`)
	if err != nil {
		t.Fatal(err)
	}
	old.Close()

	// The second pass proves that a migrated database opens again.
	for range 2 {
		db, err := NewSQLiteStore(path)
		if err != nil {
			t.Fatalf("failed to open an old database: %v", err)
		}
		record, err := db.GetScan(1)
		if err != nil {
			t.Fatalf("failed to read an old scan: %v", err)
		}
		if !record.Complete() || len(record.Ports) != 0 {
			t.Errorf("got %+v, want a complete scan with unknown ports", record.ScanSummary)
		}
		if len(record.Devices) != 1 {
			t.Errorf("got %d devices, want only the one that answered", len(record.Devices))
		}
		db.Close()
	}
}

func TestStore_Profiles(t *testing.T) {
	db, err := NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("failed to open memory db: %v", err)
	}
	defer db.Close()

	prof := profile.ScanProfile{
		Concurrency:  32,
		TimeoutMs:    500,
		DefaultPorts: []int{80, 443},
	}

	id, err := db.SaveProfile("Test Profile", prof)
	if err != nil {
		t.Fatalf("failed to save profile: %v", err)
	}

	if id != 1 {
		t.Errorf("expected profile id 1, got %d", id)
	}

	profiles, err := db.GetProfiles()
	if err != nil {
		t.Fatalf("failed to get profiles: %v", err)
	}
	if len(profiles) != 1 {
		t.Fatalf("expected 1 profile, got %d", len(profiles))
	}
	if profiles[0].Name != "Test Profile" {
		t.Errorf("expected name 'Test Profile', got %s", profiles[0].Name)
	}
	if profiles[0].Profile.Concurrency != 32 {
		t.Errorf("expected concurrency 32, got %d", profiles[0].Profile.Concurrency)
	}

	err = db.DeleteProfile(id)
	if err != nil {
		t.Fatalf("failed to delete profile: %v", err)
	}

	profiles, err = db.GetProfiles()
	if err != nil {
		t.Fatalf("failed to get profiles: %v", err)
	}
	if len(profiles) != 0 {
		t.Errorf("expected 0 profiles after deletion, got %d", len(profiles))
	}
}
