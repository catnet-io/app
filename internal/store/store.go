package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/catnet-io/engine/pkg/profile"
	"github.com/catnet-io/engine/pkg/results"
	_ "modernc.org/sqlite"
)

type ProfileSummary struct {
	ID      int64               `json:"id"`
	Name    string              `json:"name"`
	Profile profile.ScanProfile `json:"profile"`
}

// ScanStore defines the interface for persisting scan data.
type ScanStore interface {
	SaveScan(record ScanRecord) (int64, error)
	GetScans() ([]ScanSummary, error)
	GetScan(scanID int64) (*ScanRecord, error)
	// PreviousScan returns the last complete scan of the same target before
	// scanID, or nil if there is none.
	PreviousScan(scanID int64) (*ScanRecord, error)
	DeleteScan(scanID int64) error
	Close() error

	// Scan Profiles
	SaveProfile(name string, prof profile.ScanProfile) (int64, error)
	GetProfiles() ([]ProfileSummary, error)
	DeleteProfile(id int64) error
}

type sqliteStore struct {
	db *sql.DB
}

// ScanSummary represents a lightweight view of a historical scan.
type ScanSummary struct {
	ID        int64  `json:"id"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	Target    string `json:"target"`
	// TotalHosts is the number of addresses in the target.
	TotalHosts int `json:"total_hosts"`
	// ScannedHosts is lower than TotalHosts when the scan was stopped.
	ScannedHosts int `json:"scanned_hosts"`
	AliveHosts   int `json:"alive_hosts"`
	// Ports are the ports tested on each host. It is empty for scans saved
	// before the app recorded them.
	Ports []int `json:"ports"`
}

// Complete tells whether the scan reached every address of its target.
func (s ScanSummary) Complete() bool {
	return s.ScannedHosts >= s.TotalHosts
}

// ScanRecord is a scan with the hosts that answered.
type ScanRecord struct {
	ScanSummary
	Devices []results.DeviceInfo
}

// NewSQLiteStore initializes a SQLite database at the given path.
func NewSQLiteStore(dbPath string) (ScanStore, error) {
	var dsn string
	if dbPath != ":memory:" {
		cleanPath := filepath.Clean(dbPath)
		if !filepath.IsAbs(cleanPath) {
			return nil, fmt.Errorf("db path must be absolute: %s", dbPath)
		}
		if strings.ContainsAny(cleanPath, "?") {
			return nil, fmt.Errorf("db path must not contain '?': %s", dbPath)
		}
		if err := os.MkdirAll(filepath.Dir(cleanPath), 0700); err != nil {
			return nil, fmt.Errorf("failed to create db directory: %w", err)
		}
		dsn = cleanPath + "?_pragma=foreign_keys(1)"
	} else {
		dsn = ":memory:?_pragma=foreign_keys(1)"
	}

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open sqlite database: %w", err)
	}

	// One connection keeps transactions simple and makes ":memory:" a single database.
	db.SetMaxOpenConns(1)

	store := &sqliteStore{db: db}
	if err := store.initSchema(); err != nil {
		db.Close()
		return nil, err
	}

	return store, nil
}

func (s *sqliteStore) initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS scans (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		start_time DATETIME,
		end_time DATETIME,
		target TEXT,
		total_hosts INTEGER,
		alive_hosts INTEGER
	);

	CREATE TABLE IF NOT EXISTS devices (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		scan_id INTEGER,
		ip TEXT,
		hostname TEXT,
		mac TEXT,
		open_ports TEXT, -- JSON array of ints
		is_alive BOOLEAN,
		FOREIGN KEY(scan_id) REFERENCES scans(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS scan_profiles (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT UNIQUE,
		concurrency INTEGER,
		timeout_ms INTEGER,
		default_ports TEXT -- JSON array of ints
	);
	`
	_, err := s.db.Exec(schema)
	if err != nil {
		return fmt.Errorf("failed to initialize schema: %w", err)
	}
	return s.migrate()
}

// migrate adds the columns that databases created by older versions lack.
func (s *sqliteStore) migrate() error {
	var migrated bool
	err := s.db.QueryRow(`SELECT COUNT(*) > 0 FROM pragma_table_info('scans') WHERE name = 'scanned_hosts'`).Scan(&migrated)
	if err != nil {
		return fmt.Errorf("failed to read schema: %w", err)
	}
	if migrated {
		return nil
	}

	// Older versions saved one device per address reached, dead or alive.
	_, err = s.db.Exec(`
	BEGIN;
	ALTER TABLE scans ADD COLUMN ports TEXT NOT NULL DEFAULT '[]'; -- JSON array of ints
	ALTER TABLE scans ADD COLUMN scanned_hosts INTEGER NOT NULL DEFAULT 0;
	UPDATE scans SET scanned_hosts = (SELECT COUNT(*) FROM devices WHERE devices.scan_id = scans.id);
	COMMIT;`)
	if err != nil {
		return fmt.Errorf("failed to migrate schema: %w", err)
	}
	return nil
}

func (s *sqliteStore) Close() error {
	return s.db.Close()
}
