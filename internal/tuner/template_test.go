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

	// Create some files to test wildcard removal
	files := []string{
		"file1.log",
		"file2.log",
		"other.txt",
		"file3.log.gz",
	}

	for _, f := range files {
		path := filepath.Join(tempDir, f)
		if err := os.WriteFile(path, []byte("test content"), 0644); err != nil {
			t.Fatalf("Failed to create file %s: %v", path, err)
		}
	}

	tt := &TemplateTuner{}

	// Test case 1: Remove *.log
	pattern := filepath.Join(tempDir, "*.log")
	if err := tt.removeFilesByPattern(pattern); err != nil {
		t.Errorf("removeFilesByPattern failed: %v", err)
	}

	// Verify files are gone
	matches, _ := filepath.Glob(pattern)
	if len(matches) != 0 {
		t.Errorf("Expected 0 matches for %s, got %d", pattern, len(matches))
	}

	// Verify other files remain
	if _, err := os.Stat(filepath.Join(tempDir, "other.txt")); os.IsNotExist(err) {
		t.Errorf("other.txt should not have been removed")
	}

	// Test case 2: Remove specific file
	pattern = filepath.Join(tempDir, "file3.log.gz")
	if err := tt.removeFilesByPattern(pattern); err != nil {
		t.Errorf("removeFilesByPattern failed: %v", err)
	}
	if _, err := os.Stat(pattern); !os.IsNotExist(err) {
		t.Errorf("file3.log.gz should have been removed")
	}
}
