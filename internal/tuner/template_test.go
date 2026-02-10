package tuner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRemoveFilesByPattern(t *testing.T) {
	// Create a temporary directory
	tmpDir, err := os.MkdirTemp("", "tuner-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	// Create some files
	files := []string{
		"file1.log",
		"file2.log.gz",
		"file3.txt",
		"file4.log.1",
	}

	for _, f := range files {
		if err := os.WriteFile(filepath.Join(tmpDir, f), []byte("test"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	// Test removing *.gz
	if err := removeFilesByPattern(filepath.Join(tmpDir, "*.gz")); err != nil {
		t.Errorf("removeFilesByPattern failed: %v", err)
	}

	// Verify file2.log.gz is gone
	if _, err := os.Stat(filepath.Join(tmpDir, "file2.log.gz")); !os.IsNotExist(err) {
		t.Error("file2.log.gz should have been removed")
	}

	// Verify other files exist
	if _, err := os.Stat(filepath.Join(tmpDir, "file1.log")); os.IsNotExist(err) {
		t.Error("file1.log should still exist")
	}

    // Test removing *.[0-9]
    if err := removeFilesByPattern(filepath.Join(tmpDir, "*.[0-9]")); err != nil {
		t.Errorf("removeFilesByPattern failed: %v", err)
	}

    // Verify file4.log.1 is gone
    if _, err := os.Stat(filepath.Join(tmpDir, "file4.log.1")); !os.IsNotExist(err) {
		t.Error("file4.log.1 should have been removed")
	}
}
