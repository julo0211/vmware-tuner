package tuner

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

var (
	grubVarRe     = regexp.MustCompile(`^([A-Z_]+)=(.*)$`)
	grubCmdlineRe = regexp.MustCompile(`^GRUB_CMDLINE_LINUX_DEFAULT=`)
)

// repeatableParams are kernel parameters that may legitimately appear
// several times on the cmdline (e.g. console=tty0 console=ttyS0); they must
// never be deduplicated.
var repeatableParams = map[string]bool{
	"console":  true,
	"video":    true,
	"earlycon": true,
}

// GrubTuner handles GRUB boot parameter optimization
type GrubTuner struct {
	GrubPath string
	DryRun   bool
	Distro   *DistroManager
}

// NewGrubTuner creates a new GRUB tuner
func NewGrubTuner(dryRun bool, distro *DistroManager) *GrubTuner {
	path := "/etc/default/grub"
	if distro != nil {
		path = distro.GetGrubConfigPath()
	}

	return &GrubTuner{
		GrubPath: path,
		DryRun:   dryRun,
		Distro:   distro,
	}
}

// VMwareBootParams returns optimal boot parameters for VMware VMs
func (gt *GrubTuner) VMwareBootParams() []string {
	return []string{
		// Note: elevator= is deprecated/ignored on modern (blk-mq) kernels
		// and warns at boot; the I/O scheduler is set via udev rules instead
		// (see SchedulerTuner).
		"transparent_hugepage=madvise",          // Reduce memory fragmentation
		"vsyscall=emulate",                      // VMware compatibility
		"clocksource=tsc",                       // Use TSC for time
		"tsc=reliable",                          // Trust TSC
		"intel_idle.max_cstate=0",               // Disable deep C-states
		"processor.max_cstate=1",                // Keep CPU responsive
		"nmi_watchdog=0",                        // Disable NMI watchdog (save CPU)
		"pcie_aspm=off",                         // Disable PCIe power management
		"nvme_core.default_ps_max_latency_us=0", // Disable NVMe power save
	}
}

// unquote strips one pair of matching quotes (double or single) from a
// GRUB variable value; /etc/default/grub is shell-sourced, so both are legal.
func unquote(value string) string {
	value = strings.TrimSpace(value)
	if len(value) >= 2 {
		first, last := value[0], value[len(value)-1]
		if (first == '"' && last == '"') || (first == '\'' && last == '\'') {
			return value[1 : len(value)-1]
		}
	}
	return value
}

// ParseGrubConfig parses GRUB configuration
func (gt *GrubTuner) ParseGrubConfig() (map[string]string, []string, error) {
	file, err := os.Open(gt.GrubPath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open %s: %w", gt.GrubPath, err)
	}
	defer file.Close()

	config := make(map[string]string)
	var lines []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		lines = append(lines, line)

		// Parse key=value pairs
		if strings.HasPrefix(strings.TrimSpace(line), "#") || !strings.Contains(line, "=") {
			continue
		}

		// Match GRUB_* variables
		matches := grubVarRe.FindStringSubmatch(strings.TrimSpace(line))
		if len(matches) == 3 {
			config[matches[1]] = unquote(matches[2])
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, nil, fmt.Errorf("error reading grub config: %w", err)
	}

	return config, lines, nil
}

// Apply applies GRUB optimizations. The returned bool reports whether the
// configuration was actually modified (so callers only ask for a reboot
// when one is needed).
func (gt *GrubTuner) Apply(backup *BackupManager) (bool, error) {
	PrintStep("Optimizing GRUB boot parameters")

	// Parse current GRUB config
	config, lines, err := gt.ParseGrubConfig()
	if err != nil {
		return false, err
	}

	// Get current cmdline
	currentCmdline := config["GRUB_CMDLINE_LINUX_DEFAULT"]
	currentParams := gt.parseParams(currentCmdline)

	// Merge parameters
	newParams := gt.mergeParams(currentParams, gt.VMwareBootParams())
	newCmdline := strings.Join(newParams, " ")

	// Check if modification is needed
	if currentCmdline == newCmdline {
		PrintSuccess("GRUB boot parameters already optimized")
		return false, nil
	}

	PrintInfo("Current cmdline: %s", currentCmdline)
	PrintInfo("New cmdline: %s", newCmdline)

	if gt.DryRun {
		PrintInfo("Would update: %s", gt.GrubPath)
		return false, nil
	}

	// Backup existing GRUB config
	if err := backup.BackupFile(gt.GrubPath); err != nil {
		return false, fmt.Errorf("failed to backup grub config: %w", err)
	}

	// Update GRUB configuration
	newLines := gt.updateGrubLines(lines, newCmdline)
	newContent := strings.Join(newLines, "\n") + "\n"

	if err := WriteFileAtomic(gt.GrubPath, []byte(newContent), 0644); err != nil {
		return false, fmt.Errorf("failed to write grub config: %w", err)
	}

	PrintSuccess("Updated %s", gt.GrubPath)

	// Run update-grub; on failure restore the original file so the failed
	// change cannot silently activate on a later kernel update
	PrintInfo("Updating GRUB configuration...")
	if err := gt.Distro.UpdateGrub(); err != nil {
		PrintWarning("Failed to update GRUB: %v", err)
		if restoreErr := gt.restoreFromBackup(backup); restoreErr != nil {
			PrintError("Could not restore %s: %v", gt.GrubPath, restoreErr)
			PrintError("Restore it manually from %s", backup.BackupPathFor(gt.GrubPath))
		} else {
			PrintWarning("Restored original %s", gt.GrubPath)
		}
		return false, fmt.Errorf("grub update failed: %w", err)
	}

	PrintSuccess("GRUB configuration updated")
	PrintWarning("REBOOT REQUIRED for boot parameter changes to take effect")

	return true, nil
}

