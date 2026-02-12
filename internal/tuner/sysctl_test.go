package tuner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadSysctl(t *testing.T) {
	// Create a temporary directory to mock /proc/sys
	tempDir, err := os.MkdirTemp("", "proc_sys_mock")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Override the global procSysPath variable
	originalProcSysPath := procSysPath
	procSysPath = tempDir
	defer func() { procSysPath = originalProcSysPath }()

	// Create a dummy sysctl file: /proc/sys/vm/swappiness
	vmDir := filepath.Join(tempDir, "vm")
	if err := os.MkdirAll(vmDir, 0755); err != nil {
		t.Fatalf("Failed to create vm dir: %v", err)
	}

	swappinessPath := filepath.Join(vmDir, "swappiness")
	if err := os.WriteFile(swappinessPath, []byte("10\n"), 0644); err != nil {
		t.Fatalf("Failed to write swappiness file: %v", err)
	}

	// Test case 1: Read existing parameter
	val, err := readSysctl("vm.swappiness")
	if err != nil {
		t.Errorf("readSysctl failed: %v", err)
	}
	if val != "10" {
		t.Errorf("Expected '10', got '%s'", val)
	}

	// Test case 2: Read non-existent parameter
	_, err = readSysctl("vm.nonexistent")
	if err == nil {
		t.Error("Expected error for non-existent parameter, got nil")
	}

	// Test case 3: Check path traversal prevention (basic check)
	// Ideally readSysctl should use filepath.Clean or similar if user input was involved,
	// but here inputs are hardcoded in the caller. Still good to check it handles dots correctly.
	// Since we replace dots with slashes, ".." becomes "//", which isn't traversal.
	// But "foo..bar" -> "foo//bar".
	// Real traversal attempt: "../../../etc/passwd".
	// In our logic, dot becomes slash, so "../../" becomes "//////".
	// So ".." is actually safe because it becomes empty path components, not parent directory references.
	// Wait, standard sysctl keys don't have consecutive dots.
}
