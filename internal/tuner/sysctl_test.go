package tuner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadSysctl(t *testing.T) {
	// Setup temporary directory for /proc/sys mock
	tmpDir := t.TempDir()

	// Override the base path for testing
	// sysctlBasePath must be defined in sysctl.go
	oldBasePath := sysctlBasePath
	sysctlBasePath = tmpDir
	defer func() { sysctlBasePath = oldBasePath }()

	tests := []struct {
		name      string
		param     string
		content   string
		expected  string
		wantErr   bool
		skipSetup bool
	}{
		{
			name:      "Simple value",
			param:     "vm.swappiness",
			content:   "10\n",
			expected:  "10",
			wantErr:   false,
			skipSetup: false,
		},
		{
			name:      "Value with path segments",
			param:     "net.ipv4.tcp_congestion_control",
			content:   "bbr",
			expected:  "bbr",
			wantErr:   false,
			skipSetup: false,
		},
		{
			name:      "Value with dash",
			param:     "fs.file-max",
			content:   "100000",
			expected:  "100000",
			wantErr:   false,
			skipSetup: false,
		},
		{
			name:      "Path traversal attempt",
			param:     "../etc/passwd",
			content:   "",
			expected:  "",
			wantErr:   true,
			skipSetup: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.skipSetup {
				// Construct path: tmpDir + param converted to path
				// internal logic uses "/" as separator for sysctl keys
				parts := strings.Split(tt.param, ".")
				fullPath := filepath.Join(tmpDir, filepath.Join(parts...))

				// Ensure directory exists
				if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
					t.Fatalf("Failed to create dir: %v", err)
				}

				// Write content
				if err := os.WriteFile(fullPath, []byte(tt.content), 0644); err != nil {
					t.Fatalf("Failed to write mock file: %v", err)
				}
			}

			// Call readSysctl
			got, err := readSysctl(tt.param)
			if (err != nil) != tt.wantErr {
				t.Errorf("readSysctl() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.expected {
				t.Errorf("readSysctl() = %v, want %v", got, tt.expected)
			}
		})
	}
}
