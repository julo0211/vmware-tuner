package tuner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanLogFile(t *testing.T) {
	// Create a temporary log file
	tmpDir, err := os.MkdirTemp("", "tuner-logdoctor-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	logFile := filepath.Join(tmpDir, "syslog")
	content := []byte(`Feb 14 10:00:00 server kernel: [  1.234] some normal message
Feb 14 10:01:00 server kernel: [  2.345] Out of memory: Kill process 123
Feb 14 10:02:00 server kernel: [  3.456] another message
Feb 14 10:03:00 server kernel: [  4.567] kernel: EXT4-fs error (device sda1)
Feb 14 10:04:00 server kernel: [  5.678] I/O error occurred
Feb 14 10:05:00 server kernel: [  6.789] Out Of Memory: process killed
Feb 14 10:06:00 server kernel: [  7.890] more text
Feb 14 10:07:00 server kernel: [  8.901] OUT OF MEMORY
Feb 14 10:08:00 server kernel: [  9.012] out of memory 4
Feb 14 10:09:00 server kernel: [ 10.123] out of memory 5
Feb 14 10:10:00 server kernel: [ 11.234] out of memory 6
Feb 14 10:11:00 server kernel: [ 12.345] out of memory 7
`)

	if err := os.WriteFile(logFile, content, 0644); err != nil {
		t.Fatalf("Failed to write mock log file: %v", err)
	}

	keywords := []string{"Out of memory", "I/O error", "EXT4-fs error", "No match here"}

	results := scanLogFile(logFile, keywords)

	// Check "Out of memory" (case-insensitive)
	oomLines, ok := results["out of memory"]
	if !ok {
		t.Fatalf("Expected 'out of memory' to be found in results")
	}

	// Should keep only the last 5
	if len(oomLines) != 5 {
		t.Errorf("Expected 5 lines for 'out of memory', got %d", len(oomLines))
	}

	// Wait, the test input has 7 "out of memory" lines:
	// 1. [  2.345] Out of memory: Kill process 123
	// 2. [  6.789] Out Of Memory: process killed
	// 3. [  8.901] OUT OF MEMORY
	// 4. [  9.012] out of memory 4
	// 5. [ 10.123] out of memory 5
	// 6. [ 11.234] out of memory 6
	// 7. [ 12.345] out of memory 7
	// Last 5 should be 3, 4, 5, 6, 7.
	expectedLastOOM := "Feb 14 10:11:00 server kernel: [ 12.345] out of memory 7"
	if oomLines[len(oomLines)-1] != expectedLastOOM {
		t.Errorf("Expected last line to be %q, got %q", expectedLastOOM, oomLines[len(oomLines)-1])
	}

	// Check "I/O error"
	ioLines, ok := results["i/o error"]
	if !ok {
		t.Fatalf("Expected 'i/o error' to be found in results")
	}
	if len(ioLines) != 1 {
		t.Errorf("Expected 1 line for 'i/o error', got %d", len(ioLines))
	}

	// Check "EXT4-fs error"
	ext4Lines, ok := results["ext4-fs error"]
	if !ok {
		t.Fatalf("Expected 'ext4-fs error' to be found in results")
	}
	if len(ext4Lines) != 1 {
		t.Errorf("Expected 1 line for 'ext4-fs error', got %d", len(ext4Lines))
	}

	// Check non-existent keyword
	if _, ok := results["no match here"]; ok {
		t.Errorf("Expected 'no match here' to NOT be found in results")
	}
}
