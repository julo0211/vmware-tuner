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
		// Native Go scanning (faster than grep)
		matches, err := ld.scanLogFile(logFile, keywords)
		if err != nil {
			PrintWarning("Failed to scan log file: %v", err)
		} else {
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

// scanLogFile scans a log file for keywords and returns the last 5 matches for each keyword
func (ld *LogDoctorTuner) scanLogFile(path string, keywords []string) (map[string][]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// Pre-process keywords to lowercase for case-insensitive matching
	lowerKeywords := make(map[string]string)
	for _, kw := range keywords {
		lowerKeywords[kw] = strings.ToLower(kw)
	}

	results := make(map[string][]string)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		lineLower := strings.ToLower(line)

		for kw, kwLower := range lowerKeywords {
			if strings.Contains(lineLower, kwLower) {
				results[kw] = append(results[kw], line)
				// Keep only the last 5 matches
				if len(results[kw]) > 5 {
					results[kw] = results[kw][1:]
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return results, nil
}
