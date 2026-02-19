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

// ScanLog efficiently scans a log file for keywords using buffered I/O
// It returns a map of keyword -> last 5 matching lines
func (ld *LogDoctorTuner) ScanLog(path string, keywords []string) (map[string][]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	results := make(map[string][]string)

	// Pre-process keywords for case-insensitive search
	lowerKeywords := make([]string, len(keywords))
	for i, kw := range keywords {
		lowerKeywords[i] = strings.ToLower(kw)
	}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		lowerLine := strings.ToLower(line)

		for i, kw := range lowerKeywords {
			if strings.Contains(lowerLine, kw) {
				originalKw := keywords[i]
				results[originalKw] = append(results[originalKw], line)
				// Keep only last 5 matches
				if len(results[originalKw]) > 5 {
					results[originalKw] = results[originalKw][1:]
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return results, nil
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
		// Use ScanLog for efficient buffered I/O instead of grep loop
		results, err := ld.ScanLog(logFile, keywords)
		if err != nil {
			PrintError("Failed to scan log file: %v", err)
		} else {
			for _, kw := range keywords {
				if matches, ok := results[kw]; ok && len(matches) > 0 {
					PrintWarning("Found '%s' errors:", kw)
					for _, match := range matches {
						fmt.Println(match)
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
