package tuner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScanLog(t *testing.T) {
	// Create a temporary directory
	tmpDir, err := os.MkdirTemp("", "logdoctor_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a dummy log file
	logPath := filepath.Join(tmpDir, "syslog")
	content := []string{
		"Feb  1 10:00:00 server kernel: [    0.000000] Linux version 5.10.0-8-amd64",
		"Feb  1 10:01:00 server app[1234]: Normal operation",
		"Feb  1 10:02:00 server kernel: [ 100.000000] Out of memory: Kill process 123 (badapp) score 100 or sacrifice child",
		"Feb  1 10:03:00 server app[1234]: Still running",
		"Feb  1 10:04:00 server kernel: [ 200.000000] Out of memory: Kill process 456 (anotherbad) score 200",
		"Feb  1 10:05:00 server kernel: [ 300.000000] segfault at 0 ip 0000000000400000 sp 00007ffc00000000 error 4 in badapp[400000+1000]",
		"Feb  1 10:06:00 server kernel: [ 400.000000] IO error on dev sda, logical block 0",
		"Feb  1 10:07:00 server kernel: [ 500.000000] Out of memory: Kill process 789 (yetagain) score 300",
		"Feb  1 10:08:00 server kernel: [ 600.000000] Out of memory: Kill process 999 (lastone) score 400",
		"Feb  1 10:09:00 server kernel: [ 700.000000] Out of memory: Kill process 1000 (reallylast) score 500",
		"Feb  1 10:10:00 server kernel: [ 800.000000] Out of memory: Kill process 1001 (overflow) score 600",
	}

	if err := os.WriteFile(logPath, []byte(strings.Join(content, "\n")), 0644); err != nil {
		t.Fatalf("Failed to write log file: %v", err)
	}

	// Initialize Tuner
	ld := &LogDoctorTuner{}

	// Define keywords to search for
	keywords := []string{
		"Out of memory",
		"segfault",
		"IO error",
		"MissingKeyword",
	}

	// Execute ScanLog
	results, err := ld.ScanLog(logPath, keywords)
	if err != nil {
		t.Fatalf("ScanLog failed: %v", err)
	}

	// Assertions

	// Check "Out of memory" matches (should be 5, last ones)
	oomMatches, ok := results["Out of memory"]
	if !ok {
		t.Error("Expected 'Out of memory' matches, found none")
	} else {
		if len(oomMatches) != 5 {
			t.Errorf("Expected 5 matches for 'Out of memory', got %d", len(oomMatches))
		}
		// Verify the last match is the last one in the file
		lastMatch := oomMatches[len(oomMatches)-1]
		if !strings.Contains(lastMatch, "process 1001") {
			t.Errorf("Expected last match to contain 'process 1001', got: %s", lastMatch)
		}
		// Verify the first match in the result is the correct one (process 456, since 123 should be dropped)
		firstMatch := oomMatches[0]
		if !strings.Contains(firstMatch, "process 456") {
			t.Errorf("Expected first match to contain 'process 456', got: %s", firstMatch)
		}
	}

	// Check "segfault" matches (should be 1)
	segfaultMatches, ok := results["segfault"]
	if !ok {
		t.Error("Expected 'segfault' matches, found none")
	} else {
		if len(segfaultMatches) != 1 {
			t.Errorf("Expected 1 match for 'segfault', got %d", len(segfaultMatches))
		}
	}

	// Check "IO error" matches (should be 1, checking case insensitivity if implemented, currently exact match in test data but grep -i implies case insensitive)
	// My implementation should ideally support case insensitivity if the original code did (grep -i).
	// Let's assume ScanLog will handle case insensitivity or just case sensitive for now based on implementation details.
	// The original code used `grep -i`. So ScanLog should probably lower-case the line or use strings.EqualFold (but Contains is tricky).
	// If I implement `strings.Contains(strings.ToLower(line), strings.ToLower(kw))`, it works.
	// Let's test "IO error" (which is in the file as "IO error").

	ioMatches, ok := results["IO error"]
	if !ok {
		t.Error("Expected 'IO error' matches, found none")
	} else if len(ioMatches) != 1 {
		t.Errorf("Expected 1 match for 'IO error', got %d", len(ioMatches))
	}

	// Check "MissingKeyword" (should be 0)
	if _, ok := results["MissingKeyword"]; ok {
		t.Error("Expected no matches for 'MissingKeyword', but found some")
	}
}
