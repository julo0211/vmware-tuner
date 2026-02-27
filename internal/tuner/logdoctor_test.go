package tuner

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// generateLogFile creates a temporary log file with a given number of lines
func generateLogFile(lines int) (string, error) {
	f, err := os.CreateTemp("", "syslog_bench_")
	if err != nil {
		return "", err
	}
	defer f.Close()

	keywords := []string{
		"Out of memory",
		"Kill process",
		"I/O error",
		"SCSI error",
		"Call Trace",
		"soft lockup",
		"segfault",
		"EXT4-fs error",
		"XFS_WANT_CORRUPT",
	}

	w := bufio.NewWriter(f)
	for i := 0; i < lines; i++ {
		// Inject a keyword every 1000 lines
		if i%1000 == 0 {
			kw := keywords[i%len(keywords)]
			fmt.Fprintf(w, "Nov 14 10:00:00 server kernel: [12345.67890] %s occurred at index %d\n", kw, i)
		} else {
			fmt.Fprintf(w, "Nov 14 10:00:00 server systemd[1]: Started Session %d of user root.\n", i)
		}
	}
	w.Flush()
	return f.Name(), nil
}

// BenchmarkExecGrep simulates the old implementation using exec.Command
func BenchmarkExecGrep(b *testing.B) {
	logFile, err := generateLogFile(100000) // 100k lines
	if err != nil {
		b.Fatal(err)
	}
	defer os.Remove(logFile)

	keywords := []string{
		"Out of memory",
		"Kill process",
		"I/O error",
		"SCSI error",
		"Call Trace",
		"soft lockup",
		"segfault",
		"EXT4-fs error",
		"XFS_WANT_CORRUPT",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, kw := range keywords {
			// Simulating: grep -i "keyword" /var/log/syslog | tail -n 5
			cmd := exec.Command("bash", "-c", fmt.Sprintf("grep -i \"%s\" %s | tail -n 5", kw, logFile))
			cmd.CombinedOutput()
		}
	}
}

// BenchmarkGoScan measures the native Go implementation
func BenchmarkGoScan(b *testing.B) {
	logFile, err := generateLogFile(100000)
	if err != nil {
		b.Fatal(err)
	}
	defer os.Remove(logFile)

	keywords := []string{
		"Out of memory",
		"Kill process",
		"I/O error",
		"SCSI error",
		"Call Trace",
		"soft lockup",
		"segfault",
		"EXT4-fs error",
		"XFS_WANT_CORRUPT",
	}

	ld := &LogDoctorTuner{}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ld.scanLogFile(logFile, keywords)
	}
}

func TestScanLogFile(t *testing.T) {
	// generateLogFile injects keywords every 1000 lines.
	// With 2000 lines, we cover index 0 and 1000.
	// Keywords: 0: Out of memory, 1: Kill process.
	logFile, err := generateLogFile(2000)
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(logFile)

	keywords := []string{
		"Out of memory",
		"Kill process",
	}

	ld := &LogDoctorTuner{}
	results := ld.scanLogFile(logFile, keywords)

	if len(results) == 0 {
		t.Error("Expected results, got empty map")
	}

	for _, kw := range keywords {
		if lines, ok := results[kw]; ok {
			if len(lines) > 5 {
				t.Errorf("Expected max 5 lines for %s, got %d", kw, len(lines))
			}
			for _, line := range lines {
				if !strings.Contains(strings.ToLower(line), strings.ToLower(kw)) {
					t.Errorf("Line does not contain keyword %s: %s", kw, line)
				}
			}
		} else {
			t.Errorf("Expected keyword %s in results", kw)
		}
	}
}