// restoreFromBackup writes the backed-up GRUB config back in place.
func (gt *GrubTuner) restoreFromBackup(backup *BackupManager) error {
	data, err := os.ReadFile(backup.BackupPathFor(gt.GrubPath))
	if err != nil {
		return err
	}
	return WriteFileAtomic(gt.GrubPath, data, 0644)
}

// parseParams parses a space-separated parameter string
func (gt *GrubTuner) parseParams(cmdline string) []string {
	if cmdline == "" {
		return []string{}
	}
	return strings.Fields(cmdline)
}

// paramKey extracts the key from a parameter (key=value or standalone).
func paramKey(param string) string {
	if idx := strings.Index(param, "="); idx != -1 {
		return param[:idx]
	}
	return param
}

// mergeParams merges the VMware parameters into the existing cmdline while
// preserving the existing order and any repeatable parameters (console=,
// video=, ...). Only keys managed by this tool are replaced in place;
// missing ones are appended.
func (gt *GrubTuner) mergeParams(existing, additions []string) []string {
	managed := make(map[string]string, len(additions))
	for _, param := range additions {
		managed[paramKey(param)] = param
	}

	result := make([]string, 0, len(existing)+len(additions))
	placed := make(map[string]bool, len(additions))

	for _, param := range existing {
		key := paramKey(param)
		replacement, isManaged := managed[key]
		if !isManaged || repeatableParams[key] {
			result = append(result, param)
			continue
		}
		if !placed[key] {
			result = append(result, replacement)
			placed[key] = true
		}
		// later duplicates of a managed, non-repeatable key are dropped
	}

	for _, param := range additions {
		key := paramKey(param)
		if !placed[key] {
			result = append(result, param)
			placed[key] = true
		}
	}

	return result
}

// updateGrubLines updates GRUB_CMDLINE_LINUX_DEFAULT in the config lines,
// appending the line when the file does not define it at all (stock RHEL
// layouts often only have GRUB_CMDLINE_LINUX).
func (gt *GrubTuner) updateGrubLines(lines []string, newCmdline string) []string {
	newLine := fmt.Sprintf(`GRUB_CMDLINE_LINUX_DEFAULT="%s"`, newCmdline)
	replaced := false

	var newLines []string
	for _, line := range lines {
		if grubCmdlineRe.MatchString(strings.TrimSpace(line)) {
			// the file is shell-sourced (last assignment wins), so every
			// definition must be rewritten, not just the first
			newLines = append(newLines, newLine)
			replaced = true
		} else {
			newLines = append(newLines, line)
		}
	}

	if !replaced {
		newLines = append(newLines, "# Added by vmware-tuner", newLine)
	}

	return newLines
}

// Verify checks that every VMware boot parameter is present in the config.
func (gt *GrubTuner) Verify() error {
	config, _, err := gt.ParseGrubConfig()
	if err != nil {
		return err
	}

	present := make(map[string]bool)
	for _, param := range gt.parseParams(config["GRUB_CMDLINE_LINUX_DEFAULT"]) {
		present[param] = true
	}

	var missing []string
	for _, param := range gt.VMwareBootParams() {
		if !present[param] {
			missing = append(missing, param)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("boot parameters missing from %s: %s", gt.GrubPath, strings.Join(missing, " "))
	}

	PrintSuccess("GRUB boot parameters configured")
	return nil
}

// ShowCurrent displays current boot parameters
func (gt *GrubTuner) ShowCurrent() error {
	PrintStep("Current GRUB configuration")

	config, _, err := gt.ParseGrubConfig()
	if err != nil {
		return err
	}

	cmdline := config["GRUB_CMDLINE_LINUX_DEFAULT"]
	params := gt.parseParams(cmdline)

	fmt.Printf("  GRUB_CMDLINE_LINUX_DEFAULT=\"%s\"\n\n", cmdline)
	fmt.Println("  Boot parameters:")
	for _, param := range params {
		fmt.Printf("    - %s\n", param)
	}

	// Also show current running kernel parameters
	PrintStep("Current running kernel parameters")
	data, err := os.ReadFile("/proc/cmdline")
	if err != nil {
		return err
	}

	fmt.Printf("  %s\n", strings.TrimSpace(string(data)))

	return nil
}
