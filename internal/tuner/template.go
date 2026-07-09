package tuner

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// TemplateTuner handles VM sealing
type TemplateTuner struct{}

// NewTemplateTuner creates a new template tuner
func NewTemplateTuner() *TemplateTuner {
	return &TemplateTuner{}
}

// removeGlob deletes every file matching pattern. A pattern with no matches
// is not an error; a failed deletion is. exec.Command does not expand
// globs (no shell), which is why this exists.
func removeGlob(pattern string) error {
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return fmt.Errorf("invalid pattern %s: %w", pattern, err)
	}
	var firstErr error
	for _, match := range matches {
		if err := os.Remove(match); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// Run performs the sealing process
func (tt *TemplateTuner) Run() error {
	PrintStep("Seal VM for Template")

	PrintWarning("⚠️  DANGER ZONE ⚠️")
	PrintWarning("This will remove unique system identifiers (Machine ID, SSH Keys, Logs).")
	PrintWarning("The VM will be shut down immediately after.")
	PrintWarning("DO NOT RUN THIS if you are not creating a template/golden image.")
	fmt.Println()

	fmt.Print("Type 'SEAL' to continue: ")
	response, _ := ReadLine()
	if response != "SEAL" {
		PrintInfo("Operation cancelled (Safety check failed)")
		return nil
	}

	PrintInfo("Preparing system for templating...")
	var failures []string

	// 1. Clean Machine ID
	// /etc/machine-id should be empty, not missing, for systemd to regenerate it
	PrintInfo("Resetting Machine ID...")
	if err := os.Truncate("/etc/machine-id", 0); err != nil && !os.IsNotExist(err) {
		failures = append(failures, fmt.Sprintf("machine-id: %v", err))
	}
	os.Remove("/var/lib/dbus/machine-id")

	// 2. Remove SSH Host Keys — clones must not share host keys
	PrintInfo("Removing SSH Host Keys...")
	if err := removeGlob("/etc/ssh/ssh_host_*"); err != nil {
		failures = append(failures, fmt.Sprintf("ssh host keys: %v", err))
	}

	// 3. Clean Logs
	PrintInfo("Vacuuming logs...")
	if err := RunSilent("journalctl", "--vacuum-time=1s"); err != nil {
		failures = append(failures, fmt.Sprintf("journal vacuum: %v", err))
	}
	if err := removeGlob("/var/log/*.gz"); err != nil {
		failures = append(failures, fmt.Sprintf("rotated logs (*.gz): %v", err))
	}
	if err := removeGlob("/var/log/*.[0-9]"); err != nil {
		failures = append(failures, fmt.Sprintf("rotated logs (*.N): %v", err))
	}

	// 4. Clean Bash History ("history -c" only works inside a running shell;
	// removing the file is the operation that matters here)
	PrintInfo("Clearing shell history...")
	if err := os.Remove("/root/.bash_history"); err != nil && !os.IsNotExist(err) {
		failures = append(failures, fmt.Sprintf("bash history: %v", err))
	}

	// 5. Clean Package Cache (only the package manager that exists is run)
	PrintInfo("Cleaning package cache...")
	if _, err := exec.LookPath("apt-get"); err == nil {
		if err := RunSilent("apt-get", "clean"); err != nil {
			PrintWarning("apt-get clean: %v", err)
		}
	}
	if _, err := exec.LookPath("yum"); err == nil {
		if err := RunSilent("yum", "clean", "all"); err != nil {
			PrintWarning("yum clean: %v", err)
		}
	}

	if len(failures) > 0 {
		for _, failure := range failures {
			PrintError("Seal step failed: %s", failure)
		}
		PrintWarning("The VM was NOT shut down. Fix the issues above and run SEAL again.")
		return fmt.Errorf("sealing incomplete: %d step(s) failed", len(failures))
	}

	PrintSuccess("System sealed successfully!")
	PrintInfo("Shutting down in 3 seconds...")
	time.Sleep(3 * time.Second)
	if err := RunSilent("poweroff"); err != nil {
		return fmt.Errorf("poweroff failed: %w", err)
	}
	return nil
}
