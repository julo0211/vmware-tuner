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
		"test_file_1.txt",
		"test_file_2.txt",
		"other_file.log",
		"keep_me.conf",
	}

	for _, f := range files {
		path := filepath.Join(tempDir, f)
		if err := os.WriteFile(path, []byte("test content"), 0644); err != nil {
			t.Fatalf("Failed to create file %s: %v", path, err)
		}
	}

	// Test removing *.txt files
	pattern := filepath.Join(tempDir, "*.txt")
	if err := removeFilesByPattern(pattern); err != nil {
		t.Fatalf("removeFilesByPattern failed: %v", err)
	}

	// Verify that .txt files are gone
	for _, f := range []string{"test_file_1.txt", "test_file_2.txt"} {
		path := filepath.Join(tempDir, f)
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("File %s should have been removed", f)
		}
	}

	// Verify that other files still exist
	for _, f := range []string{"other_file.log", "keep_me.conf"} {
		path := filepath.Join(tempDir, f)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("File %s should not have been removed", f)
		}
	}
}
