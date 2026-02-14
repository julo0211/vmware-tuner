package tuner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRemoveFilesByPattern(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "tuner-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create dummy files
	files := []string{
		"test_1.txt",
		"test_2.txt",
		"other.log",
		"keep_me.conf",
	}

	for _, f := range files {
		path := filepath.Join(tmpDir, f)
		if err := os.WriteFile(path, []byte("test content"), 0644); err != nil {
			t.Fatalf("Failed to create file %s: %v", path, err)
		}
	}

	// Pattern to remove test_*.txt
	pattern := filepath.Join(tmpDir, "test_*.txt")

	// Call the function (which we will implement in template.go)
	if err := removeFilesByPattern(pattern); err != nil {
		t.Errorf("removeFilesByPattern failed: %v", err)
	}

	// Verify files are removed
	remainingFiles, err := filepath.Glob(filepath.Join(tmpDir, "*"))
	if err != nil {
		t.Fatalf("Failed to glob remaining files: %v", err)
	}

	for _, f := range remainingFiles {
		base := filepath.Base(f)
		if base == "test_1.txt" || base == "test_2.txt" {
			t.Errorf("File %s should have been removed", base)
		}
	}

	// Check that non-matching files still exist
	if _, err := os.Stat(filepath.Join(tmpDir, "other.log")); os.IsNotExist(err) {
		t.Errorf("other.log should not have been removed")
	}
	if _, err := os.Stat(filepath.Join(tmpDir, "keep_me.conf")); os.IsNotExist(err) {
		t.Errorf("keep_me.conf should not have been removed")
	}
}
