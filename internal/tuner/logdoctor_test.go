package tuner

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestScanLog(t *testing.T) {
	// Create a temp file
	tmpFile, err := os.CreateTemp("", "test_log_*.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	// Write content
	lines := []string{
		"Info: System started",
		"Error: Out of memory in process 123",
		"Info: Normal operation",
		"Warning: Some warning",
		"Critical: I/O error on disk sda",
		"Another line",
		"Repeat: Out of memory again",
	}
	for _, line := range lines {
		tmpFile.WriteString(line + "\n")
	}
	tmpFile.Close()

	// Setup Tuner
	ld := &LogDoctorTuner{} // Distro doesn't matter for ScanLog

	keywords := []string{"Out of memory", "I/O error"}
	matches, err := ld.ScanLog(tmpFile.Name(), keywords)
	if err != nil {
		t.Fatalf("ScanLog failed: %v", err)
	}

	// Verify "Out of memory"
	if len(matches["Out of memory"]) != 2 {
		t.Errorf("Expected 2 matches for 'Out of memory', got %d", len(matches["Out of memory"]))
	}
	if !strings.Contains(matches["Out of memory"][0], "process 123") {
		t.Errorf("First match mismatch: %s", matches["Out of memory"][0])
	}

	// Verify "I/O error"
	if len(matches["I/O error"]) != 1 {
		t.Errorf("Expected 1 match for 'I/O error', got %d", len(matches["I/O error"]))
	}
}

func TestScanLog_Limit5(t *testing.T) {
	// Test that it keeps only last 5 lines
	tmpFile, err := os.CreateTemp("", "test_log_limit_*.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	for i := 0; i < 10; i++ {
		tmpFile.WriteString(fmt.Sprintf("Error line %d: Out of memory\n", i))
	}
	tmpFile.Close()

	ld := &LogDoctorTuner{}
	matches, err := ld.ScanLog(tmpFile.Name(), []string{"Out of memory"})
	if err != nil {
		t.Fatal(err)
	}

	lines := matches["Out of memory"]
	if len(lines) != 5 {
		t.Errorf("Expected 5 lines, got %d", len(lines))
	}

	// Check if it's the LAST 5
	if !strings.Contains(lines[0], "Error line 5") {
		t.Errorf("Expected start at line 5, got: %s", lines[0])
	}
	if !strings.Contains(lines[4], "Error line 9") {
		t.Errorf("Expected end at line 9, got: %s", lines[4])
	}
}
