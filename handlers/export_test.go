package handlers

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/catnet-io/engine/pkg/results"

	"github.com/catnet-io/app/internal/store"
)

func exampleRecord() *store.ScanRecord {
	return &store.ScanRecord{
		ScanSummary: store.ScanSummary{
			Target: "192.168.1.0/24", TotalHosts: 254, ScannedHosts: 254, AliveHosts: 1,
			StartTime: "2026-12-26T14:02:00Z", EndTime: "2026-12-26T14:02:09Z",
		},
		Devices: []results.DeviceInfo{
			{IP: "192.168.1.12", IsAlive: true, Hostname: "nas", MAC: "00:11:32:AA:BB:CC", OpenPorts: []int{22, 445}},
		},
	}
}

func TestEncode(t *testing.T) {
	for _, format := range []string{formatCSV, formatJSON} {
		data, err := encode(exampleRecord(), format)
		if err != nil {
			t.Fatalf("%s: %v", format, err)
		}
		for _, want := range []string{"192.168.1.12", "nas", "Synology", "445"} {
			if !strings.Contains(string(data), want) {
				t.Errorf("%s export lacks %q:\n%s", format, want, data)
			}
		}
	}
	if _, err := encode(exampleRecord(), "exe"); err == nil {
		t.Error("an unknown format should fail")
	}
}

func TestExportName(t *testing.T) {
	name := exportName(exampleRecord())
	if !strings.HasPrefix(name, "catnet-192.168.1.0-24-2026") {
		t.Errorf("exportName() = %q", name)
	}
	hostile := exampleRecord()
	hostile.Target = `../..\etc`
	if name := exportName(hostile); strings.ContainsAny(name, `/\`) {
		t.Errorf("exportName() = %q has a path separator", name)
	}
}

func TestWrite(t *testing.T) {
	dir := t.TempDir()

	path, err := write(filepath.Join(dir, "scan.csv"), ".csv", []byte("long first version"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := write(path, ".csv", []byte("second")); err != nil {
		t.Errorf("the dialog already confirmed that this file can be replaced: %v", err)
	}
	if data, _ := fs.ReadFile(os.DirFS(dir), "scan.csv"); string(data) != "second" {
		t.Errorf("file has %q", data)
	}

	if _, err := write(filepath.Join(dir, "scan"), ".csv", []byte("third")); err == nil {
		t.Error("adding the extension should not replace a file nobody agreed to replace")
	}
	if path, err := write(filepath.Join(dir, "other"), ".csv", nil); err != nil || filepath.Base(path) != "other.csv" {
		t.Errorf("write() = %q, %v; want other.csv", path, err)
	}
}
