package tuner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScanLog(t *testing.T) {
	// Create a temporary log file
	tmpDir := t.TempDir()
	logFile := filepath.Join(tmpDir, "test.log")

	// Sample log content with keywords
	var content []string

	// Add 10 "Out of memory" errors
	for i := 1; i <= 10; i++ {
		content = append(content, fmt.Sprintf("Feb 28 10:00:%02d server kernel: [    %d.000000] Out of memory: Kill process %d (bad-app)", i, i, 100+i))
	}

	// Add other logs
	content = append(content,
		"Feb 28 10:00:20 server kernel: [   20.000000] Normal log line",
		"Feb 28 10:00:21 server kernel: [   21.000000] I/O error on device sda1",
		"Feb 28 10:00:22 server kernel: [   22.000000] Call Trace:",
		"Feb 28 10:00:23 server kernel: [   23.000000] soft lockup - CPU#0 stuck for 22s!",
	)

	// Write content to file
	err := os.WriteFile(logFile, []byte(strings.Join(content, "\n")), 0644)
	if err != nil {
		t.Fatalf("Failed to write temp log file: %v", err)
	}

	// Initialize LogDoctorTuner
	distro := &DistroManager{Type: DistroDebian} // Mock distro
	ld := NewLogDoctorTuner(distro)

	// Keywords to search for
	keywords := []string{
		"Out of memory",
		"I/O error",
		"Call Trace",
		"soft lockup",
		"Non-existent error",
	}

	// Run ScanLog
	results, err := ld.ScanLog(logFile, keywords)
	if err != nil {
		t.Fatalf("ScanLog failed: %v", err)
	}

	// Assertions
	// "Out of memory" appears 10 times, should only return last 5
	if len(results["Out of memory"]) != 5 {
		t.Errorf("Expected 5 'Out of memory' errors, got %d", len(results["Out of memory"]))
	}

	// Check if the returned lines are indeed the last 5 (process 106 to 110)
	lastLine := results["Out of memory"][4]
	if !strings.Contains(lastLine, "process 110") {
		t.Errorf("Expected last OOM to be process 110, got: %s", lastLine)
	}
	firstLine := results["Out of memory"][0]
	if !strings.Contains(firstLine, "process 106") {
		t.Errorf("Expected first returned OOM to be process 106, got: %s", firstLine)
	}

	// "I/O error" appears once
	if len(results["I/O error"]) != 1 {
		t.Errorf("Expected 1 'I/O error', got %d", len(results["I/O error"]))
	}

	// "Call Trace" appears once
	if len(results["Call Trace"]) != 1 {
		t.Errorf("Expected 1 'Call Trace' errors, got %d", len(results["Call Trace"]))
	}

	// "soft lockup" appears once
	if len(results["soft lockup"]) != 1 {
		t.Errorf("Expected 1 'soft lockup', got %d", len(results["soft lockup"]))
	}

	// "Non-existent error" should not appear
	if len(results["Non-existent error"]) != 0 {
		t.Errorf("Expected 0 'Non-existent error', got %d", len(results["Non-existent error"]))
	}
}

func BenchmarkScanLog(b *testing.B) {
	// Create a larger temporary log file
	tmpDir := b.TempDir()
	logFile := filepath.Join(tmpDir, "bench.log")

	// Create a 1MB log file with scattered keywords
	f, err := os.Create(logFile)
	if err != nil {
		b.Fatalf("Failed to create bench log file: %v", err)
	}
	defer f.Close()

	line := "Feb 28 10:00:00 server kernel: [    0.000000] Normal log line with some text to fill space\n"
	errorLine := "Feb 28 10:00:00 server kernel: [    0.000000] Out of memory: Kill process 123 (bad-app)\n"

	for i := 0; i < 10000; i++ {
		if i%100 == 0 {
			f.WriteString(errorLine)
		} else {
			f.WriteString(line)
		}
	}

	distro := &DistroManager{Type: DistroDebian}
	ld := NewLogDoctorTuner(distro)
	keywords := []string{"Out of memory", "I/O error", "Call Trace"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ld.ScanLog(logFile, keywords)
	}
}
