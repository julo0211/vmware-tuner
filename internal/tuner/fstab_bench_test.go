package tuner

import (
	"regexp"
	"strings"
	"testing"
)

var testLine = "UUID=d7d0fa09-a1d2-4d29-ab51-7ab3fdf0840e /               ext4    errors=remount-ro 0       1"

func BenchmarkFstabRegexpSplit(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = regexp.MustCompile(` +`).Split(testLine, -1)
	}
}

func BenchmarkFstabStringsFields(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = strings.Fields(testLine)
	}
}
