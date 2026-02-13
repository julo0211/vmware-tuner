package tuner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadSysctl(t *testing.T) {
	// Create a temporary directory structure to mock /proc/sys
	tempDir, err := os.MkdirTemp("", "sysctl_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create a mock sysctl file: vm.swappiness -> vm/swappiness
	param := "vm.swappiness"
	expectedValue := "10"
	paramPath := filepath.Join(tempDir, "vm", "swappiness")

	// Ensure parent directory exists
	if err := os.MkdirAll(filepath.Dir(paramPath), 0755); err != nil {
		t.Fatalf("Failed to create mock sysctl directory: %v", err)
	}

	// Write the value to the file (with a newline to test trimming)
	if err := os.WriteFile(paramPath, []byte(expectedValue+"\n"), 0644); err != nil {
		t.Fatalf("Failed to write mock sysctl file: %v", err)
	}

	// Call the function under test
	value, err := readSysctl(param, tempDir)
	if err != nil {
		t.Fatalf("readSysctl returned error: %v", err)
	}

	if value != expectedValue {
		t.Errorf("readSysctl returned %q, expected %q", value, expectedValue)
	}
}

func TestReadSysctl_NotFound(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "sysctl_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	_, err = readSysctl("non.existent.param", tempDir)
	if err == nil {
		t.Error("readSysctl should return error for non-existent file")
	}
}
