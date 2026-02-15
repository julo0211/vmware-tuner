package tuner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScanLogFile(t *testing.T) {
	// Create temporary log file
	tempDir, err := os.MkdirTemp("", "logdoctor_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	logFile := filepath.Join(tempDir, "syslog")
	content := []string{
		"Oct 10 10:00:00 host kernel: [    0.000000] Linux version 5.10.0-8-amd64",
		"Oct 10 10:00:01 host kernel: [    1.000000] Normal boot log",
		"Oct 10 10:00:02 host kernel: [    2.000000] Out of memory: Kill process 123 (bad-app)",
		"Oct 10 10:00:03 host kernel: [    3.000000] Another normal line",
		"Oct 10 10:00:04 host kernel: [    4.000000] I/O error on dev sda",
		"Oct 10 10:00:05 host kernel: [    5.000000] Call Trace:",
		"Oct 10 10:00:06 host kernel: [    6.000000]  [<ffffffff>] func+0x10/0x20",
		"Oct 10 10:00:07 host kernel: [    7.000000] soft lockup - CPU#1 stuck for 22s!",
		"Oct 10 10:00:08 host kernel: [    8.000000] segfault at 0 ip ...",
		"Oct 10 10:00:09 host kernel: [    9.000000] EXT4-fs error (device sda1): ...",
		"Oct 10 10:00:10 host kernel: [   10.000000] XFS_WANT_CORRUPT at ...",
		// Add more "Out of memory" lines to test limit of 5
		"Oct 10 10:00:11 host kernel: [   11.000000] Out of memory 2",
		"Oct 10 10:00:12 host kernel: [   12.000000] Out of memory 3",
		"Oct 10 10:00:13 host kernel: [   13.000000] Out of memory 4",
		"Oct 10 10:00:14 host kernel: [   14.000000] Out of memory 5",
		"Oct 10 10:00:15 host kernel: [   15.000000] Out of memory 6",
	}

	if err := os.WriteFile(logFile, []byte(strings.Join(content, "\n")), 0644); err != nil {
		t.Fatalf("Failed to write log file: %v", err)
	}

	keywords := []string{
		"Out of memory",
		"Kill process",
		"I/O error",
		"SCSI error",
		"Call Trace",
		"soft lockup",
		"segfault",
		"EXT4-fs error",
		"XFS_WANT_CORRUPT",
	}

	matches, err := scanLogFile(logFile, keywords)
	if err != nil {
		t.Fatalf("scanLogFile returned error: %v", err)
	}

	// Verify specific matches
	if len(matches["I/O error"]) != 1 {
		t.Errorf("Expected 1 match for 'I/O error', got %d", len(matches["I/O error"]))
	}

	// Verify limit (Out of memory appears 1 + 5 = 6 times)
	// Lines are:
	// ... Out of memory ... (index 2)
	// ... Out of memory 2 ... (index 11)
	// ... Out of memory 3 ... (index 12)
	// ... Out of memory 4 ... (index 13)
	// ... Out of memory 5 ... (index 14)
	// ... Out of memory 6 ... (index 15)
	// Should keep last 5: 2, 3, 4, 5, 6. The first one (index 2) should be dropped.

	oomMatches := matches["Out of memory"]
	if len(oomMatches) != 5 {
		t.Errorf("Expected 5 matches for 'Out of memory', got %d", len(oomMatches))
	} else {
		// Verify the first match is NOT the very first one
		if strings.Contains(oomMatches[0], "Out of memory: Kill process") {
			t.Error("Expected first 'Out of memory' match to be dropped, but it was present")
		}
		// Verify the last match IS the last one
		if !strings.Contains(oomMatches[4], "Out of memory 6") {
			t.Error("Expected last 'Out of memory' match to be 'Out of memory 6'")
		}
	}

	// Verify case insensitivity
	// Add a line with different casing
	f, err := os.OpenFile(logFile, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatalf("Failed to open file for append: %v", err)
	}
	if _, err := f.WriteString("\nOct 10 10:00:16 host kernel: [   16.000000] SEGFAULT at 123"); err != nil {
		t.Fatalf("Failed to append to log file: %v", err)
	}
	f.Close()

	matches, err = scanLogFile(logFile, keywords)
	if err != nil {
		t.Fatalf("scanLogFile returned error: %v", err)
	}

	segfaultMatches := matches["segfault"]
	foundUpper := false
	for _, m := range segfaultMatches {
		if strings.Contains(m, "SEGFAULT") {
			foundUpper = true
			break
		}
	}
	if !foundUpper {
		t.Error("Expected to find 'SEGFAULT' (case insensitive match)")
	}
}
