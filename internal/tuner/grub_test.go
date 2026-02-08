package tuner

import (
	"sort"
	"testing"
)

func TestVMwareBootParams(t *testing.T) {
	gt := &GrubTuner{}
	params := gt.VMwareBootParams()

	expectedParams := []string{
		"elevator=noop",
		"transparent_hugepage=madvise",
		"vsyscall=emulate",
		"clocksource=tsc",
		"tsc=reliable",
		"intel_idle.max_cstate=0",
		"processor.max_cstate=1",
		"nmi_watchdog=0",
		"pcie_aspm=off",
		"nvme_core.default_ps_max_latency_us=0",
	}

	if len(params) != len(expectedParams) {
		t.Errorf("Expected %d parameters, got %d", len(expectedParams), len(params))
	}

	expectedMap := make(map[string]bool)
	for _, p := range expectedParams {
		expectedMap[p] = true
	}

	for _, p := range params {
		if !expectedMap[p] {
			t.Errorf("Unexpected parameter: %s", p)
		}
	}
}

func TestParseParams(t *testing.T) {
	gt := &GrubTuner{}

	tests := []struct {
		name     string
		cmdline  string
		expected []string
	}{
		{
			name:     "empty cmdline",
			cmdline:  "",
			expected: []string{},
		},
		{
			name:     "single parameter",
			cmdline:  "quiet",
			expected: []string{"quiet"},
		},
		{
			name:     "multiple parameters",
			cmdline:  "quiet splash",
			expected: []string{"quiet", "splash"},
		},
		{
			name:     "parameters with values",
			cmdline:  "quiet elevator=noop",
			expected: []string{"quiet", "elevator=noop"},
		},
		{
			name:     "multiple whitespaces",
			cmdline:  "  quiet    splash  ",
			expected: []string{"quiet", "splash"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := gt.parseParams(tt.cmdline)
			if len(got) != len(tt.expected) {
				t.Fatalf("Expected %d parameters, got %d", len(tt.expected), len(got))
			}
			for i := range got {
				if got[i] != tt.expected[i] {
					t.Errorf("Expected param %d to be %s, got %s", i, tt.expected[i], got[i])
				}
			}
		})
	}
}

func TestMergeParams(t *testing.T) {
	gt := &GrubTuner{}

	tests := []struct {
		name     string
		existing []string
		new      []string
		expected []string
	}{
		{
			name:     "add new parameters",
			existing: []string{"quiet"},
			new:      []string{"elevator=noop"},
			expected: []string{"quiet", "elevator=noop"},
		},
		{
			name:     "override existing parameters",
			existing: []string{"elevator=cfq", "quiet"},
			new:      []string{"elevator=noop"},
			expected: []string{"elevator=noop", "quiet"},
		},
		{
			name:     "standalone parameters",
			existing: []string{"quiet"},
			new:      []string{"splash"},
			expected: []string{"quiet", "splash"},
		},
		{
			name:     "mix of standalone and key-value",
			existing: []string{"quiet", "elevator=cfq"},
			new:      []string{"splash", "elevator=noop"},
			expected: []string{"quiet", "splash", "elevator=noop"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := gt.mergeParams(tt.existing, tt.new)

			if len(got) != len(tt.expected) {
				t.Fatalf("Expected %d parameters, got %d. Got: %v", len(tt.expected), len(got), got)
			}

			sort.Strings(got)
			sort.Strings(tt.expected)

			for i := range got {
				if got[i] != tt.expected[i] {
					t.Errorf("Expected param %d to be %s, got %s", i, tt.expected[i], got[i])
				}
			}
		})
	}
}
