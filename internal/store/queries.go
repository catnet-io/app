package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/catnet-io/engine/pkg/profile"
	"github.com/catnet-io/engine/pkg/results"
)

const summaryColumns = `id, start_time, end_time, target, total_hosts, scanned_hosts, alive_hosts, ports`

func (s *sqliteStore) SaveScan(record ScanRecord) (int64, error) {
	start, err := time.Parse(time.RFC3339, record.StartTime)
	if err != nil {
		return 0, fmt.Errorf("invalid start time: %w", err)
	}
	end, err := time.Parse(time.RFC3339, record.EndTime)
	if err != nil {
		return 0, fmt.Errorf("invalid end time: %w", err)
	}
	scanPorts, err := encodePorts(record.Ports)
	if err != nil {
		return 0, err
	}

	tx, err := s.db.Begin()
	if err != nil {
		return 0, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.Exec(`
		INSERT INTO scans (start_time, end_time, target, total_hosts, scanned_hosts, alive_hosts, ports)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		start, end, record.Target, record.TotalHosts, record.ScannedHosts, record.AliveHosts, scanPorts,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to insert scan: %w", err)
	}

	scanID, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get scan id: %w", err)
	}

	stmt, err := tx.Prepare(`
		INSERT INTO devices (scan_id, ip, hostname, mac, open_ports, is_alive)
		VALUES (?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return 0, fmt.Errorf("failed to prepare device stmt: %w", err)
	}
	defer stmt.Close()

	for _, dev := range record.Devices {
		openPorts, err := encodePorts(dev.OpenPorts)
		if err != nil {
			return 0, err
		}
		if _, err = stmt.Exec(scanID, dev.IP, dev.Hostname, dev.MAC, openPorts, dev.IsAlive); err != nil {
			return 0, fmt.Errorf("failed to insert device: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return scanID, nil
}

func (s *sqliteStore) GetScans() ([]ScanSummary, error) {
	rows, err := s.db.Query(`SELECT ` + summaryColumns + ` FROM scans ORDER BY id DESC`)
	if err != nil {
		return nil, fmt.Errorf("failed to query scans: %w", err)
	}
	defer rows.Close()

	summaries := []ScanSummary{}
	for rows.Next() {
		summary, err := readSummary(rows)
		if err != nil {
			return nil, err
		}
		summaries = append(summaries, summary)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}
	return summaries, nil
}

func (s *sqliteStore) GetScan(scanID int64) (*ScanRecord, error) {
	summary, err := readSummary(s.db.QueryRow(`SELECT `+summaryColumns+` FROM scans WHERE id = ?`, scanID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("scan not found")
	} else if err != nil {
		return nil, err
	}

	devices, err := s.aliveDevices(scanID)
	if err != nil {
		return nil, err
	}
	return &ScanRecord{ScanSummary: summary, Devices: devices}, nil
}

func (s *sqliteStore) PreviousScan(scanID int64) (*ScanRecord, error) {
	var previousID int64
	err := s.db.QueryRow(`
		SELECT previous.id FROM scans AS previous
		JOIN scans AS current ON current.id = ? AND previous.target = current.target
		WHERE previous.id < current.id AND previous.scanned_hosts >= previous.total_hosts
		ORDER BY previous.id DESC LIMIT 1`, scanID).Scan(&previousID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, fmt.Errorf("failed to query previous scan: %w", err)
	}
	return s.GetScan(previousID)
}

func (s *sqliteStore) aliveDevices(scanID int64) ([]results.DeviceInfo, error) {
	rows, err := s.db.Query(`SELECT ip, hostname, mac, open_ports FROM devices WHERE scan_id = ? AND is_alive`, scanID)
	if err != nil {
		return nil, fmt.Errorf("failed to query devices: %w", err)
	}
	defer rows.Close()

	devices := []results.DeviceInfo{}
	for rows.Next() {
		dev := results.DeviceInfo{IsAlive: true}
		var openPorts string
		if err := rows.Scan(&dev.IP, &dev.Hostname, &dev.MAC, &openPorts); err != nil {
			return nil, fmt.Errorf("failed to scan device: %w", err)
		}
		if dev.OpenPorts, err = decodePorts(openPorts); err != nil {
			return nil, err
		}
		devices = append(devices, dev)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("device row iteration error: %w", err)
	}
	return devices, nil
}

type row interface {
	Scan(dest ...any) error
}

func readSummary(r row) (ScanSummary, error) {
	var summary ScanSummary
	var start, end time.Time
	var scanPorts string
	err := r.Scan(&summary.ID, &start, &end, &summary.Target,
		&summary.TotalHosts, &summary.ScannedHosts, &summary.AliveHosts, &scanPorts)
	if err != nil {
		return summary, fmt.Errorf("failed to read scan: %w", err)
	}
	summary.StartTime = start.Format(time.RFC3339)
	summary.EndTime = end.Format(time.RFC3339)
	summary.Ports, err = decodePorts(scanPorts)
	return summary, err
}

func encodePorts(ports []int) (string, error) {
	if ports == nil {
		ports = []int{}
	}
	encoded, err := json.Marshal(ports)
	if err != nil {
		return "", fmt.Errorf("failed to encode ports: %w", err)
	}
	return string(encoded), nil
}

func decodePorts(encoded string) ([]int, error) {
	ports := []int{}
	if encoded == "" || encoded == "null" {
		return ports, nil
	}
	if err := json.Unmarshal([]byte(encoded), &ports); err != nil {
		return nil, fmt.Errorf("failed to decode ports: %w", err)
	}
	return ports, nil
}

func (s *sqliteStore) DeleteScan(scanID int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`DELETE FROM devices WHERE scan_id = ?`, scanID); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM scans WHERE id = ?`, scanID); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *sqliteStore) SaveProfile(name string, prof profile.ScanProfile) (int64, error) {
	portsJSON, err := json.Marshal(prof.DefaultPorts)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal default ports: %w", err)
	}

	res, err := s.db.Exec(`
		INSERT INTO scan_profiles (name, concurrency, timeout_ms, default_ports) 
		VALUES (?, ?, ?, ?)
		ON CONFLICT(name) DO UPDATE SET 
			concurrency=excluded.concurrency, 
			timeout_ms=excluded.timeout_ms, 
			default_ports=excluded.default_ports`,
		name, prof.Concurrency, prof.TimeoutMs, string(portsJSON),
	)
	if err != nil {
		return 0, fmt.Errorf("failed to save scan profile: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get profile id: %w", err)
	}
	return id, nil
}

func (s *sqliteStore) GetProfiles() ([]ProfileSummary, error) {
	rows, err := s.db.Query(`SELECT id, name, concurrency, timeout_ms, default_ports FROM scan_profiles ORDER BY name ASC`)
	if err != nil {
		return nil, fmt.Errorf("failed to query scan profiles: %w", err)
	}
	defer rows.Close()

	var profiles []ProfileSummary
	for rows.Next() {
		var p ProfileSummary
		var portsJSON string
		if err := rows.Scan(&p.ID, &p.Name, &p.Profile.Concurrency, &p.Profile.TimeoutMs, &portsJSON); err != nil {
			return nil, fmt.Errorf("failed to scan scan profile row: %w", err)
		}

		if portsJSON != "" && portsJSON != "null" {
			if err := json.Unmarshal([]byte(portsJSON), &p.Profile.DefaultPorts); err != nil {
				return nil, fmt.Errorf("failed to unmarshal default ports: %w", err)
			}
		}
		if p.Profile.DefaultPorts == nil {
			p.Profile.DefaultPorts = []int{}
		}

		profiles = append(profiles, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return profiles, nil
}

func (s *sqliteStore) DeleteProfile(id int64) error {
	_, err := s.db.Exec(`DELETE FROM scan_profiles WHERE id = ?`, id)
	return err
}
