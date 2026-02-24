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
	if ld.Distro != nil && ld.Distro.Type == DistroRHEL {
		logFile = "/var/log/messages"
	}

	PrintInfo("Scanning system log (%s)...", logFile)
	if _, err := os.Stat(logFile); err == nil {
		// Use native Go scanning for efficiency and safety
		matches, err := ld.ScanLog(logFile, keywords)
		if err != nil {
			PrintError("Failed to scan log file: %v", err)
		} else {
			// Iterate over keywords to display results in defined order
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

// ScanLog reads the file at logPath and returns the last 5 occurrences of any keyword.
// It uses buffered I/O to avoid loading the entire file into memory and avoids
// spawning external processes (grep/tail) for performance and security.
func (ld *LogDoctorTuner) ScanLog(logPath string, keywords []string) (map[string][]string, error) {
	file, err := os.Open(logPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// Prepare result map
	results := make(map[string][]string)

	// Pre-calculate lowercased keywords to avoid repeated allocation in hot loop
	type scanTarget struct {
		original string
		lower    string
	}
	targets := make([]scanTarget, len(keywords))
	for i, kw := range keywords {
		targets[i] = scanTarget{
			original: kw,
			lower:    strings.ToLower(kw),
		}
	}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		lineLower := strings.ToLower(line)

		for _, target := range targets {
			// Case-insensitive check using pre-calculated lowercased keyword
			if strings.Contains(lineLower, target.lower) {
				kw := target.original
				// Append and keep only last 5
				results[kw] = append(results[kw], line)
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
