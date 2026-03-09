package tuner

import (
	"os"
	"strings"
	"testing"
)

func BenchmarkParseFstab(b *testing.B) {
	// Create a large mock fstab content
	var sb strings.Builder
	sb.WriteString("# /etc/fstab: static file system information.\n")
	sb.WriteString("#\n")
	sb.WriteString("# Use 'blkid' to print the universally unique identifier for a\n")
	sb.WriteString("# device; this may be used with UUID= as a more robust way to name devices\n")
	sb.WriteString("# that works even if disks are added and removed. See fstab(5).\n")
	sb.WriteString("#\n")
	sb.WriteString("# <file system> <mount point>   <type>  <options>       <dump>  <pass>\n")

	for i := 0; i < 100; i++ {
		sb.WriteString("UUID=abcdef12-3456-7890-abcd-ef1234567890 /               ext4    errors=remount-ro 0       1\n")
		sb.WriteString("/swapfile                                 none            swap    sw              0       0\n")
		sb.WriteString("tmpfs                                     /tmp            tmpfs   defaults        0       0\n")
		sb.WriteString("/dev/sdb1                                 /data           ext4    defaults        0       2\n")
		sb.WriteString("\n")
	}

	mockFstabContent := sb.String()

	// Create a temporary file
	tmpFile, err := os.CreateTemp("", "fstab_bench_*.txt")
	if err != nil {
		b.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(mockFstabContent); err != nil {
		b.Fatalf("failed to write to temp file: %v", err)
	}
	tmpFile.Close()

	// Initialize tuner
	ft := NewFstabTuner(true)
	ft.FstabPath = tmpFile.Name()

	// Reset timer before the actual benchmark
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, err := ft.ParseFstab()
		if err != nil {
			b.Fatalf("ParseFstab failed: %v", err)
		}
	}
}
