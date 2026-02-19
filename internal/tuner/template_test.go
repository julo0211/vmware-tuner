package tuner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRemoveFilesByPattern(t *testing.T) {
	// Create a temporary directory for testing
	tempDir, err := os.MkdirTemp("", "vmware-tuner-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create dummy files
	files := []string{
		"test_key_rsa",
		"test_key_dsa",
		"test_key_ecdsa",
		"other_file.txt",
	}

	for _, f := range files {
		path := filepath.Join(tempDir, f)
		if err := os.WriteFile(path, []byte("test content"), 0600); err != nil {
			t.Fatalf("Failed to create file %s: %v", path, err)
		}
	}

	// Pattern to remove test_key_*
	pattern := filepath.Join(tempDir, "test_key_*")

	// Call the function
	if err := removeFilesByPattern(pattern); err != nil {
		t.Errorf("removeFilesByPattern failed: %v", err)
	}

	// Verify files are removed
	expectedRemoved := []string{
		"test_key_rsa",
		"test_key_dsa",
		"test_key_ecdsa",
	}

	for _, f := range expectedRemoved {
		path := filepath.Join(tempDir, f)
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("File %s should have been removed", f)
		}
	}

	// Verify other file still exists
	otherFile := filepath.Join(tempDir, "other_file.txt")
	if _, err := os.Stat(otherFile); os.IsNotExist(err) {
		t.Errorf("File %s should not have been removed", otherFile)
	}
}
