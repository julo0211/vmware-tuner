package tuner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScanLog(t *testing.T) {
	// Create temp dir
	tmpDir, err := os.MkdirTemp("", "logdoctor_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create test log file
	logFile := filepath.Join(tmpDir, "test.log")
	content := `
Jan 01 00:00:01 server kernel: Normal log line
Jan 01 00:00:02 server kernel: Out of memory: Kill process 123 (bad-app)
Jan 01 00:00:03 server kernel: Another normal line
Jan 01 00:00:04 server kernel: Out of memory: Kill process 124 (bad-app)
Jan 01 00:00:05 server kernel: Out of memory: Kill process 125 (bad-app)
Jan 01 00:00:06 server kernel: Out of memory: Kill process 126 (bad-app)
Jan 01 00:00:07 server kernel: Out of memory: Kill process 127 (bad-app)
Jan 01 00:00:08 server kernel: Out of memory: Kill process 128 (bad-app)
Jan 01 00:00:09 server kernel: I/O error on device sda
Jan 01 00:00:10 server kernel: SEGFAULT in libc.so
`
	if err := os.WriteFile(logFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to write log file: %v", err)
	}

	// Initialize Tuner
	ld := NewLogDoctorTuner(nil) // Distro not needed for ScanLog

	keywords := []string{"Out of memory", "I/O error", "segfault"}

	// Call ScanLog
	results, err := ld.ScanLog(logFile, keywords)
	if err != nil {
		t.Fatalf("ScanLog failed: %v", err)
	}

	// Verify "Out of memory" matches (should be 5, last 5)
	oomMatches, ok := results["Out of memory"]
	if !ok {
		t.Error("Expected 'Out of memory' matches, found none")
	}
	if len(oomMatches) != 5 {
		t.Errorf("Expected 5 matches for 'Out of memory', got %d", len(oomMatches))
	}
	// Check the last one is the latest (process 128)
	if len(oomMatches) > 0 && !strings.Contains(oomMatches[len(oomMatches)-1], "128") {
		t.Errorf("Expected last match to contain '128', got: %s", oomMatches[len(oomMatches)-1])
	}
	// Check the first one is NOT process 123 (should be 124)
	if len(oomMatches) > 0 && strings.Contains(oomMatches[0], "123") {
		t.Errorf("Expected first match to NOT contain '123' (should be evicted), got: %s", oomMatches[0])
	}

	// Verify "I/O error" matches (should be 1)
	ioMatches, ok := results["I/O error"]
	if !ok {
		t.Error("Expected 'I/O error' matches, found none")
	}
	if len(ioMatches) != 1 {
		t.Errorf("Expected 1 match for 'I/O error', got %d", len(ioMatches))
	}

	// Verify "segfault" matches (should be 1, case insensitive)
	segMatches, ok := results["segfault"]
	if !ok {
		t.Error("Expected 'segfault' matches, found none")
	}
	if len(segMatches) != 1 {
		t.Errorf("Expected 1 match for 'segfault', got %d", len(segMatches))
	}
}
