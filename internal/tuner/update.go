package tuner

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// UpdateTuner handles system updates
type UpdateTuner struct {
	Distro *DistroManager
}

// NewUpdateTuner creates a new update tuner
func NewUpdateTuner(distro *DistroManager) *UpdateTuner {
	return &UpdateTuner{
		Distro: distro,
	}
}

// Run performs the update
func (ut *UpdateTuner) Run(hasInternet bool) error {
	PrintStep("Safe System Update")

	if !hasInternet {
		// Offline is an expected condition, not a failure
		PrintWarning("Mode Hors-Ligne activé : Pas de mises à jour système possibles.")
		return nil
	}

	// 1. Check Disk Space
	PrintInfo("Checking disk space...")
	cmd := exec.Command("df", "--output=avail", "/")
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("failed to check disk space: %w", err)
	}

	// Output is two lines: a header then the available 1K blocks
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) < 2 {
		PrintWarning("Could not parse df output; skipping disk space check")
	} else {
		avail, err := strconv.ParseInt(strings.TrimSpace(lines[1]), 10, 64)
		if err != nil {
			PrintWarning("Could not parse available space (%q); skipping disk space check", lines[1])
		} else {
			availMB := avail / 1024
			if availMB < 1000 {
				PrintError("Insufficient disk space! Only %d MB free.", availMB)
				PrintInfo("At least 1000 MB is recommended for safe updates.")
				return fmt.Errorf("disk space check failed")
			}
			PrintSuccess("Disk space OK (%d MB free)", availMB)
		}
	}

	// 2. Run Update
	fmt.Println()
	PrintInfo("Ready to update system packages.")
	if !AskUser("Continue?") {
		PrintInfo("Cancelled")
		return nil
	}

	// Commands run interactively, one after the other, without a shell
	var updateCmds [][]string
	if ut.Distro.Type == DistroDebian {
		updateCmds = [][]string{{"apt-get", "update"}, {"apt-get", "upgrade"}}
	} else if ut.Distro.Type == DistroRHEL {
		manager := "yum"
		if _, err := exec.LookPath("dnf"); err == nil {
			manager = "dnf"
		}
		updateCmds = [][]string{{manager, "update"}}
	} else {
		return fmt.Errorf("unsupported distribution for auto-update")
	}

	for _, args := range updateCmds {
		updateCmd := exec.Command(args[0], args[1:]...)
		updateCmd.Stdout = os.Stdout
		updateCmd.Stderr = os.Stderr
		updateCmd.Stdin = os.Stdin
		if err := updateCmd.Run(); err != nil {
			return fmt.Errorf("update failed (%s): %w", strings.Join(args, " "), err)
		}
	}

	PrintSuccess("System updated successfully!")

	// 3. Check Reboot
	rebootNeeded := false
	if ut.Distro.Type == DistroDebian {
		if _, err := os.Stat("/var/run/reboot-required"); err == nil {
			rebootNeeded = true
		}
	} else if ut.Distro.Type == DistroRHEL {
		// needs-restarting -r exits 1 when a reboot is required; a missing
		// binary must not be mistaken for that signal
		if _, err := exec.LookPath("needs-restarting"); err != nil {
			PrintInfo("Cannot check reboot requirement (needs-restarting missing; install yum-utils)")
		} else if err := exec.Command("needs-restarting", "-r").Run(); err != nil {
			if _, isExit := err.(*exec.ExitError); isExit {
				rebootNeeded = true
			} else {
				PrintWarning("needs-restarting failed: %v", err)
			}
		}
	}

	if rebootNeeded {
		PrintWarning("A reboot is required to apply updates.")
		if AskUser("Reboot now?") {
			PrintInfo("Rebooting system...")
			if err := RunSilent("reboot"); err != nil {
				PrintError("Reboot failed: %v — reboot manually", err)
				return fmt.Errorf("reboot failed: %w", err)
			}
		}
	} else {
		PrintSuccess("No reboot required.")
	}

	return nil
}
