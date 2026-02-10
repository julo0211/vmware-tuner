package tuner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadSysctl(t *testing.T) {
	// Create temporary directory to simulate /proc/sys
	tempDir, err := os.MkdirTemp("", "sysctl_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create dummy sysctl files
	files := map[string]string{
		"net/ipv4/ip_forward": "1",
		"fs/file-max":         "100000",
		"vm/swappiness":       "10",
	}

	for path, content := range files {
		fullPath := filepath.Join(tempDir, path)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			t.Fatalf("Failed to create dir for %s: %v", path, err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			t.Fatalf("Failed to write file %s: %v", path, err)
		}
	}

	st := &SysctlTuner{
		ProcSysPath: tempDir,
	}

	tests := []struct {
		key      string
		expected string
		wantErr  bool
	}{
		{"net.ipv4.ip_forward", "1", false},
		{"fs.file-max", "100000", false},
		{"vm.swappiness", "10", false},
		{"invalid.key", "", true},
	}

	for _, tt := range tests {
		got, err := st.readSysctl(tt.key)
		if (err != nil) != tt.wantErr {
			t.Errorf("readSysctl(%q) error = %v, wantErr %v", tt.key, err, tt.wantErr)
			continue
		}
		if got != tt.expected {
			t.Errorf("readSysctl(%q) = %q, want %q", tt.key, got, tt.expected)
		}
	}
}
