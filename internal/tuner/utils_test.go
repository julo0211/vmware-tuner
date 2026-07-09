package tuner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsVMware_Detection(t *testing.T) {
	// Create temporary directory to simulate /sys and /proc
	tempDir, err := os.MkdirTemp("", "vmware_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Simulate DMI product name
	dmiDir := filepath.Join(tempDir, "sys", "class", "dmi", "id")
	if err := os.MkdirAll(dmiDir, 0755); err != nil {
		t.Fatalf("Failed to create dmi dir: %v", err)
	}

	productPath := filepath.Join(dmiDir, "product_name")
	if err := os.WriteFile(productPath, []byte("VMware Virtual Platform"), 0644); err != nil {
		t.Fatalf("Failed to write product_name: %v", err)
	}

	// Test positive case
	isVM, err := IsVMware(tempDir)
	if err != nil {
		t.Errorf("IsVMware returned error: %v", err)
	}
	if !isVM {
		t.Error("IsVMware should return true when 'VMware' is in product_name")
	}

	// Test negative case (overwrite file)
	if err := os.WriteFile(productPath, []byte("Physical Machine"), 0644); err != nil {
		t.Fatalf("Failed to overwrite product_name: %v", err)
	}

	isVM, err = IsVMware(tempDir)
	if err != nil {
		t.Errorf("IsVMware returned error: %v", err)
	}
	if isVM {
		t.Error("IsVMware should return false when 'VMware' is NOT in product_name")
	}
}

func TestWriteFileAtomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "target.conf")

	// Creates a new file
	if err := WriteFileAtomic(path, []byte("first"), 0644); err != nil {
		t.Fatalf("create: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "first" {
		t.Fatalf("content after create = %q (err %v), want %q", data, err, "first")
	}

	// Replaces an existing file completely
	if err := WriteFileAtomic(path, []byte("second version"), 0644); err != nil {
		t.Fatalf("overwrite: %v", err)
	}
	data, _ = os.ReadFile(path)
	if string(data) != "second version" {
		t.Errorf("content after overwrite = %q, want %q", data, "second version")
	}

	// No temp file debris left behind
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Errorf("leftover files in dir: %v", names)
	}
}
