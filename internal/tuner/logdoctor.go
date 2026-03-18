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
	file, err := os.Open(logFile)
	if err == nil {
		defer file.Close()

		// Pre-lowercase keywords for case-insensitive matching
		// and initialize buffers to store up to 5 matches per keyword.
		lowerKeywords := make([]string, len(keywords))
		matches := make([][]string, len(keywords))
		for i, kw := range keywords {
			lowerKeywords[i] = strings.ToLower(kw)
			matches[i] = make([]string, 0, 5) // Capacity for tail -n 5
		}

		// Read file once using buffered I/O, replacing inefficient bash -c grep calls.
		// This significantly reduces memory allocations, avoids spawning multiple sub-shells,
		// and prevents potential command injection via the bash invocation.
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := scanner.Text()
			lowerLine := strings.ToLower(line)
			for i, lkw := range lowerKeywords {
				if strings.Contains(lowerLine, lkw) {
					matches[i] = append(matches[i], line)
					// Keep only the last 5 matches (tail -n 5)
					if len(matches[i]) > 5 {
						matches[i] = matches[i][1:]
					}
				}
			}
		}

		if err := scanner.Err(); err != nil {
			PrintWarning("Error reading log file: %v", err)
		}

		for i, kw := range keywords {
			if len(matches[i]) > 0 {
				PrintWarning("Found '%s' errors:", kw)
				for _, match := range matches[i] {
					fmt.Println(match)
				}
				foundIssues = true
			}
		}
	} else {
		PrintInfo("Log file not found or inaccessible: %s", logFile)
	}

	if !foundIssues {
		PrintSuccess("No critical errors found in recent logs.")
	} else {
		fmt.Println()
		PrintInfo("Issues were found. Please investigate the logs further.")
	}

	return nil
}
