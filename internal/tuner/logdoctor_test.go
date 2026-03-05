package tuner

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestScanLogFile(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "logdoctortest")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	logContent := `
Jan  1 00:00:00 localhost kernel: [    0.000000] Normal boot message
Jan  1 00:00:01 localhost kernel: [    1.000000] Some other message
Jan  1 00:00:02 localhost kernel: [    2.000000] out of memory: kill process 1234
Jan  1 00:00:03 localhost kernel: [    3.000000] Ext4-fs error on block 10
Jan  1 00:00:04 localhost kernel: [    4.000000] out of memory: kill process 1235
Jan  1 00:00:05 localhost kernel: [    5.000000] out of memory: kill process 1236
Jan  1 00:00:06 localhost kernel: [    6.000000] out of memory: kill process 1237
Jan  1 00:00:07 localhost kernel: [    7.000000] out of memory: kill process 1238
Jan  1 00:00:08 localhost kernel: [    8.000000] out of memory: kill process 1239
Jan  1 00:00:09 localhost kernel: [    9.000000] Normal log entry
`

	logPath := filepath.Join(tempDir, "syslog")
	if err := os.WriteFile(logPath, []byte(logContent), 0644); err != nil {
		t.Fatalf("Failed to write log file: %v", err)
	}

	keywords := []string{
		"Out of memory",
		"EXT4-fs error",
		"notfound",
	}

	matches, err := scanLogFile(logPath, keywords)
	if err != nil {
		t.Fatalf("scanLogFile failed: %v", err)
	}

	// Should match case-insensitively and keep last 5 matches for 'Out of memory'
	expectedOOM := []string{
		"Jan  1 00:00:04 localhost kernel: [    4.000000] out of memory: kill process 1235",
		"Jan  1 00:00:05 localhost kernel: [    5.000000] out of memory: kill process 1236",
		"Jan  1 00:00:06 localhost kernel: [    6.000000] out of memory: kill process 1237",
		"Jan  1 00:00:07 localhost kernel: [    7.000000] out of memory: kill process 1238",
		"Jan  1 00:00:08 localhost kernel: [    8.000000] out of memory: kill process 1239",
	}

	if !reflect.DeepEqual(matches["Out of memory"], expectedOOM) {
		t.Errorf("Expected OOM matches:\n%v\nGot:\n%v", expectedOOM, matches["Out of memory"])
	}

	// Should match 'EXT4-fs error' case-insensitively
	expectedExt4 := []string{
		"Jan  1 00:00:03 localhost kernel: [    3.000000] Ext4-fs error on block 10",
	}
	if !reflect.DeepEqual(matches["EXT4-fs error"], expectedExt4) {
		t.Errorf("Expected Ext4 matches:\n%v\nGot:\n%v", expectedExt4, matches["EXT4-fs error"])
	}

	// 'notfound' should not be present
	if _, ok := matches["notfound"]; ok {
		t.Errorf("Expected 'notfound' to have no matches, but got: %v", matches["notfound"])
	}
}

func TestScanLogFileEmpty(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "logdoctortest")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	logPath := filepath.Join(tempDir, "syslog_empty")
	if err := os.WriteFile(logPath, []byte(""), 0644); err != nil {
		t.Fatalf("Failed to write log file: %v", err)
	}

	keywords := []string{"error"}

	matches, err := scanLogFile(logPath, keywords)
	if err != nil {
		t.Fatalf("scanLogFile failed: %v", err)
	}

	if len(matches) != 0 {
		t.Errorf("Expected 0 matches for empty file, got %v", len(matches))
	}
}

func TestScanLogFileNotFound(t *testing.T) {
	_, err := scanLogFile("/non/existent/path/to/logfile", []string{"error"})
	if err == nil {
		t.Error("Expected error for non-existent file, got nil")
	}
}
