package tuner

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// SSHTuner handles SSH hardening
type SSHTuner struct {
	Backup *BackupManager
}

// NewSSHTuner creates a new SSH tuner
func NewSSHTuner(backup *BackupManager) *SSHTuner {
	return &SSHTuner{
		Backup: backup,
	}
}

// sshDirectiveIs reports whether the EFFECTIVE value of a directive equals
// value. sshd uses the first active occurrence of a keyword, so commented
// lines are ignored and only the first match counts.
func sshDirectiveIs(content, directive, value string) bool {
	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		fields := strings.Fields(trimmed)
		if len(fields) >= 2 && strings.EqualFold(fields[0], directive) {
			return strings.EqualFold(fields[1], value)
		}
	}
	return false
}

// setSSHDirective returns content with the directive effectively set to
// value, honoring sshd's first-match-wins semantics: the first active
// occurrence is rewritten in place and later active occurrences are
// commented out; if the directive is absent it is appended. The bool
// reports whether the content changed.
func setSSHDirective(content, directive, value string) (string, bool) {
	lines := strings.Split(content, "\n")
	changed := false
	seen := false

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		fields := strings.Fields(trimmed)
		if len(fields) < 2 || !strings.EqualFold(fields[0], directive) {
			continue
		}
		if !seen {
			seen = true
			if !strings.EqualFold(fields[1], value) {
				lines[i] = directive + " " + value
				changed = true
			}
		} else {
			lines[i] = "# " + line + " # overridden by vmware-tuner"
			changed = true
		}
	}

	if !seen {
		result := strings.Join(lines, "\n")
		if !strings.HasSuffix(result, "\n") {
			result += "\n"
		}
		result += "\n# Added by vmware-tuner\n" + directive + " " + value + "\n"
		return result, true
	}
	return strings.Join(lines, "\n"), changed
}

// findSshd locates the sshd binary for the syntax check; root shells do not
// always have /usr/sbin on PATH.
func findSshd() (string, error) {
	if path, err := exec.LookPath("sshd"); err == nil {
		return path, nil
	}
	for _, candidate := range []string{"/usr/sbin/sshd", "/usr/local/sbin/sshd", "/sbin/sshd"} {
		if FileExists(candidate) {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("sshd binary not found")
}

// Run performs the SSH hardening
func (st *SSHTuner) Run() error {
	PrintStep("SSH Hardening")

	PrintWarning("⚠️  WARNING: Incorrect SSH configuration can lock you out!")
	PrintWarning("Ensure you have console access (VMware Remote Console) or a backup session.")
	fmt.Println()

	configPath := "/etc/ssh/sshd_config"
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return fmt.Errorf("sshd_config not found at %s", configPath)
	}

	// Backup first
	if err := st.Backup.BackupFile(configPath); err != nil {
		return fmt.Errorf("failed to backup sshd_config: %w", err)
	}
	PrintSuccess("Backed up sshd_config")

	contentBytes, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}
	content := string(contentBytes)

	changes := false

	// 1. Disable Root Login
	if sshDirectiveIs(content, "PermitRootLogin", "no") {
		PrintSuccess("Root login already disabled")
	} else if AskUser("Disable SSH Root Login?") {
		content, _ = setSSHDirective(content, "PermitRootLogin", "no")
		changes = true
	}

	// 2. Disable Password Auth
	if sshDirectiveIs(content, "PasswordAuthentication", "no") {
		PrintSuccess("Password authentication already disabled")
	} else if AskUser("Disable Password Authentication (Keys only)?") {
		content, _ = setSSHDirective(content, "PasswordAuthentication", "no")
		changes = true
	}

	if !changes {
		PrintInfo("No changes made")
		return nil
	}

	// Write new config atomically, preserving the file's permissions
	if err := WriteFileAtomic(configPath, []byte(content), 0600); err != nil {
		return fmt.Errorf("failed to write sshd_config: %w", err)
	}

	// Verify Config
	PrintInfo("Verifying configuration syntax...")
	sshdBin, err := findSshd()
	if err != nil {
		PrintWarning("%v — cannot verify the new configuration", err)
	}
	if sshdBin != "" {
		if output, err := exec.Command(sshdBin, "-t").CombinedOutput(); err != nil {
			PrintError("Configuration check FAILED: %v", err)
			PrintInfo("Output: %s", string(output))
			PrintWarning("Restoring backup immediately...")

			backupData, rerr := os.ReadFile(st.Backup.BackupPathFor(configPath))
			if rerr == nil {
				rerr = WriteFileAtomic(configPath, backupData, 0600)
			}
			if rerr != nil {
				PrintError("RESTORE FAILED: %v", rerr)
				PrintError("sshd_config may be broken — keep this session open and restore %s manually", st.Backup.BackupPathFor(configPath))
				return fmt.Errorf("safety check failed AND restore failed: %v", rerr)
			}
			PrintSuccess("Backup restored")
			return fmt.Errorf("safety check failed, changes reverted")
		}
		PrintSuccess("Configuration syntax verified")
	}

	// Restart Service (unit is sshd on RHEL, ssh on Debian/Ubuntu)
	if AskUser("Restart SSH service to apply?") {
		err := RunSilent("systemctl", "restart", "sshd")
		if err != nil {
			err = RunSilent("systemctl", "restart", "ssh")
		}
		if err != nil {
			PrintError("Failed to restart SSH service: %v", err)
			PrintWarning("The new configuration will apply on the next service restart.")
			return fmt.Errorf("ssh service restart failed: %w", err)
		}
		PrintSuccess("SSH service restarted")
	} else {
		PrintInfo("Changes saved but service not restarted")
	}

	return nil
}
