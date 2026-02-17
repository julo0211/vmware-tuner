package tuner

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

// LogDoctorTuner handles log scanning
type LogDoctorTuner struct {
	Distro  *DistroManager
	LogPath string
}

// NewLogDoctorTuner creates a new log doctor
func NewLogDoctorTuner(distro *DistroManager) *LogDoctorTuner {
	ld := &LogDoctorTuner{
		Distro: distro,
	}

	// Set default log path
	if distro.Type == DistroRHEL {
		ld.LogPath = "/var/log/messages"
	} else {
		ld.LogPath = "/var/log/syslog"
	}

	return ld
}

// Run performs the log scan
func (ld *LogDoctorTuner) Run() error {
	PrintStep("Log Doctor (Troubleshoot)")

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

	foundIssues := false

	// 1. Check dmesg (Kernel Ring Buffer)
	PrintInfo("Scanning kernel ring buffer (dmesg)...")

	// Use stream processing for dmesg to avoid loading entire output into RAM
	// We only care about the last 1000 lines to avoid boot-time noise
	dmesgCmd := exec.Command("dmesg")
	stdout, err := dmesgCmd.StdoutPipe()
	if err == nil {
		if err := dmesgCmd.Start(); err == nil {
			// Read last 1000 lines from stream
			lines, err := readLastNLines(stdout, 1000)
			if err == nil {
				// Scan these lines for keywords
				for _, line := range lines {
					for _, kw := range keywords {
						if strings.Contains(line, kw) {
							PrintWarning("Found in dmesg: %s", line)
							foundIssues = true
						}
					}
				}
			}
			// Wait for command to finish (ignore exit code as dmesg might fail if pipe closed early?)
			// Actually we read until EOF so dmesg should be done or close to it.
			_ = dmesgCmd.Wait()
		}
	} else {
		// Fallback or error handling? Original code ignored error silently if Exec failed
	}

	// 2. Check System Log
	PrintInfo("Scanning system log (%s)...", ld.LogPath)

	file, err := os.Open(ld.LogPath)
	if err == nil {
		defer file.Close()

		// Scan file using buffered I/O, avoiding grep/tail processes
		matches, err := scanStream(file, keywords, 5)
		if err == nil {
			for _, kw := range keywords {
				if lines, ok := matches[kw]; ok && len(lines) > 0 {
					PrintWarning("Found '%s' errors:", kw)
					for _, line := range lines {
						fmt.Println(line)
					}
					foundIssues = true
				}
			}
		}
	} else {
		PrintInfo("Log file not found: %s", ld.LogPath)
	}

	if !foundIssues {
		PrintSuccess("No critical errors found in recent logs.")
	} else {
		fmt.Println()
		PrintInfo("Issues were found. Please investigate the logs further.")
	}

	return nil
}

// scanStream reads from reader and returns last maxMatches lines containing any keyword
func scanStream(r io.Reader, keywords []string, maxMatches int) (map[string][]string, error) {
	scanner := bufio.NewScanner(r)
	results := make(map[string][]string)

	for scanner.Scan() {
		line := scanner.Text()
		for _, kw := range keywords {
			if strings.Contains(line, kw) {
				if _, exists := results[kw]; !exists {
					results[kw] = make([]string, 0, maxMatches)
				}

				// Append to slice, keeping only last maxMatches
				if len(results[kw]) < maxMatches {
					results[kw] = append(results[kw], line)
				} else {
					// Shift to make room.
					// Note: simpler approach than ring buffer for small N
					copy(results[kw], results[kw][1:])
					results[kw][maxMatches-1] = line
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

// readLastNLines reads from reader and returns the last n lines using a ring buffer
func readLastNLines(r io.Reader, n int) ([]string, error) {
	scanner := bufio.NewScanner(r)
	ringBuffer := make([]string, n)
	count := 0

	for scanner.Scan() {
		ringBuffer[count%n] = scanner.Text()
		count++
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	// Reconstruct the ordered slice
	result := make([]string, 0, n)
	if count < n {
		result = ringBuffer[:count]
	} else {
		start := count % n
		result = append(result, ringBuffer[start:]...)
		result = append(result, ringBuffer[:start]...)
	}
	return result, nil
}
