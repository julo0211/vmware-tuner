package tuner

import (
	"regexp"
	"strings"
	"testing"
)

func BenchmarkParseFstabRegex(b *testing.B) {
	line := "UUID=1234   /   ext4   defaults   0   0"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = regexp.MustCompile(`\s+`).Split(line, -1)
	}
}

func BenchmarkParseFstabFields(b *testing.B) {
	line := "UUID=1234   /   ext4   defaults   0   0"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = strings.Fields(line)
	}
}
