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
	Distro  *DistroManager
	LogPath string
}

// NewLogDoctorTuner creates a new log doctor
func NewLogDoctorTuner(distro *DistroManager) *LogDoctorTuner {
	ld := &LogDoctorTuner{
		Distro: distro,
	}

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
	PrintInfo("Scanning system log (%s)...", ld.LogPath)
	if file, err := os.Open(ld.LogPath); err == nil {
		defer file.Close()

		// Map to store up to 5 last matches per keyword
		matches := make(map[string][]string)
		scanner := bufio.NewScanner(file)

		// Pre-compute lower case keywords for efficiency
		lowerKeywords := make([]string, len(keywords))
		for i, kw := range keywords {
			lowerKeywords[i] = strings.ToLower(kw)
		}

		for scanner.Scan() {
			line := scanner.Text()
			lineLower := strings.ToLower(line)
			for i, kw := range keywords {
				if strings.Contains(lineLower, lowerKeywords[i]) {
					// Append to slice
					if len(matches[kw]) >= 5 {
						// Shift left (drop oldest)
						matches[kw] = matches[kw][1:]
					}
					matches[kw] = append(matches[kw], line)
				}
			}
		}

		if err := scanner.Err(); err != nil {
			PrintError("Error reading log file: %v", err)
		}

		// Print results in order of keywords
		for _, kw := range keywords {
			if lines, ok := matches[kw]; ok && len(lines) > 0 {
				PrintWarning("Found '%s' errors:", kw)
				for _, line := range lines {
					fmt.Println(line)
				}
				foundIssues = true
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
