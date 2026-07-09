package tuner

import (
	"fmt"
	"os/exec"
)

// TimeSyncTuner handles time synchronization
type TimeSyncTuner struct {
	Distro *DistroManager
}

// NewTimeSyncTuner creates a new time sync tuner
func NewTimeSyncTuner(distro *DistroManager) *TimeSyncTuner {
	return &TimeSyncTuner{
		Distro: distro,
	}
}

// enableChrony enables and starts chrony, whose unit is chronyd on RHEL and
// chrony on Debian.
func enableChrony() error {
	err := RunSilent("systemctl", "enable", "--now", "chronyd")
	if err != nil {
		err = RunSilent("systemctl", "enable", "--now", "chrony")
	}
	return err
}

// Run performs the time sync check and fix
func (t *TimeSyncTuner) Run(hasInternet bool) error {
	PrintStep("Time Synchronization Doctor")

	// 1. Check for existing NTP services (ntpd is the RHEL/classic name)
	services := []string{"chronyd", "ntp", "ntpd", "systemd-timesyncd"}
	activeService := ""

	for _, svc := range services {
		cmd := exec.Command("systemctl", "is-active", svc)
		if err := cmd.Run(); err == nil {
			activeService = svc
			break
		}
	}

	if activeService != "" {
		PrintSuccess("Time synchronization is active via: %s", activeService)

		// Force sync
		PrintInfo("Forcing time synchronization...")
		if activeService == "chronyd" {
			if err := RunSilent("chronyc", "makestep"); err != nil {
				PrintWarning("chronyc makestep: %v", err)
			}
		} else if activeService == "systemd-timesyncd" {
			// systemd-timesyncd doesn't have a simple force command, restart triggers it
			if err := RunSilent("systemctl", "restart", "systemd-timesyncd"); err != nil {
				PrintWarning("Failed to restart systemd-timesyncd: %v", err)
			}
		}

		// Ensure VMware Tools sync is disabled to avoid conflict
		if _, err := exec.LookPath("vmware-toolbox-cmd"); err == nil {
			PrintInfo("Disabling VMware Tools periodic time sync (best practice with NTP)...")
			if err := RunSilent("vmware-toolbox-cmd", "timesync", "disable"); err != nil {
				PrintWarning("Could not disable VMware Tools time sync: %v", err)
				PrintWarning("NTP and host sync may conflict; disable one of them manually.")
			}
		} else {
			PrintInfo("vmware-toolbox-cmd not found; skipping VMware Tools sync check")
		}

		return nil
	}

	PrintWarning("No active NTP service found!")

	// 2. If no NTP, offer to enable VMware Tools sync or install chrony
	fmt.Println()
	fmt.Println("Options:")

	if hasInternet {
		fmt.Println("  [1] Install/Enable Chrony (Recommended)")
	} else {
		PrintInfo("  [1] Install Chrony (Unavailable - Offline)")
	}
	fmt.Println("  [2] Enable VMware Tools Host Sync (Fallback)")
	fmt.Println("  [3] Skip")
	fmt.Print("Choice: ")

	choice, _ := ReadLine()

	switch choice {
	case "1":
		if !hasInternet {
			PrintWarning("Cannot install Chrony in offline mode. Please use VMware Tools Sync.")
			return nil
		}
		if err := t.Distro.InstallPackage("chrony"); err != nil {
			return err
		}
		if err := enableChrony(); err != nil {
			return fmt.Errorf("chrony installed but could not be started: %w", err)
		}
		if err := RunSilent("chronyc", "makestep"); err != nil {
			PrintWarning("chronyc makestep: %v", err)
		}
		PrintSuccess("Chrony installed and running")
	case "2":
		if err := RunSilent("vmware-toolbox-cmd", "timesync", "enable"); err != nil {
			return fmt.Errorf("failed to enable vmtools sync: %w", err)
		}
		PrintSuccess("VMware Tools Host Sync enabled")
	default:
		PrintInfo("Skipping time sync")
	}

	return nil
}
