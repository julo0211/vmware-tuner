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

// ScanLog scans a file for keywords and returns the last 5 matching lines per keyword.
func (ld *LogDoctorTuner) ScanLog(logPath string, keywords []string) (map[string][]string, error) {
	file, err := os.Open(logPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	results := make(map[string][]string)
	scanner := bufio.NewScanner(file)

	// Pre-calculate lowercase keywords for efficiency
	lowerKeywords := make([]string, len(keywords))
	for i, kw := range keywords {
		lowerKeywords[i] = strings.ToLower(kw)
	}

	for scanner.Scan() {
		line := scanner.Text()
		lineLower := strings.ToLower(line)

		for i, kwLower := range lowerKeywords {
			if strings.Contains(lineLower, kwLower) {
				kw := keywords[i] // Use original case for the map key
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
		results, err := ld.ScanLog(logFile, keywords)
		if err == nil {
			// Iterate over keywords to maintain order
			for _, kw := range keywords {
				if matches, ok := results[kw]; ok && len(matches) > 0 {
					PrintWarning("Found '%s' errors:", kw)
					for _, line := range matches {
						fmt.Println(line)
					}
					foundIssues = true
				}
			}
		} else {
			PrintError("Failed to scan log file: %v", err)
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
