package tuner

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// NetworkTuner handles network optimization
type NetworkTuner struct {
	ServicePath string
	DryRun      bool
}

// NewNetworkTuner creates a new network tuner
func NewNetworkTuner(dryRun bool) *NetworkTuner {
	return &NetworkTuner{
		ServicePath: "/etc/systemd/system/network-tuning.service",
		DryRun:      dryRun,
	}
}

// GetSystemdService returns the systemd service for network tuning.
// The interface filter matches en* (ens/enp/eno predictable naming) and
// eth*; the ethtool driver check then restricts changes to vmxnet3.
func (nt *NetworkTuner) GetSystemdService() string {
	return `[Unit]
Description=Network Performance Tuning for VMware
After=network-online.target
Wants=network-online.target

[Service]
Type=oneshot
RemainAfterExit=yes

# Increase ring buffers (ONLY for vmxnet3 to avoid e1000 hangs)
ExecStart=/bin/bash -c 'for iface in $(/usr/bin/ls /sys/class/net/ | /usr/bin/grep -E "^(en|eth)"); do if /usr/sbin/ethtool -i $iface | /usr/bin/grep -q "driver: vmxnet3"; then /usr/sbin/ethtool -G $iface rx 4096 tx 4096 2>/dev/null || true; fi; done'

# Enable hardware offloading features (ONLY for vmxnet3)
ExecStart=/bin/bash -c 'for iface in $(/usr/bin/ls /sys/class/net/ | /usr/bin/grep -E "^(en|eth)"); do if /usr/sbin/ethtool -i $iface | /usr/bin/grep -q "driver: vmxnet3"; then /usr/sbin/ethtool -K $iface gso on gro on tso on 2>/dev/null || true; fi; done'

# Set interrupt coalescing (ONLY for vmxnet3)
ExecStart=/bin/bash -c 'for iface in $(/usr/bin/ls /sys/class/net/ | /usr/bin/grep -E "^(en|eth)"); do if /usr/sbin/ethtool -i $iface | /usr/bin/grep -q "driver: vmxnet3"; then /usr/sbin/ethtool -C $iface rx-usecs 10 tx-usecs 10 2>/dev/null || true; fi; done'

[Install]
WantedBy=multi-user.target
`
}

// Apply applies network optimizations
func (nt *NetworkTuner) Apply(backup *BackupManager) error {
	PrintStep("Configuring network optimizations")

	service := nt.GetSystemdService()

	if nt.DryRun {
		PrintInfo("Would create: %s", nt.ServicePath)
		PrintInfo("Service file preview:")
		fmt.Println(service)
		return nil
	}

	// Backup existing service if it exists
	if err := backup.BackupFile(nt.ServicePath); err != nil {
		return fmt.Errorf("failed to backup network service: %w", err)
	}

	// Write systemd service
	if err := WriteFileAtomic(nt.ServicePath, []byte(service), 0644); err != nil {
		return fmt.Errorf("failed to write network service: %w", err)
	}

	PrintSuccess("Created %s", nt.ServicePath)

	// Reload systemd
	PrintInfo("Reloading systemd daemon...")
	if err := RunSilent("systemctl", "daemon-reload"); err != nil {
		PrintWarning("Failed to reload systemd: %v", err)
	}

	// Enable the service
	PrintInfo("Enabling network tuning service...")
	enableErr := RunSilent("systemctl", "enable", "network-tuning.service")
	if enableErr != nil {
		PrintWarning("Failed to enable service: %v", enableErr)
	}

	// Start the service (apply changes now)
	PrintInfo("Starting network tuning service...")
	startErr := RunSilent("systemctl", "start", "network-tuning.service")
	if startErr != nil {
		PrintWarning("Failed to start service: %v", startErr)
		if enableErr != nil {
			PrintError("Service neither started nor enabled: network tuning is NOT active")
			return fmt.Errorf("network tuning service could not be enabled or started")
		}
		PrintWarning("Network tuning will be applied on next boot")
	} else {
		PrintSuccess("Network tuning applied immediately")
	}

	return nil
}

// ShowCurrent displays current network settings
func (nt *NetworkTuner) ShowCurrent() error {
	PrintStep("Current network interface settings")

	// Get network interfaces
	interfaces, err := nt.getNetworkInterfaces()
	if err != nil {
		return err
	}

	for _, iface := range interfaces {
		fmt.Printf("\n  Interface: %s\n", iface)

		// Get ring buffer settings
		cmd := exec.Command("ethtool", "-g", iface)
		if output, err := cmd.Output(); err == nil {
			lines := strings.Split(string(output), "\n")
			for _, line := range lines {
				if strings.Contains(line, "Current") || strings.Contains(line, "RX") || strings.Contains(line, "TX") {
					fmt.Printf("    %s\n", strings.TrimSpace(line))
				}
			}
		}

		// Get offload features
		cmd = exec.Command("ethtool", "-k", iface)
		if output, err := cmd.Output(); err == nil {
			features := []string{"tcp-segmentation-offload", "generic-receive-offload", "generic-segmentation-offload"}
			lines := strings.Split(string(output), "\n")
			for _, line := range lines {
				for _, feature := range features {
					if strings.Contains(line, feature+":") {
						fmt.Printf("    %s\n", strings.TrimSpace(line))
					}
				}
			}
		}
	}

	return nil
}

// getNetworkInterfaces returns ethernet-style interfaces (en*/eth*),
// covering both legacy (eth0) and predictable (ens192, enp0s3, eno1) names.
func (nt *NetworkTuner) getNetworkInterfaces() ([]string, error) {
	entries, err := os.ReadDir("/sys/class/net")
	if err != nil {
		return nil, fmt.Errorf("failed to read /sys/class/net: %w", err)
	}

	var interfaces []string
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, "en") || strings.HasPrefix(name, "eth") {
			interfaces = append(interfaces, name)
		}
	}
	return interfaces, nil
}

// Verify checks that the network tuning service exists and is enabled.
func (nt *NetworkTuner) Verify() error {
	if _, err := os.Stat(nt.ServicePath); os.IsNotExist(err) {
		return fmt.Errorf("network tuning service not found: %s", nt.ServicePath)
	}

	PrintSuccess("Network tuning service exists")

	// `systemctl is-enabled` exits non-zero for a disabled unit while still
	// printing the state, so the output must be read regardless of the error
	out, _ := exec.Command("systemctl", "is-enabled", "network-tuning.service").CombinedOutput()
	status := strings.TrimSpace(string(out))
	if status != "enabled" {
		return fmt.Errorf("network tuning service is not enabled (state: %s)", status)
	}

	PrintSuccess("Network tuning service is enabled")
	return nil
}
