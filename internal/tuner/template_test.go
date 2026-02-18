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
	filesToCreate := []string{
		"ssh_host_rsa_key",
		"ssh_host_ecdsa_key",
		"syslog.1.gz",
		"syslog.2.gz",
		"auth.log.1",
		"keep_me.txt",
	}

	for _, fname := range filesToCreate {
		fpath := filepath.Join(tempDir, fname)
		if err := os.WriteFile(fpath, []byte("test content"), 0644); err != nil {
			t.Fatalf("Failed to create file %s: %v", fpath, err)
		}
	}

	// Define patterns to remove
	patterns := []string{
		filepath.Join(tempDir, "ssh_host_*"),
		filepath.Join(tempDir, "*.gz"),
		filepath.Join(tempDir, "*.[0-9]"),
	}

	// Execute removeFilesByPattern (which needs to be implemented in template.go)
	for _, pattern := range patterns {
		if err := removeFilesByPattern(pattern); err != nil {
			t.Errorf("removeFilesByPattern failed for %s: %v", pattern, err)
		}
	}

	// Verify deletions
	shouldNotExist := []string{
		"ssh_host_rsa_key",
		"ssh_host_ecdsa_key",
		"syslog.1.gz",
		"syslog.2.gz",
		"auth.log.1",
	}

	for _, fname := range shouldNotExist {
		fpath := filepath.Join(tempDir, fname)
		if _, err := os.Stat(fpath); !os.IsNotExist(err) {
			t.Errorf("File %s should have been deleted", fname)
		}
	}

	// Verify that unmatched files still exist
	keepFile := filepath.Join(tempDir, "keep_me.txt")
	if _, err := os.Stat(keepFile); os.IsNotExist(err) {
		t.Errorf("File %s should NOT have been deleted", keepFile)
	}
}
