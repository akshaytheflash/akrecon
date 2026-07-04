package report

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/akrecon/internal/buster"
	"github.com/akrecon/internal/scanner"
)

func TestWriteJSON(t *testing.T) {
	s := Summary{
		Target:   "https://example.com",
		Duration: "1.5s",
		ScannerResult: &scanner.Result{
			URL:        "https://example.com",
			StatusCode: 200,
			StatusText: "200 OK",
			BodySize:   1234,
		},
		BusterResults: []buster.Result{
			{URL: "https://example.com/admin", Path: "admin", StatusCode: 200},
		},
	}

	path := "test_report.json"
	defer os.Remove(path)

	err := WriteJSON(path, s)
	if err != nil {
		t.Fatalf("WriteJSON failed: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read report: %v", err)
	}

	var decoded Summary
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal report: %v", err)
	}

	if decoded.Target != "https://example.com" {
		t.Errorf("target = %q, want %q", decoded.Target, "https://example.com")
	}
	if decoded.ScannerResult.StatusCode != 200 {
		t.Errorf("status = %d, want %d", decoded.ScannerResult.StatusCode, 200)
	}
}

func TestWriteCSV(t *testing.T) {
	s := Summary{
		Target: "https://example.com",
		BusterResults: []buster.Result{
			{URL: "https://example.com/admin", Path: "admin", StatusCode: 200},
		},
	}

	path := "test_report.csv"
	defer os.Remove(path)

	err := WriteCSV(path, s)
	if err != nil {
		t.Fatalf("WriteCSV failed: %v", err)
	}

	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("failed to open report: %v", err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("failed to read CSV: %v", err)
	}

	if len(records) < 2 {
		t.Fatalf("expected at least 2 rows, got %d", len(records))
	}
	if records[0][0] != "type" {
		t.Errorf("header[0] = %q, want %q", records[0][0], "type")
	}
}

func TestWriteText(t *testing.T) {
	s := Summary{
		Target:   "https://example.com",
		Duration: "2.0s",
	}

	path := "test_report.txt"
	defer os.Remove(path)

	err := WriteText(path, s)
	if err != nil {
		t.Fatalf("WriteText failed: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read report: %v", err)
	}

	if !strings.Contains(string(data), "AkRecon Report") {
		t.Error("report missing header")
	}
	if !strings.Contains(string(data), "https://example.com") {
		t.Error("report missing target")
	}
}

func TestWriteOutputUnknownFormat(t *testing.T) {
	s := Summary{Target: "test"}
	err := WriteOutput("test.out", "unknown", s)
	if err == nil {
		t.Fatal("expected error for unknown format")
	}
}
