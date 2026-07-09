package tuner

import (
	"fmt"
	"os/exec"
)

// DebloatTuner handles disabling unnecessary services
type DebloatTuner struct {
	DryRun bool
}

// NewDebloatTuner creates a new debloat tuner
func NewDebloatTuner(dryRun bool) *DebloatTuner {
	return &DebloatTuner{
		DryRun: dryRun,
	}
}

// Service represents a system service
type Service struct {
	Name        string
	Description string
	Active      bool
}

// GetBloatServices returns a list of potentially unnecessary services
func (dt *DebloatTuner) GetBloatServices() []Service {
	// List of services to check (unit names are case-sensitive)
	targets := []Service{
		{Name: "cups", Description: "Printing service (CUPS)"},
		{Name: "cups-browsed", Description: "Printer discovery"},
		{Name: "avahi-daemon", Description: "mDNS/DNS-SD (Avahi)"},
		{Name: "bluetooth", Description: "Bluetooth service"},
		{Name: "wpa_supplicant", Description: "Wi-Fi security (WPA)"},
		{Name: "ModemManager", Description: "Modem Manager"},
		{Name: "snapd", Description: "Snap Package Manager (consumes loop devices)"},
		{Name: "lxcfs", Description: "LXC File System (if not using containers)"},
		{Name: "multipathd", Description: "Multipath Device Daemon (unless using SAN)"},
	}

	var found []Service
	for _, svc := range targets {
		if dt.isServiceActive(svc.Name) {
			svc.Active = true
			found = append(found, svc)
		}
	}

	return found
}

// isServiceActive checks if a service is active
func (dt *DebloatTuner) isServiceActive(name string) bool {
	cmd := exec.Command("systemctl", "is-active", name)
	err := cmd.Run()
	return err == nil
}

// Apply disables the identified services
func (dt *DebloatTuner) Apply(backup *BackupManager) error {
	PrintStep("Checking for unnecessary services (Server Slim Mode)")

	services := dt.GetBloatServices()
	if len(services) == 0 {
		PrintSuccess("System is already clean (no bloatware found)")
		return nil
	}

	PrintInfo("Found %d unnecessary services:", len(services))
	for _, svc := range services {
		fmt.Printf("  - %s: %s\n", svc.Name, svc.Description)
	}

	return dt.DisableServices(services, backup)
}

// DisableServices disables a specific list of services. The list is recorded
// in the backup manifest first so a restore can re-enable them; without that
// record the operation is refused.
func (dt *DebloatTuner) DisableServices(services []Service, backup *BackupManager) error {
	if dt.DryRun {
		for _, svc := range services {
			PrintInfo("Would disable %s", svc.Name)
		}
		return nil
	}

	var serviceNames []string
	for _, svc := range services {
		serviceNames = append(serviceNames, svc.Name)
	}
	if err := backup.BackupServices(serviceNames); err != nil {
		return fmt.Errorf("cannot record services for rollback: %w", err)
	}

	for _, svc := range services {
		PrintInfo("Disabling %s...", svc.Name)

		if err := RunSilent("systemctl", "stop", svc.Name); err != nil {
			PrintWarning("Failed to stop %s: %v", svc.Name, err)
		}

		if err := RunSilent("systemctl", "disable", svc.Name); err != nil {
			PrintWarning("Failed to disable %s: %v", svc.Name, err)
		} else {
			PrintSuccess("Disabled %s", svc.Name)
		}
	}
	return nil
}
