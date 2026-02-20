package tuner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRemoveFilesByPattern(t *testing.T) {
	// Create a temporary directory for testing
	tempDir, err := os.MkdirTemp("", "template_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create some dummy files
	files := []string{
		"file1.log",
		"file2.log",
		"other.txt",
		"keep_me.conf",
	}

	for _, f := range files {
		path := filepath.Join(tempDir, f)
		if err := os.WriteFile(path, []byte("test content"), 0644); err != nil {
			t.Fatalf("Failed to create test file %s: %v", f, err)
		}
	}

	// Test removing *.log files
	pattern := filepath.Join(tempDir, "*.log")
	if err := removeFilesByPattern(pattern); err != nil {
		t.Fatalf("removeFilesByPattern failed: %v", err)
	}

	// Verify files are gone
	shouldBeGone := []string{"file1.log", "file2.log"}
	for _, f := range shouldBeGone {
		path := filepath.Join(tempDir, f)
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("File %s should have been removed", f)
		}
	}

	// Verify other files remain
	shouldRemain := []string{"other.txt", "keep_me.conf"}
	for _, f := range shouldRemain {
		path := filepath.Join(tempDir, f)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("File %s should still exist", f)
		}
	}
}
