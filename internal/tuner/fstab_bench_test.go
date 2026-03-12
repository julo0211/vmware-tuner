package tuner

import (
	"regexp"
	"strings"
	"testing"
)

var testLine = "UUID=1234-5678 / ext4 defaults,noatime,discard 0 1"

func BenchmarkFstabRegexSplit(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = regexp.MustCompile(`\s+`).Split(testLine, -1)
	}
}

func BenchmarkFstabStringsFields(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = strings.Fields(testLine)
	}
}
