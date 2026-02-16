package tuner

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLogDoctor_Run(t *testing.T) {
	// 1. Setup temporary log file
	tmpDir, err := os.MkdirTemp("", "vmware-tuner-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	logFile := filepath.Join(tmpDir, "syslog")
	content := `Jun 14 10:00:00 server kernel: [    0.000000] Normal boot log
Jun 14 10:00:01 server kernel: [   10.000000] Out of memory: Kill process 123 (bad-app)
Jun 14 10:00:02 server kernel: [   10.000000] Another normal line
Jun 14 10:00:03 server kernel: [   11.000000] I/O error on device sda1
Jun 14 10:00:04 server kernel: [   12.000000] segfault at 0 ip 0 sp 0 error 4 in libc-2.31.so
Jun 14 10:00:05 server kernel: [   13.000000] Call Trace:
Jun 14 10:00:06 server kernel: [   13.000000]  [<ffffffff81000000>] ? some_func+0x10/0x20
`
	if err := os.WriteFile(logFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create temp log file: %v", err)
	}

	// 2. Mock DistroManager
	dm := &DistroManager{
		Type: DistroDebian,
		Name: "Debian Test",
	}

	tuner := NewLogDoctorTuner(dm)
	// Inject the custom log path
	tuner.LogPath = logFile

	// Capture stdout
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err = tuner.Run()

	w.Close()
	os.Stdout = oldStdout

	if err != nil {
		t.Errorf("Run() failed: %v", err)
	}

	out, _ := io.ReadAll(r)
	output := string(out)

	// Assertions
	expectedKeywords := []string{
		"Out of memory",
		"I/O error",
		"segfault",
		"Call Trace",
	}

	for _, kw := range expectedKeywords {
		if !strings.Contains(output, kw) {
			t.Errorf("Expected output to contain keyword '%s', but it didn't.\nOutput:\n%s", kw, output)
		}
	}

	// Check that normal lines are NOT present
	if strings.Contains(output, "Normal boot log") {
		t.Errorf("Output should not contain non-matching lines.")
	}
}
