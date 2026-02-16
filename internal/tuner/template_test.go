package tuner

import (
	"os"
	"path/filepath"
	"testing"
)

// TestRemoveFilesByPattern verifies that the helper function correctly removes files matching a pattern
func TestRemoveFilesByPattern(t *testing.T) {
	// Create a temporary directory
	tmpDir, err := os.MkdirTemp("", "tuner-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	// Create dummy files
	files := []string{"test1.log", "test2.log", "keep.txt"}
	for _, f := range files {
		path := filepath.Join(tmpDir, f)
		if err := os.WriteFile(path, []byte("test"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	// Call the function to remove .log files
	pattern := filepath.Join(tmpDir, "*.log")
	removeFilesByPattern(pattern)

	// Verify .log files are gone
	for _, f := range []string{"test1.log", "test2.log"} {
		path := filepath.Join(tmpDir, f)
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("File %s should have been removed", f)
		}
	}

	// Verify keep.txt is still there
	keepPath := filepath.Join(tmpDir, "keep.txt")
	if _, err := os.Stat(keepPath); os.IsNotExist(err) {
		t.Error("File keep.txt should NOT have been removed")
	}
}
