package tuner

import (
	"fmt"
	"os"
	"strings"
)

// SwapTuner handles swap management
type SwapTuner struct{}

// NewSwapTuner creates a new swap tuner
func NewSwapTuner() *SwapTuner {
	return &SwapTuner{}
}

// swapActive reports whether any swap is active, using /proc/swaps (works
// on every kernel; `swapon --show` does not exist on older util-linux such
// as RHEL/CentOS 7).
func swapActive() bool {
	data, err := os.ReadFile("/proc/swaps")
	if err != nil {
		return false
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	return len(lines) > 1 // first line is the header
}

// fstabHasDevice reports whether an active (non-comment) fstab line already
// declares the given device, matching the first field exactly so a
// commented-out "#/swapfile" line does not count.
func fstabHasDevice(content, device string) bool {
	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		fields := strings.Fields(trimmed)
		if len(fields) > 0 && fields[0] == device {
			return true
		}
	}
	return false
}

// Run performs the swap check and creation
func (st *SwapTuner) Run(backup *BackupManager) error {
	PrintStep("Swap Manager")

	// 1. Check current swap
	if swapActive() {
		PrintSuccess("Swap is currently active:")
		if data, err := os.ReadFile("/proc/swaps"); err == nil {
			fmt.Println(string(data))
		}
		return nil
	}

	PrintWarning("No active swap detected!")
	PrintInfo("Running without swap can cause the OOM Killer to crash applications.")
	fmt.Println()

	if !AskUser("Create a 2GB swapfile?") {
		PrintInfo("Cancelled")
		return nil
	}

	swapFile := "/swapfile"
	createdByUs := !FileExists(swapFile)
	cleanup := func() {
		if createdByUs {
			os.Remove(swapFile)
		}
	}

	// 2. Create file
	PrintInfo("Creating 2GB swapfile at %s...", swapFile)
	// Try fallocate first (fast)
	if err := RunSilent("fallocate", "-l", "2G", swapFile); err != nil {
		PrintInfo("fallocate failed, trying dd...")
		if err := RunSilent("dd", "if=/dev/zero", "of="+swapFile, "bs=1M", "count=2048"); err != nil {
			cleanup()
			return fmt.Errorf("failed to create swapfile: %w", err)
		}
	}

	// 3. Permissions
	if err := os.Chmod(swapFile, 0600); err != nil {
		cleanup()
		return fmt.Errorf("failed to set swapfile permissions: %w", err)
	}

	// 4. Mkswap
	PrintInfo("Formatting swap...")
	if err := RunSilent("mkswap", swapFile); err != nil {
		cleanup()
		return fmt.Errorf("mkswap failed: %w", err)
	}

	// 5. Swapon
	PrintInfo("Activating swap...")
	if err := RunSilent("swapon", swapFile); err != nil {
		cleanup()
		return fmt.Errorf("swapon failed (note: swapfiles on btrfs need special handling): %w", err)
	}

	// 6. Persist in fstab (backed up like every other system file we touch)
	PrintInfo("Updating /etc/fstab...")
	if backup != nil {
		if err := backup.BackupFile("/etc/fstab"); err != nil {
			PrintWarning("Could not backup fstab: %v", err)
		}
	}

	content, err := os.ReadFile("/etc/fstab")
	if err != nil {
		PrintError("Failed to read fstab: %v", err)
		PrintWarning("Swap is active but NOT persistent: it will disappear at reboot")
		return fmt.Errorf("swap active but not persisted: %w", err)
	}

	if fstabHasDevice(string(content), swapFile) {
		PrintInfo("fstab entry already present")
	} else {
		newContent := string(content)
		if newContent != "" && !strings.HasSuffix(newContent, "\n") {
			newContent += "\n"
		}
		newContent += fmt.Sprintf("%s none swap sw 0 0\n", swapFile)
		if err := WriteFileAtomic("/etc/fstab", []byte(newContent), 0644); err != nil {
			PrintError("Failed to update fstab: %v", err)
			PrintWarning("Swap is active but NOT persistent: it will disappear at reboot")
			return fmt.Errorf("swap active but not persisted: %w", err)
		}
		PrintSuccess("Added to /etc/fstab")
	}

	PrintSuccess("Swap created successfully!")
	return nil
}
