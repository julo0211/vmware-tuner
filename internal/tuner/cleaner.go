package tuner

import (
	"fmt"
	"os"
	"os/exec"
)

// CleanerTuner handles system cleaning
type CleanerTuner struct {
	Distro *DistroManager
}

// NewCleanerTuner creates a new cleaner
func NewCleanerTuner(distro *DistroManager) *CleanerTuner {
	return &CleanerTuner{
		Distro: distro,
	}
}

// Run performs the cleaning
func (ct *CleanerTuner) Run() error {
	PrintStep("System Cleaner")

	PrintInfo("This will:")
	PrintInfo("  - Clean package manager cache")
	PrintInfo("  - Remove unused packages (autoremove)")
	PrintInfo("  - Vacuum system logs (keep last 3 days)")
	fmt.Println()

	if !AskUser("Continue?") {
		PrintInfo("Cancelled")
		return nil
	}

	// 1. Clean Package Cache
	PrintInfo("Cleaning package cache...")
	var cleanErrs []error
	switch ct.Distro.Type {
	case DistroDebian:
		if err := RunSilent("apt-get", "clean"); err != nil {
			cleanErrs = append(cleanErrs, err)
		}
		if err := RunSilent("apt-get", "autoremove", "-y"); err != nil {
			cleanErrs = append(cleanErrs, err)
		}
	case DistroRHEL:
		manager := "yum"
		if _, err := exec.LookPath("dnf"); err == nil {
			manager = "dnf"
		}
		if err := RunSilent(manager, "clean", "all"); err != nil {
			cleanErrs = append(cleanErrs, err)
		}
		if err := RunSilent(manager, "autoremove", "-y"); err != nil {
			cleanErrs = append(cleanErrs, err)
		}
	default:
		PrintWarning("Unknown distribution: package cache not cleaned")
	}
	if len(cleanErrs) > 0 {
		for _, err := range cleanErrs {
			PrintWarning("Package cleaning: %v", err)
		}
	} else if ct.Distro.Type != DistroUnknown {
		PrintSuccess("Package cache cleaned")
	}

	// 2. Vacuum Journal
	PrintInfo("Vacuuming system logs...")
	if err := RunSilent("journalctl", "--vacuum-time=3d"); err != nil {
		PrintWarning("Failed to vacuum journal: %v", err)
	} else {
		PrintSuccess("Logs vacuumed (kept 3 days)")
	}

	// 3. Show Free Space (display only; failure is not actionable here)
	PrintInfo("Current Disk Usage:")
	dfCmd := exec.Command("df", "-h", "/")
	dfCmd.Stdout = os.Stdout
	dfCmd.Stderr = os.Stderr
	_ = dfCmd.Run()

	return nil
}
