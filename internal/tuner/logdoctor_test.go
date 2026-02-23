package tuner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScanLog(t *testing.T) {
	// Create a temp file
	tmpDir, err := os.MkdirTemp("", "log_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	logFile := filepath.Join(tmpDir, "syslog")
	content := `Jan 1 00:00:01 host kernel: [    0.000000] Normal log line
Jan 1 00:00:02 host kernel: [    1.000000] Out of memory: Kill process 123 (bad-proc)
Jan 1 00:00:03 host kernel: [    2.000000] Another normal line
Jan 1 00:00:04 host kernel: [    3.000000] segfault at 0 ip 0000000000000000 sp 0000000000000000 error 4 in lib.so
Jan 1 00:00:05 host kernel: [    4.000000] Call Trace:
Jan 1 00:00:06 host kernel: [    5.000000]  [<ffffffff81000000>] ? func+0x0/0x0
Jan 1 00:00:07 host kernel: [    6.000000] Out of memory: Kill process 124 (bad-proc-2)
Jan 1 00:00:08 host kernel: [    7.000000] Out of memory: Kill process 125 (bad-proc-3)
Jan 1 00:00:09 host kernel: [    8.000000] Out of memory: Kill process 126 (bad-proc-4)
Jan 1 00:00:10 host kernel: [    9.000000] Out of memory: Kill process 127 (bad-proc-5)
Jan 1 00:00:11 host kernel: [   10.000000] Out of memory: Kill process 128 (bad-proc-6)
Jan 1 00:00:12 host kernel: [   11.000000] Out of memory: Kill process 129 (bad-proc-7)
`
	if err := os.WriteFile(logFile, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	ld := NewLogDoctorTuner(nil)
	keywords := []string{"Out of memory", "segfault", "Call Trace"}

	results, err := ld.ScanLog(logFile, keywords)
	if err != nil {
		t.Fatalf("ScanLog failed: %v", err)
	}

	// Verify "Out of memory" matches (should be last 5)
	oomMatches := results["Out of memory"]
	if len(oomMatches) != 5 {
		t.Errorf("Expected 5 matches for 'Out of memory', got %d", len(oomMatches))
	}
	// The matches are:
	// 1. bad-proc
	// 2. bad-proc-2
	// 3. bad-proc-3
	// 4. bad-proc-4
	// 5. bad-proc-5
	// 6. bad-proc-6
	// 7. bad-proc-7
	// Last 5: bad-proc-3, bad-proc-4, bad-proc-5, bad-proc-6, bad-proc-7

	lastMatch := oomMatches[len(oomMatches)-1]
	if !strings.Contains(lastMatch, "bad-proc-7") {
		t.Errorf("Expected last match to contain 'bad-proc-7', got: %s", lastMatch)
	}
	firstMatch := oomMatches[0]
	if !strings.Contains(firstMatch, "bad-proc-3") {
		t.Errorf("Expected first match to contain 'bad-proc-3', got: %s", firstMatch)
	}

	segMatches := results["segfault"]
	if len(segMatches) != 1 {
		t.Errorf("Expected 1 match for 'segfault', got %d", len(segMatches))
	}

	traceMatches := results["Call Trace"]
	if len(traceMatches) != 1 {
		t.Errorf("Expected 1 match for 'Call Trace', got %d", len(traceMatches))
	}
}
