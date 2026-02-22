package tuner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadSysctl(t *testing.T) {
	// Create a temporary directory to mock /proc/sys
	tmpDir, err := os.MkdirTemp("", "sysctl_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a mock sysctl file: vm.swappiness -> vm/swappiness
	vmDir := filepath.Join(tmpDir, "vm")
	if err := os.Mkdir(vmDir, 0755); err != nil {
		t.Fatal(err)
	}

	expectedValue := "10"
	swappinessPath := filepath.Join(vmDir, "swappiness")
	if err := os.WriteFile(swappinessPath, []byte(expectedValue+"\n"), 0644); err != nil {
		t.Fatal(err)
	}

	// Test readSysctl helper
	val, err := readSysctl(tmpDir, "vm.swappiness")
	if err != nil {
		t.Fatalf("readSysctl failed: %v", err)
	}

	if val != expectedValue {
		t.Errorf("expected %q, got %q", expectedValue, val)
	}

	// Test a missing file case
	_, err = readSysctl(tmpDir, "vm.missing_param")
	if err == nil {
		t.Error("expected error for missing param, got nil")
	}

	// Test Security: Path Traversal
	_, err = readSysctl(tmpDir, "../outside")
	if err == nil {
		t.Error("expected error for path traversal attempt, got nil")
	} else if !strings.Contains(err.Error(), "invalid sysctl parameter") && !strings.Contains(err.Error(), "path traversal") {
		t.Errorf("expected security error, got: %v", err)
	}

	// Test Security: Invalid characters (/)
	_, err = readSysctl(tmpDir, "vm/badparam")
	if err == nil {
		t.Error("expected error for invalid parameter with slash, got nil")
	} else if !strings.Contains(err.Error(), "invalid sysctl parameter") {
		t.Errorf("expected invalid parameter error, got: %v", err)
	}
}
