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

	// Create some dummy files
	files := []string{
		"test_1.txt",
		"test_2.txt",
		"other.log",
		"keep_me.txt",
	}

	for _, f := range files {
		path := filepath.Join(tmpDir, f)
		if err := os.WriteFile(path, []byte("test"), 0644); err != nil {
			t.Fatalf("Failed to create file %s: %v", path, err)
		}
	}

	// Pattern to remove: test_*.txt
	pattern := filepath.Join(tmpDir, "test_*.txt")

	// Call the helper function (assuming it will be implemented in template.go)
	removeFilesByPattern(pattern)

	// Verify that test_*.txt files are gone
	for _, f := range files {
		path := filepath.Join(tmpDir, f)
		exists := FileExists(path) // using existing helper from utils.go

		if (f == "test_1.txt" || f == "test_2.txt") && exists {
			t.Errorf("File %s should have been removed", f)
		}
		if (f == "other.log" || f == "keep_me.txt") && !exists {
			t.Errorf("File %s should not have been removed", f)
		}
	}
}
