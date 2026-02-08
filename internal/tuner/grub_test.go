package tuner

import (
	"sort"
	"testing"
)

func TestMergeParams_Order(t *testing.T) {
	gt := &GrubTuner{}
	existing := []string{"quiet", "splash"}
	newParams := []string{"elevator=noop", "noatime"}

	result := gt.mergeParams(existing, newParams)

	// Check if results are sorted
	isSorted := sort.SliceIsSorted(result, func(i, j int) bool {
		return result[i] < result[j]
	})

	if !isSorted {
		t.Errorf("Params are not sorted: %v", result)
	}
}
