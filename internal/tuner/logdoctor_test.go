package tuner

import (
	"os"
	"strings"
	"testing"
)

func TestScanLogFile(t *testing.T) {
	// Create a temporary file
	file, err := os.CreateTemp("", "test_log")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(file.Name())

	content := `
Jan 01 00:00:00 server info: Normal operation
Jan 01 00:00:01 server error: Out of memory: Kill process 123
Jan 01 00:00:02 server info: Still running
Jan 01 00:00:03 server error: Out of memory: Kill process 124
Jan 01 00:00:04 server error: Out of memory: Kill process 125
Jan 01 00:00:05 server error: Out of memory: Kill process 126
Jan 01 00:00:06 server error: Out of memory: Kill process 127
Jan 01 00:00:07 server error: Out of memory: Kill process 128
Jan 01 00:00:08 server error: SEGFAULT at 0x0
`
	if _, err := file.WriteString(content); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	file.Close()

	ld := &LogDoctorTuner{}
	keywords := []string{"Out of memory", "segfault"}

	matches, err := ld.scanLogFile(file.Name(), keywords)
	if err != nil {
		t.Fatalf("scanLogFile failed: %v", err)
	}

	// Check "Out of memory" matches (should be limited to last 5)
	oomMatches := matches["Out of memory"]
	if len(oomMatches) != 5 {
		t.Errorf("Expected 5 matches for 'Out of memory', got %d", len(oomMatches))
	}
	// The last one should be the one at 00:00:07
	lastOOM := oomMatches[len(oomMatches)-1]
	if !strings.Contains(lastOOM, "Kill process 128") {
		t.Errorf("Expected last match to contain 'Kill process 128', got: %s", lastOOM)
	}

	// Check "segfault" matches (should find 1, case insensitive)
	segMatches := matches["segfault"]
	if len(segMatches) != 1 {
		t.Errorf("Expected 1 match for 'segfault', got %d", len(segMatches))
	}
}
