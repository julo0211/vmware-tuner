package tuner

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestExecCommandWildcardFailure demonstrates that exec.Command("rm", "*") does not work as expected
// because wildcard expansion is a shell feature, not a syscall feature.
// This test confirms the security vulnerability being fixed.
func TestExecCommandWildcardFailure(t *testing.T) {
	// Create a temporary directory
	tempDir, err := os.MkdirTemp("", "vmware-tuner-test-wildcard")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create a test file that should be deleted if wildcard worked
	testFile := filepath.Join(tempDir, "test_wildcard_file.txt")
	if err := os.WriteFile(testFile, []byte("test"), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Attempt to delete using wildcard with exec.Command directly (simulating the bug)
	// This command executes `rm /tmp/path/test_wildcard_*` literally, looking for a file with that exact name including the asterisk.
	cmd := exec.Command("rm", filepath.Join(tempDir, "test_wildcard_*"))
	err = cmd.Run()

	// rm might return an error because the file doesn't exist, or it might succeed silently if -f was used (but here we didn't use -f)
	// The important part is checking if the file still exists.

	if _, err := os.Stat(testFile); os.IsNotExist(err) {
		t.Errorf("Security Flaw NOT Reproduced: File was deleted, meaning wildcard expansion somehow worked (unexpected).")
	} else {
		t.Log("Security Flaw Reproduced: Wildcard expansion failed, sensitive file remains.")
	}
}

// TestRemoveFiles verifies the fix using the package-level removeFiles helper
func TestRemoveFiles(t *testing.T) {
	// Create a temporary directory
	tempDir, err := os.MkdirTemp("", "vmware-tuner-test-fix")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create files to delete
	filesToDelete := []string{"log.1", "log.2", "data.gz"}
	for _, f := range filesToDelete {
		path := filepath.Join(tempDir, f)
		if err := os.WriteFile(path, []byte("delete me"), 0644); err != nil {
			t.Fatalf("Failed to create file %s: %v", f, err)
		}
	}

	// Create a file to keep
	keepFile := filepath.Join(tempDir, "keep.me")
	if err := os.WriteFile(keepFile, []byte("keep me"), 0644); err != nil {
		t.Fatalf("Failed to create keep file: %v", err)
	}

	// Use the actual helper function from template.go
	removeFiles(filepath.Join(tempDir, "log.*"))
	removeFiles(filepath.Join(tempDir, "*.gz"))

	// Verify deletions
	for _, f := range filesToDelete {
		path := filepath.Join(tempDir, f)
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("File %s should have been deleted but exists", f)
		}
	}

	// Verify retention
	if _, err := os.Stat(keepFile); os.IsNotExist(err) {
		t.Errorf("File %s should have been kept but is missing", keepFile)
	}
}
