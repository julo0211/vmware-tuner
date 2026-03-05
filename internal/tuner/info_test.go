package tuner

import (
	"bufio"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

func BenchmarkInfoOld(b *testing.B) {
	for i := 0; i < b.N; i++ {
		exec.Command("bash", "-c", "grep -c processor /proc/cpuinfo").Output()
		exec.Command("bash", "-c", "free -h | grep Mem").Output()
		exec.Command("hostname", "-I").Output()
	}
}

func BenchmarkInfoNew(b *testing.B) {
	for i := 0; i < b.N; i++ {
		// CPU
		_ = runtime.NumCPU()

		// Memory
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
			_ = formatBytes(total * 1024)
			_ = formatBytes(used * 1024)
		}

		// IP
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
			_ = firstIp
		}
	}
}
