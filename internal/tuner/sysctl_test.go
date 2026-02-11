package tuner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadSysctl(t *testing.T) {
	// Create temporary directory to simulate /proc/sys
	tempDir, err := os.MkdirTemp("", "proc_sys_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create a mock sysctl file: vm.swappiness -> vm/swappiness
	vmDir := filepath.Join(tempDir, "vm")
	if err := os.MkdirAll(vmDir, 0755); err != nil {
		t.Fatalf("Failed to create vm dir: %v", err)
	}

	swappinessPath := filepath.Join(vmDir, "swappiness")
	expectedValue := "10"
	// Write with newline to simulate real file
	if err := os.WriteFile(swappinessPath, []byte(expectedValue+"\n"), 0644); err != nil {
		t.Fatalf("Failed to write swappiness file: %v", err)
	}

	// Create Tuner with mock path
	st := NewSysctlTuner(false)
	st.ProcSysPath = tempDir

	// Test 1: Successful read
	val, err := st.readSysctl("vm.swappiness")
	if err != nil {
		t.Errorf("readSysctl returned error: %v", err)
	}
	if val != expectedValue {
		t.Errorf("Expected %s, got %s", expectedValue, val)
	}

	// Test 2: Missing file
	_, err = st.readSysctl("vm.missing_param")
	if err == nil {
		t.Error("Expected error for missing file, got nil")
	}

	// Test 3: Nested path (net.ipv4.ip_forward) -> net/ipv4/ip_forward
	netDir := filepath.Join(tempDir, "net", "ipv4")
	if err := os.MkdirAll(netDir, 0755); err != nil {
		t.Fatalf("Failed to create net/ipv4 dir: %v", err)
	}
	ipForwardPath := filepath.Join(netDir, "ip_forward")
	if err := os.WriteFile(ipForwardPath, []byte("1"), 0644); err != nil {
		t.Fatalf("Failed to write ip_forward file: %v", err)
	}

	val, err = st.readSysctl("net.ipv4.ip_forward")
	if err != nil {
		t.Errorf("readSysctl returned error: %v", err)
	}
	if val != "1" {
		t.Errorf("Expected 1, got %s", val)
	}

	// Test 4: Security check (invalid chars)
	invalidParams := []string{
		"../../etc/passwd",
		"vm/swappiness", // slashes are invalid in key
		"vm;swappiness",
		"vm$swappiness",
	}

	for _, p := range invalidParams {
		_, err := st.readSysctl(p)
		if err == nil {
			t.Errorf("Expected error for invalid param '%s', got nil", p)
		}
	}
}
