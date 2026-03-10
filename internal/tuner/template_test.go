package tuner

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestExecCommandWildcardFailure(t *testing.T) {
	// Create a temp directory
	tmpDir, err := os.MkdirTemp("", "template-tuner-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a test file
	testFile := filepath.Join(tmpDir, "test1.txt")
	err = os.WriteFile(testFile, []byte("test"), 0644)
	if err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	// Try to remove using exec.Command with wildcard
	pattern := filepath.Join(tmpDir, "*.txt")
	cmd := exec.Command("rm", "-f", pattern)
	err = cmd.Run()
	if err != nil {
		// exec.Command shouldn't return error in case of `-f` because rm ignores non-existent files
	}

	// Verify the file still exists (proving exec.Command with wildcard failed)
	if _, err := os.Stat(testFile); os.IsNotExist(err) {
		t.Errorf("Expected file %s to exist, but it was removed. exec.Command with wildcard worked unexpectedly.", testFile)
	}
}

func TestRemoveFiles(t *testing.T) {
	// Create a temp directory
	tmpDir, err := os.MkdirTemp("", "template-tuner-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create test files
	files := []string{"test1.log", "test2.log", "test3.txt"}
	for _, f := range files {
		testFile := filepath.Join(tmpDir, f)
		err = os.WriteFile(testFile, []byte("test"), 0644)
		if err != nil {
			t.Fatalf("Failed to write test file %s: %v", testFile, err)
		}
	}

	// Try to remove using our native Go func removeFiles
	pattern := filepath.Join(tmpDir, "*.log")
	err = removeFiles(pattern)
	if err != nil {
		t.Fatalf("removeFiles failed with error: %v", err)
	}

	// Verify .log files were removed
	for _, f := range []string{"test1.log", "test2.log"} {
		testFile := filepath.Join(tmpDir, f)
		if _, err := os.Stat(testFile); !os.IsNotExist(err) {
			t.Errorf("Expected file %s to be removed, but it still exists.", testFile)
		}
	}

	// Verify .txt file was NOT removed
	txtFile := filepath.Join(tmpDir, "test3.txt")
	if _, err := os.Stat(txtFile); os.IsNotExist(err) {
		t.Errorf("Expected file %s to exist, but it was removed.", txtFile)
	}
}
