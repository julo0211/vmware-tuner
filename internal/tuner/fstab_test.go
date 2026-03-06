package tuner

import (
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestOptimizeEntry_Determinism(t *testing.T) {
	ft := NewFstabTuner(false)
	entry := &FstabEntry{
		FSType:  "ext4",
		Options: []string{"defaults", "discard"},
	}

	// Run multiple times and check if output is always the same
	var firstResult []string
	for i := 0; i < 100; i++ {
		e := &FstabEntry{
			FSType:     entry.FSType,
			MountPoint: entry.MountPoint,
			Options:    make([]string, len(entry.Options)),
		}
		copy(e.Options, entry.Options)

		ft.OptimizeEntry(e)

		if i == 0 {
			firstResult = make([]string, len(e.Options))
			copy(firstResult, e.Options)
			sort.Strings(firstResult) // We want it to be sorted eventually, but for now let's see if it's consistent
		} else {
			currentResult := make([]string, len(e.Options))
			copy(currentResult, e.Options)
			sort.Strings(currentResult)

			if !reflect.DeepEqual(firstResult, currentResult) {
				t.Errorf("Non-deterministic results at iteration %d: %v vs %v", i, firstResult, currentResult)
				break
			}
		}
	}
}

func TestOptimizeEntry_Order(t *testing.T) {
	ft := NewFstabTuner(false)
	entry := &FstabEntry{
		FSType:  "ext4",
		Options: []string{"defaults", "discard"},
	}

	ft.OptimizeEntry(entry)

	// Check if options are sorted
	isSorted := sort.SliceIsSorted(entry.Options, func(i, j int) bool {
		return entry.Options[i] < entry.Options[j]
	})

	if !isSorted {
		t.Errorf("Options are not sorted: %v", entry.Options)
	}
}

func BenchmarkParseFstab_StringsFields(b *testing.B) {
	line := "/dev/sda1  / ext4  defaults  0  1"
	for i := 0; i < b.N; i++ {
		_ = strings.Fields(line)
	}
}

func BenchmarkParseFstab_Regex(b *testing.B) {
	line := "/dev/sda1  / ext4  defaults  0  1"
	for i := 0; i < b.N; i++ {
		_ = regexp.MustCompile(`\s+`).Split(line, -1)
	}
}
