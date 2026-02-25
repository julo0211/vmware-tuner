package tuner

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func createTempLogFile(lines int, keywords []string) (string, error) {
	f, err := os.CreateTemp("", "testlog")
	if err != nil {
		return "", err
	}
	defer f.Close()

	w := bufio.NewWriter(f)
	for i := 0; i < lines; i++ {
		line := fmt.Sprintf("This is line number %d\n", i)
		if i%100 == 0 && len(keywords) > 0 {
			kw := keywords[i%len(keywords)]
			// Inject keyword in mixed case to test case-insensitivity
			line = fmt.Sprintf("This is a line with error: %s occurred at %d\n", strings.ToUpper(kw), i)
		}
		_, err := w.WriteString(line)
		if err != nil {
			return "", err
		}
	}
	w.Flush()
	return f.Name(), nil
}

func TestScanLog(t *testing.T) {
	keywords := []string{"Error", "Fail", "Critical"}
	logFile, err := createTempLogFile(1000, keywords)
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(logFile)

	// Use the actual implementation from logdoctor.go
	matches, err := scanLogFile(logFile, keywords)
	if err != nil {
		t.Fatalf("scanLogFile failed: %v", err)
	}

	foundCount := 0
	for _, lines := range matches {
		if len(lines) > 5 {
			t.Errorf("Expected max 5 matches, got %d", len(lines))
		}
		foundCount += len(lines)
		for _, line := range lines {
			found := false
			for _, kw := range keywords {
				if strings.Contains(strings.ToLower(line), strings.ToLower(kw)) {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("Match '%s' does not contain any keyword", line)
			}
		}
	}

	if foundCount == 0 {
		t.Errorf("Expected matches, got none")
	}
}

func BenchmarkScanLogNative(b *testing.B) {
	keywords := []string{"Out of memory", "Kill process", "I/O error", "SCSI error"}
	logFile, err := createTempLogFile(10000, keywords)
	if err != nil {
		b.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(logFile)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = scanLogFile(logFile, keywords)
	}
}

func BenchmarkScanLogExec(b *testing.B) {
	keywords := []string{"Out of memory", "Kill process", "I/O error", "SCSI error"}
	logFile, err := createTempLogFile(10000, keywords)
	if err != nil {
		b.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(logFile)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, kw := range keywords {
			// Simulating the original implementation logic roughly
			// We skip 'tail' and 'bash' to give exec a fighting chance,
			// checking just grep overhead vs Go native
			cmd := exec.Command("grep", "-i", kw, logFile)
			_, _ = cmd.Output()
		}
	}
}
