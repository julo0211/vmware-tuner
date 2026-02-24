package tuner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScanLog(t *testing.T) {
	// Create a temporary directory
	tempDir, err := os.MkdirTemp("", "logdoctor_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create a dummy log file
	logContent := `Jan 1 00:00:01 host kernel: [    0.000000] Normal line
Jan 1 00:00:02 host kernel: [    1.000000] Out of memory: Kill process 123 (bad-proc)
Jan 1 00:00:03 host kernel: [    2.000000] Another normal line
Jan 1 00:00:04 host kernel: [    3.000000] segfault at 0 ip 0000000000000000 sp 0000000000000000 error 4 in lib.so
Jan 1 00:00:05 host kernel: [    4.000000] Call Trace:
Jan 1 00:00:06 host kernel: [    5.000000]  [<ffffffff81000000>] ? func+0x0/0x0
Jan 1 00:00:07 host kernel: [    6.000000] Out of memory: Kill process 456 (another-bad-proc)
Jan 1 00:00:08 host kernel: [    7.000000] Out of memory: Kill process 789 (yet-another)
Jan 1 00:00:09 host kernel: [    8.000000] Out of memory: Kill process 101 (last-one)
Jan 1 00:00:10 host kernel: [    9.000000] Out of memory: Kill process 102 (last-two)
Jan 1 00:00:11 host kernel: [   10.000000] Out of memory: Kill process 103 (last-three)
Jan 1 00:00:12 host kernel: [   11.000000] Out of memory: Kill process 104 (last-four)
Jan 1 00:00:13 host kernel: [   12.000000] Out of memory: Kill process 105 (last-five)
`
	logFile := filepath.Join(tempDir, "syslog")
	if err := os.WriteFile(logFile, []byte(logContent), 0644); err != nil {
		t.Fatalf("Failed to write log file: %v", err)
	}

	// Initialize LogDoctorTuner
	// NewLogDoctorTuner returns *LogDoctorTuner
	ld := NewLogDoctorTuner(nil)

	// Define keywords
	keywords := []string{"Out of memory", "segfault", "Call Trace", "MissingKeyword"}

	// Run ScanLog
	// This method will be added to LogDoctorTuner
	results, err := ld.ScanLog(logFile, keywords)
	if err != nil {
		t.Fatalf("ScanLog failed: %v", err)
	}

	// Verify "Out of memory" matches (should be last 5)
	oomMatches, ok := results["Out of memory"]
	if !ok {
		t.Error("Expected matches for 'Out of memory', got none")
	} else {
		if len(oomMatches) != 5 {
			t.Errorf("Expected 5 matches for 'Out of memory', got %d", len(oomMatches))
		}
		// Check that we got the last 5
		lastMatch := oomMatches[len(oomMatches)-1]
		if !strings.Contains(lastMatch, "last-five") {
			t.Errorf("Expected last match to contain 'last-five', got: %s", lastMatch)
		}
		firstMatch := oomMatches[0]
		// The matches should be: last-one, last-two, last-three, last-four, last-five
		if !strings.Contains(firstMatch, "last-one") {
			t.Errorf("Expected first retained match to contain 'last-one', got: %s", firstMatch)
		}
	}

	// Verify "segfault" matches
	segMatches, ok := results["segfault"]
	if !ok {
		t.Error("Expected matches for 'segfault', got none")
	} else {
		if len(segMatches) != 1 {
			t.Errorf("Expected 1 match for 'segfault', got %d", len(segMatches))
		}
	}

	// Verify "MissingKeyword" matches
	if _, ok := results["MissingKeyword"]; ok {
		t.Error("Expected no matches for 'MissingKeyword', but got some")
	}
}
