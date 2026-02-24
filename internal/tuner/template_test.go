package tuner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRemoveFilesByPattern(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "template_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create some dummy files
	files := []string{
		filepath.Join(tmpDir, "test_file_1.txt"),
		filepath.Join(tmpDir, "test_file_2.log"),
		filepath.Join(tmpDir, "other_file.txt"),
	}

	for _, f := range files {
		if err := os.WriteFile(f, []byte("test content"), 0644); err != nil {
			t.Fatalf("Failed to create test file %s: %v", f, err)
		}
	}

	// Define pattern to remove .txt files
	pattern := filepath.Join(tmpDir, "*.txt")

	// Call the function (which we will implement in template.go)
	removeFilesByPattern(pattern)

	// Verify .txt files are gone
	if _, err := os.Stat(files[0]); !os.IsNotExist(err) {
		t.Errorf("File %s should have been removed", files[0])
	}
	if _, err := os.Stat(files[2]); !os.IsNotExist(err) {
		t.Errorf("File %s should have been removed", files[2])
	}

	// Verify .log file still exists
	if _, err := os.Stat(files[1]); os.IsNotExist(err) {
		t.Errorf("File %s should NOT have been removed", files[1])
	}
}
