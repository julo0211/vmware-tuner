package tuner

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

// InfoTuner handles system info display
type InfoTuner struct{}

// NewInfoTuner creates a new info tuner
func NewInfoTuner() *InfoTuner {
	return &InfoTuner{}
}

// Run displays the info
func (it *InfoTuner) Run() error {
	PrintStep("System Information")

	// 1. OS Info
	osInfo := "Unknown"
	if data, err := os.ReadFile("/etc/os-release"); err == nil {
		lines := strings.Split(string(data), "\n")
		for _, line := range lines {
			if strings.HasPrefix(line, "PRETTY_NAME=") {
				osInfo = strings.Trim(line[12:], "\"")
				break
			}
		}
	}
	fmt.Printf("  %-20s: %s\n", "OS", osInfo)

	// 2. Kernel
	if out, err := exec.Command("uname", "-r").Output(); err == nil {
		fmt.Printf("  %-20s: %s", "Kernel", string(out))
	}

	// 3. CPU
	// Optimized: Replaced expensive exec "bash -c grep" with native Go runtime call
	fmt.Printf("  %-20s: %d\n", "vCPUs", runtime.NumCPU())

	// 4. Memory
	// Optimized: Replaced expensive exec "bash -c free" with native zero-allocation /proc/meminfo parsing
	if file, err := os.Open("/proc/meminfo"); err == nil {
		var total, free, available, buffers, cached uint64
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "MemTotal:") {
				total = parseMemInfoLine(line)
			} else if strings.HasPrefix(line, "MemFree:") {
				free = parseMemInfoLine(line)
			} else if strings.HasPrefix(line, "MemAvailable:") {
				available = parseMemInfoLine(line)
			} else if strings.HasPrefix(line, "Buffers:") {
				buffers = parseMemInfoLine(line)
			} else if strings.HasPrefix(line, "Cached:") {
				cached = parseMemInfoLine(line)
			}
		}
		file.Close()

		var used uint64
		if available > 0 && available < total {
			used = total - available
		} else {
			used = total - free - buffers - cached
			if used > total {
				used = total - free
			}
		}
		// Convert KB to Bytes then format
		fmt.Printf("  %-20s: %s (Used: %s)\n", "Memory", formatBytes(total*1024), formatBytes(used*1024))
	}

	// 5. IP Address
	// Optimized: Replaced expensive exec "hostname -I" with native net.InterfaceAddrs
	if addrs, err := net.InterfaceAddrs(); err == nil {
		var firstIp string
		for _, addr := range addrs {
			if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
				if ipnet.IP.To4() != nil {
					firstIp = ipnet.IP.String()
					break
				}
			}
		}
		if firstIp != "" {
			fmt.Printf("  %-20s: %s\n", "IP Address", firstIp)
		}
	}

	// 6. VM Tools Status
	fmt.Printf("  %-20s: ", "VMware Tools")
	if err := exec.Command("systemctl", "is-active", "vmtoolsd").Run(); err == nil {
		PrintSuccess("Running")
	} else {
		PrintWarning("Not Running")
	}

	return nil
}

// parseMemInfoLine extracts the numeric value (in KB) from a /proc/meminfo line
func parseMemInfoLine(line string) uint64 {
	fields := strings.Fields(line)
	if len(fields) >= 2 {
		val, _ := strconv.ParseUint(fields[1], 10, 64)
		return val
	}
	return 0
}

// formatBytes converts bytes to human-readable strings like `free -h`
func formatBytes(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := uint64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f%ci", float64(bytes)/float64(div), "KMGTPE"[exp])
}
