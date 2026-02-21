package tuner

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// LogDoctorTuner handles log scanning
type LogDoctorTuner struct {
	Distro *DistroManager
}

// NewLogDoctorTuner creates a new log doctor
func NewLogDoctorTuner(distro *DistroManager) *LogDoctorTuner {
	return &LogDoctorTuner{
		Distro: distro,
	}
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
	out, err := exec.Command("dmesg").Output()
	if err == nil {
		lines := strings.Split(string(out), "\n")
		// Check last 1000 lines to avoid noise from boot time if uptime is long
		start := 0
		if len(lines) > 1000 {
			start = len(lines) - 1000
		}

		for i := start; i < len(lines); i++ {
			line := lines[i]
			for _, kw := range keywords {
				if strings.Contains(line, kw) {
					PrintWarning("Found in dmesg: %s", line)
					foundIssues = true
				}
			}
		}
	}

	// 2. Check System Log
	logFile := "/var/log/syslog"
	if ld.Distro.Type == DistroRHEL {
		logFile = "/var/log/messages"
	}

	PrintInfo("Scanning system log (%s)...", logFile)
	if _, err := os.Stat(logFile); err == nil {
		// Use native Go scanner for efficiency (single pass, no external processes)
		results, err := ld.ScanLog(logFile, keywords)
		if err != nil {
			PrintWarning("Failed to scan log file: %v", err)
		} else {
			for _, kw := range keywords {
				if lines, ok := results[kw]; ok && len(lines) > 0 {
					PrintWarning("Found '%s' errors:", kw)
					for _, line := range lines {
						fmt.Println(line)
					}
					foundIssues = true
				}
			}
		}
	} else {
		PrintInfo("Log file not found: %s", logFile)
	}

	if !foundIssues {
		PrintSuccess("No critical errors found in recent logs.")
	} else {
		fmt.Println()
		PrintInfo("Issues were found. Please investigate the logs further.")
	}

	return nil
}

// ScanLog scans a log file efficiently for keywords, returning the last 5 matches for each.
// It avoids spawning external grep processes and reads the file only once.
func (ld *LogDoctorTuner) ScanLog(path string, keywords []string) (map[string][]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}
	defer file.Close()

	// Pre-lowercase keywords for case-insensitive matching
	lowerKeywords := make(map[string]string) // lower -> original
	for _, kw := range keywords {
		lowerKeywords[strings.ToLower(kw)] = kw
	}

	results := make(map[string][]string)
	scanner := bufio.NewScanner(file)

	// Increase buffer size if needed, but default 64k is usually fine for log lines
	// scanner.Buffer(make([]byte, 64*1024), 1024*1024)

	for scanner.Scan() {
		line := scanner.Text()
		lowerLine := strings.ToLower(line)

		for lkw, originalKw := range lowerKeywords {
			if strings.Contains(lowerLine, lkw) {
				// Append and keep only last 5
				matches := results[originalKw]
				matches = append(matches, line)
				if len(matches) > 5 {
					// Remove first element to keep last 5
					matches = matches[1:]
				}
				results[originalKw] = matches
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading log file: %w", err)
	}

	return results, nil
}
