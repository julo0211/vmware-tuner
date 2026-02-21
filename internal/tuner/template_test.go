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

	// Create dummy files
	files := []string{
		"test.log.1",
		"test.log.gz",
		"keep.txt",
		"test.log.2",
	}

	for _, f := range files {
		path := filepath.Join(tmpDir, f)
		if err := os.WriteFile(path, []byte("test"), 0644); err != nil {
			t.Fatalf("Failed to create file %s: %v", path, err)
		}
	}

	// Test removing *.gz
	patternGz := filepath.Join(tmpDir, "*.gz")
	if err := removeFilesByPattern(patternGz); err != nil {
		t.Errorf("removeFilesByPattern failed for .gz: %v", err)
	}

	// Verify .gz is gone
	if _, err := os.Stat(filepath.Join(tmpDir, "test.log.gz")); !os.IsNotExist(err) {
		t.Error("test.log.gz should have been removed")
	}

	// Test removing *.[0-9]
	patternNum := filepath.Join(tmpDir, "*.[0-9]")
	if err := removeFilesByPattern(patternNum); err != nil {
		t.Errorf("removeFilesByPattern failed for .[0-9]: %v", err)
	}

	// Verify numeric logs are gone
	if _, err := os.Stat(filepath.Join(tmpDir, "test.log.1")); !os.IsNotExist(err) {
		t.Error("test.log.1 should have been removed")
	}
	if _, err := os.Stat(filepath.Join(tmpDir, "test.log.2")); !os.IsNotExist(err) {
		t.Error("test.log.2 should have been removed")
	}

	// Verify keep.txt is still there
	if _, err := os.Stat(filepath.Join(tmpDir, "keep.txt")); os.IsNotExist(err) {
		t.Error("keep.txt should NOT have been removed")
	}
}
