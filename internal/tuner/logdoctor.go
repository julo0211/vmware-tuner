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
		// Use native Go scanning for efficiency and to prevent command injection
		results := scanLogFile(logFile, keywords)

		for _, kw := range keywords {
			if lines, ok := results[strings.ToLower(kw)]; ok && len(lines) > 0 {
				PrintWarning("Found '%s' errors:", kw)
				for _, line := range lines {
					fmt.Println(line)
				}
				foundIssues = true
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

// scanLogFile single-pass scans a log file for specific keywords case-insensitively,
// keeping only the last 5 occurrences to avoid memory bloat.
func scanLogFile(logFile string, keywords []string) map[string][]string {
	results := make(map[string][]string)

	f, err := os.Open(logFile)
	if err != nil {
		return results
	}
	defer f.Close()

	// Pre-lowercase keywords for faster matching
	lowerKeywords := make([]string, len(keywords))
	for i, kw := range keywords {
		lowerKeywords[i] = strings.ToLower(kw)
	}

	// Create a new scanner
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		lowerLine := strings.ToLower(line)

		for _, lowerKw := range lowerKeywords {
			if strings.Contains(lowerLine, lowerKw) {
				results[lowerKw] = append(results[lowerKw], line)
				if len(results[lowerKw]) > 5 {
					results[lowerKw] = results[lowerKw][1:]
				}
			}
		}
	}

	return results
}
