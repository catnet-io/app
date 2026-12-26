package handlers

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/catnet-io/engine/pkg/exporter"
	"github.com/catnet-io/engine/pkg/results"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/catnet-io/app/internal/inventory"
	"github.com/catnet-io/app/internal/store"
)

const (
	formatCSV  = "csv"
	formatJSON = "json"
)

// ExportScan asks where to save a scan and writes it as "csv" or "json". It
// returns the path of the file, or an empty string if the person gave up.
func (a *AppHandlers) ExportScan(scanID int64, format string) (string, error) {
	record, err := a.find(scanID)
	if err != nil {
		return "", err
	}
	data, err := encode(record, format)
	if err != nil {
		return "", err
	}

	extension := "." + format
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		DefaultFilename: exportName(record) + extension,
		Title:           "Export scan",
		Filters: []runtime.FileFilter{
			{DisplayName: strings.ToUpper(format) + " file", Pattern: "*" + extension},
		},
	})
	if err != nil || path == "" {
		return "", err
	}
	return write(path, extension, data)
}

func encode(record *store.ScanRecord, format string) ([]byte, error) {
	report, err := toReport(record)
	if err != nil {
		return nil, err
	}
	switch format {
	case formatCSV:
		return exporter.ExportCSV(report)
	case formatJSON:
		return exporter.ExportJSON(report)
	default:
		return nil, fmt.Errorf("unknown export format %q", format)
	}
}

func toReport(record *store.ScanRecord) (*results.ScanReport, error) {
	start, startErr := time.Parse(time.RFC3339, record.StartTime)
	end, endErr := time.Parse(time.RFC3339, record.EndTime)
	if err := errors.Join(startErr, endErr); err != nil {
		return nil, fmt.Errorf("the scan has an invalid date: %w", err)
	}

	report := results.NewScanReport()
	report.StartTime = start
	report.EndTime = end
	report.Total = record.TotalHosts
	report.Alive = record.AliveHosts
	for _, device := range record.Devices {
		device.Vendor = inventory.NewHost(device).Vendor
		report.Devices = append(report.Devices, device)
	}
	return report, nil
}

// exportName suggests a file name, such as catnet-192.168.1.0-24-20261226-1402.
func exportName(record *store.ScanRecord) string {
	target := strings.Map(func(r rune) rune {
		if r == '.' || (r >= '0' && r <= '9') {
			return r
		}
		return '-'
	}, record.Target)
	name := "catnet-" + target
	if start, err := time.Parse(time.RFC3339, record.StartTime); err == nil {
		name += start.Local().Format("-20060102-1504")
	}
	return name
}

// write saves the file at the path the person chose. Some systems return a
// path without the extension. Adding it changes the path that the dialog
// checked, so in that case an existing file is not replaced.
func write(path, extension string, data []byte) (string, error) {
	const privateFile = 0o600
	path = filepath.Clean(path)
	flags := os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	if !strings.EqualFold(filepath.Ext(path), extension) {
		path += extension
		flags = os.O_WRONLY | os.O_CREATE | os.O_EXCL
	}

	file, err := os.OpenFile(path, flags, privateFile)
	if err != nil {
		return "", err
	}
	_, writeErr := file.Write(data)
	return path, errors.Join(writeErr, file.Close())
}
