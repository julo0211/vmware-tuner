package tuner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadSysctl(t *testing.T) {
	// Create a temporary directory for /proc/sys mock
	tempDir := t.TempDir()

	// Define test cases
	tests := []struct {
		name      string
		param     string
		content   string
		expectErr bool
		expected  string
	}{
		{
			name:      "simple integer",
			param:     "vm.swappiness",
			content:   "10\n",
			expectErr: false,
			expected:  "10\n",
		},
		{
			name:      "multiple values with tabs",
			param:     "net.ipv4.tcp_rmem",
			content:   "4096\t87380\t67108864\n",
			expectErr: false,
			expected:  "4096\t87380\t67108864\n",
		},
		{
			name:      "missing file",
			param:     "vm.nonexistent",
			content:   "",
			expectErr: true,
			expected:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.expectErr {
				// Convert param "a.b" -> "a/b"
				relPath := strings.ReplaceAll(tt.param, ".", string(os.PathSeparator))
				fullPath := filepath.Join(tempDir, "proc", "sys", relPath)

				err := os.MkdirAll(filepath.Dir(fullPath), 0755)
				if err != nil {
					t.Fatalf("failed to create dir: %v", err)
				}

				err = os.WriteFile(fullPath, []byte(tt.content), 0644)
				if err != nil {
					t.Fatalf("failed to write file: %v", err)
				}
			}

			val, err := readSysctl(tt.param, tempDir)

			if tt.expectErr {
				if err == nil {
					t.Errorf("expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if val != tt.expected {
					t.Errorf("expected %q, got %q", tt.expected, val)
				}
			}
		})
	}
}
