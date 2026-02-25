package tuner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRemoveFilesByPattern(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir := t.TempDir()

	// Create some dummy files
	files := []string{
		"test_file_1.txt",
		"test_file_2.txt",
		"keep_me.log",
		"subfolder/test_nested.txt",
	}

	for _, f := range files {
		path := filepath.Join(tmpDir, f)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatalf("Failed to create directory: %v", err)
		}
		if err := os.WriteFile(path, []byte("test content"), 0644); err != nil {
			t.Fatalf("Failed to create file: %v", err)
		}
	}

	// Pattern to remove
	pattern := filepath.Join(tmpDir, "test_file_*.txt")

	// Call the function
	removeFilesByPattern(pattern)

	// Verify files are removed
	removed := []string{
		"test_file_1.txt",
		"test_file_2.txt",
	}
	for _, f := range removed {
		path := filepath.Join(tmpDir, f)
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("File %s should have been removed", f)
		}
	}

	// Verify other files remain
	kept := []string{
		"keep_me.log",
		"subfolder/test_nested.txt",
	}
	for _, f := range kept {
		path := filepath.Join(tmpDir, f)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("File %s should not have been removed", f)
		}
	}
}
