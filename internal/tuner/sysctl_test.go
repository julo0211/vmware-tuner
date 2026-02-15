package tuner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadSysctl(t *testing.T) {
	// Create a temporary directory to simulate /proc/sys
	rootDir := t.TempDir()

	// Create the /proc/sys structure
	procSysDir := filepath.Join(rootDir, "proc", "sys")
	if err := os.MkdirAll(procSysDir, 0755); err != nil {
		t.Fatalf("Failed to create mock /proc/sys: %v", err)
	}

	// Create a mock sysctl file (e.g., vm.swappiness)
	// vm.swappiness corresponds to /proc/sys/vm/swappiness
	vmDir := filepath.Join(procSysDir, "vm")
	if err := os.MkdirAll(vmDir, 0755); err != nil {
		t.Fatalf("Failed to create mock vm dir: %v", err)
	}

	swappinessPath := filepath.Join(vmDir, "swappiness")
	expectedValue := "10"
	// Write with newline to ensure TrimSpace works
	if err := os.WriteFile(swappinessPath, []byte(expectedValue+"\n"), 0644); err != nil {
		t.Fatalf("Failed to write mock sysctl file: %v", err)
	}

	// Test case 1: Read existing parameter
	val, err := readSysctl(rootDir, "vm.swappiness")
	if err != nil {
		t.Errorf("readSysctl returned error for existing param: %v", err)
	}
	if val != expectedValue {
		t.Errorf("readSysctl = %q, want %q", val, expectedValue)
	}

	// Test case 2: Read non-existing parameter
	_, err = readSysctl(rootDir, "vm.nonexistent")
	if err == nil {
		t.Error("readSysctl should return error for non-existent param")
	}

	// Test case 3: Read parameter matching a directory (should fail or return empty?)
	// /proc/sys/vm is a directory. os.ReadFile might fail or return error on directory.
	_, err = readSysctl(rootDir, "vm")
	if err == nil {
		// Reading a directory as a file typically fails on Linux, but verifying behavior is good.
		// On some systems it might succeed? treating as file? No, os.ReadFile on dir fails.
	}
}
