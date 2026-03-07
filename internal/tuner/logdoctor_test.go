package tuner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScanLogFile_EmptyFile(t *testing.T) {
	// Create a temp file
	tmpDir := t.TempDir()
	logFile := filepath.Join(tmpDir, "empty.log")
	if err := os.WriteFile(logFile, []byte(""), 0600); err != nil {
		t.Fatalf("Failed to create empty log file: %v", err)
	}

	keywords := []string{"error", "fail"}
	matches, err := scanLogFile(logFile, keywords)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(matches) != 0 {
		t.Errorf("Expected no matches for empty file, got %v", len(matches))
	}
}

func TestScanLogFile_NoMatches(t *testing.T) {
	tmpDir := t.TempDir()
	logFile := filepath.Join(tmpDir, "nomatch.log")
	content := "Line 1: system is running fine\nLine 2: everything is ok\n"
	if err := os.WriteFile(logFile, []byte(content), 0600); err != nil {
		t.Fatalf("Failed to create log file: %v", err)
	}

	keywords := []string{"error", "fail"}
	matches, err := scanLogFile(logFile, keywords)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(matches) != 0 {
		t.Errorf("Expected no matches, got %v", len(matches))
	}
}

func TestScanLogFile_CaseInsensitiveMatch(t *testing.T) {
	tmpDir := t.TempDir()
	logFile := filepath.Join(tmpDir, "case.log")
	content := "Line 1: Out Of Memory occurred\nLine 2: some random log\nLine 3: out of memory again\n"
	if err := os.WriteFile(logFile, []byte(content), 0600); err != nil {
		t.Fatalf("Failed to create log file: %v", err)
	}

	keywords := []string{"Out of memory"}
	matches, err := scanLogFile(logFile, keywords)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(matches) != 1 {
		t.Fatalf("Expected 1 keyword match, got %v", len(matches))
	}

	lines := matches["Out of memory"]
	if len(lines) != 2 {
		t.Errorf("Expected 2 matching lines, got %v", len(lines))
	}
	if !strings.Contains(lines[0], "Out Of Memory occurred") {
		t.Errorf("Unexpected line matched: %s", lines[0])
	}
	if !strings.Contains(lines[1], "out of memory again") {
		t.Errorf("Unexpected line matched: %s", lines[1])
	}
}

func TestScanLogFile_Max5Matches(t *testing.T) {
	tmpDir := t.TempDir()
	logFile := filepath.Join(tmpDir, "max5.log")

	// Write 10 lines with the keyword "fail"
	var sb strings.Builder
	for i := 1; i <= 10; i++ {
		sb.WriteString("Log failure line ")
		sb.WriteString(string(rune('0' + i))) // simple int to string for 1-9 (10 will be a char, which is fine for test)
		sb.WriteString(" \n")
	}
	// Let's use fmt.Sprintf or similar but simple appending is fine to test
	content := ""
	for i := 1; i <= 10; i++ {
		// Just build the string properly
		content += "System fail line " + string(rune('A'+i)) + "\n"
	}

	if err := os.WriteFile(logFile, []byte(content), 0600); err != nil {
		t.Fatalf("Failed to create log file: %v", err)
	}

	keywords := []string{"fail"}
	matches, err := scanLogFile(logFile, keywords)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(matches) != 1 {
		t.Fatalf("Expected 1 keyword match, got %v", len(matches))
	}

	lines := matches["fail"]
	if len(lines) != 5 {
		t.Fatalf("Expected max 5 matching lines, got %v", len(lines))
	}

	// It should retain the last 5 (from 6 to 10)
	if !strings.Contains(lines[0], string(rune('A'+6))) {
		t.Errorf("Expected first retained line to be line 6, got %s", lines[0])
	}
	if !strings.Contains(lines[4], string(rune('A'+10))) {
		t.Errorf("Expected last retained line to be line 10, got %s", lines[4])
	}
}

func TestScanLogFile_FileNotFound(t *testing.T) {
	_, err := scanLogFile("/path/to/nonexistent/file.log", []string{"error"})
	if err == nil {
		t.Error("Expected error for non-existent file, got nil")
	}
}
