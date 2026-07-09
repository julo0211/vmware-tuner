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

var logKeywords = []string{
	"out of memory",
	"kill process",
	"i/o error",
	"scsi error",
	"call trace",
	"soft lockup",
	"segfault",
	"ext4-fs error",
	"xfs_want_corrupt",
}

// matchKeyword returns the first keyword contained in line (case-insensitive)
// or "".
func matchKeyword(line string) string {
	lower := strings.ToLower(line)
	for _, kw := range logKeywords {
		if strings.Contains(lower, kw) {
			return kw
		}
	}
	return ""
}

// Run performs the log scan
func (ld *LogDoctorTuner) Run() error {
	PrintStep("Log Doctor (Troubleshoot)")

	foundIssues := false
	scannedSources := 0

	// 1. Check dmesg (Kernel Ring Buffer)
	PrintInfo("Scanning kernel ring buffer (dmesg)...")
	out, err := exec.Command("dmesg").Output()
	if err != nil {
		PrintWarning("Could not read dmesg: %v", err)
	} else {
		scannedSources++
		lines := strings.Split(string(out), "\n")
		// Check last 1000 lines to avoid noise from boot time if uptime is long
		start := 0
		if len(lines) > 1000 {
			start = len(lines) - 1000
		}

		for _, line := range lines[start:] {
			if matchKeyword(line) != "" {
				PrintWarning("Found in dmesg: %s", line)
				foundIssues = true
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
	if err != nil {
		PrintInfo("Log file not readable: %s", logFile)
	} else {
		scannedSources++
		// Keep the last 5 matching lines per keyword (single pass, no shell)
		matches := make(map[string][]string)
		scanner := bufio.NewScanner(file)
		scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for scanner.Scan() {
			line := scanner.Text()
			if kw := matchKeyword(line); kw != "" {
				matches[kw] = append(matches[kw], line)
				if len(matches[kw]) > 5 {
					matches[kw] = matches[kw][1:]
				}
			}
		}
		if err := scanner.Err(); err != nil {
			PrintWarning("Error while scanning %s: %v", logFile, err)
		}
		file.Close()

		for _, kw := range logKeywords {
			if lines, ok := matches[kw]; ok {
				PrintWarning("Found '%s' errors:", kw)
				for _, line := range lines {
					fmt.Println("  " + line)
				}
				foundIssues = true
			}
		}
	}

	switch {
	case scannedSources == 0:
		PrintWarning("No log source could be scanned; nothing was checked.")
	case foundIssues:
		fmt.Println()
		PrintInfo("Issues were found. Please investigate the logs further.")
	default:
		PrintSuccess("No critical errors found in recent logs.")
	}

	return nil
}
