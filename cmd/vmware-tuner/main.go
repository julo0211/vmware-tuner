package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"

	"vmware-tuner/internal/tuner"
)

var (
	version      = "1.2.1-enterprise"
	dryRun       bool
	noGrub       bool
	noSysctl     bool
	noFstab      bool
	noIO         bool
	noNet        bool
	installTools bool
	doDebloat    bool
)

// errExitToTune is the sentinel the interactive menu uses to hand control
// over to the main tuning flow.
var errExitToTune = errors.New("exit menu to run tuning")

func main() {
	var rootCmd = &cobra.Command{
		Use:   "vmware-tuner",
		Short: "VMware VM Performance Tuning Tool (Enterprise Edition)",
		Long: `VMware VM Performance Tuner (Enterprise)

A comprehensive tool to optimize VMware virtual machines for maximum performance.
Optimized for Air-gapped and Enterprise environments.

Features:
  - Connectivty-aware (Offline Mode)
  - Native JSON Parsing for Disk Operations
  - Native Manifest-based Rollback (No scripts)
  - Proxy Support (HTTP_PROXY)
`,
		Version:       version,
		RunE:          runTuner,
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	var showCmd = &cobra.Command{
		Use:   "show",
		Short: "Show current system configuration",
		Long:  "Display current system settings for all tuning categories",
		RunE:  showConfig,
	}

	var verifyCmd = &cobra.Command{
		Use:   "verify",
		Short: "Verify tuning has been applied",
		Long:  "Check if tuning configurations are present on the system",
		RunE:  verifyConfig,
	}

	// Root command flags
	rootCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Show what would be done without making changes")
	rootCmd.Flags().BoolVar(&noGrub, "no-grub", false, "Skip GRUB boot parameter tuning")
	rootCmd.Flags().BoolVar(&noSysctl, "no-sysctl", false, "Skip sysctl parameter tuning")
	rootCmd.Flags().BoolVar(&noFstab, "no-fstab", false, "Skip fstab optimization")
	rootCmd.Flags().BoolVar(&noIO, "no-io", false, "Skip I/O scheduler tuning")
	rootCmd.Flags().BoolVar(&noNet, "no-network", false, "Skip network tuning")
	rootCmd.Flags().BoolVar(&installTools, "install-tools", true, "Install open-vm-tools if missing")
	rootCmd.Flags().BoolVar(&doDebloat, "debloat", false, "Disable unnecessary services (Server Slim)")

	rootCmd.AddCommand(showCmd)
	rootCmd.AddCommand(verifyCmd)

	if err := rootCmd.Execute(); err != nil {
		tuner.PrintError("%v", err)
		os.Exit(1)
	}
}

func runTuner(cmd *cobra.Command, args []string) error {
	tuner.Banner()

	// 1. Check Connectivity
	tuner.PrintStep("Connectivity Check")
	hasInternet := tuner.CheckConnectivity()
	if hasInternet {
		tuner.PrintSuccess("Mode: Connecté (Internet accessible)")
	} else {
		tuner.PrintWarning("Mode: Hors-Ligne (Pas d'accès Internet détecté)")
		tuner.PrintInfo("Certaines fonctionnalités nécessitant internet seront désactivées.")
	}
	fmt.Println()

	// Check if running interactively (no flags passed at all)
	if cmd.Flags().NFlag() == 0 {
		if err := runInteractiveMenu(hasInternet); err != nil {
			if !errors.Is(err, errExitToTune) {
				return err
			}
			// fall through to the tuning flow
		} else {
			return nil
		}
	}

	// --- TUNING LOGIC ---

	// Check if running as root
	if !dryRun {
		if err := tuner.CheckRoot(); err != nil {
			tuner.PrintError("%v", err)
			return err
		}
	}

	// Check if running on VMware
	isVMware, err := tuner.IsVMware("")
	if err != nil {
		tuner.PrintWarning("Could not determine if running on VMware: %v", err)
	} else if !isVMware {
		tuner.PrintWarning("This system does not appear to be a VMware VM")
		tuner.PrintWarning("Tuning parameters are optimized for VMware environments")
		fmt.Print("\nContinue anyway? (yes/no): ")
		response, _ := tuner.ReadLine()
		if response != "yes" {
			tuner.PrintInfo("Tuning cancelled")
			return nil
		}
	} else {
		tuner.PrintSuccess("Detected VMware virtual machine")
	}

	// Initialize distro manager
	distro, err := tuner.NewDistroManager()
	if err != nil {
		tuner.PrintWarning("Could not detect distribution: %v", err)
		// Continue with default/unknown
		distro = &tuner.DistroManager{Type: tuner.DistroUnknown}
	} else {
		tuner.PrintSuccess("Detected distribution: %s", distro.Name)
	}

	// Determine what will be tuned
	var modules []string
	if !noGrub {
		modules = append(modules, "GRUB boot parameters")
	}
	if !noSysctl {
		modules = append(modules, "Sysctl kernel parameters")
	}
	if !noFstab {
		modules = append(modules, "Filesystem mount options")
	}
	if !noIO {
		modules = append(modules, "I/O scheduler configuration")
	}
	if !noNet {
		modules = append(modules, "Network interface optimization")
	}
	if installTools {
		modules = append(modules, "VMware Tools verification/installation")
	}
	if doDebloat {
		modules = append(modules, "Server Slim (disable unused services)")
	}

	if len(modules) == 0 {
		tuner.PrintError("No tuning modules selected")
		return fmt.Errorf("nothing to do")
	}

	tuner.Summary(modules)

	if dryRun {
		tuner.PrintInfo("DRY RUN MODE - No changes will be made")
		fmt.Println()
	} else {
		fmt.Print("Continue with tuning? (yes/no): ")
		response, _ := tuner.ReadLine()
		if response != "yes" {
			tuner.PrintInfo("Tuning cancelled")
			return nil
		}
	}

	// Initialize backup manager
	backup := tuner.NewBackupManager()
	if !dryRun {
		if err := backup.Initialize(); err != nil {
			tuner.PrintError("Failed to initialize backup: %v", err)
			return err
		}
		tuner.PrintSuccess("Backup directory created: %s", backup.BackupDir)
	}

	// Install ethtool if needed — after the user confirmed, and never in
	// offline mode where package managers stall on unreachable mirrors
	if !dryRun && !noNet {
		if _, err := exec.LookPath("ethtool"); err != nil {
			if hasInternet {
				if err := distro.InstallPackage("ethtool"); err != nil {
					tuner.PrintWarning("Failed to install ethtool: %v", err)
					tuner.PrintWarning("Network tuning might fail")
				}
			} else {
				tuner.PrintWarning("ethtool is missing and the system is offline: network tuning may be incomplete")
			}
		}
	}

	rebootRequired := false
	var failedModules []string

	// Apply GRUB tuning
	if !noGrub {
		grub := tuner.NewGrubTuner(dryRun, distro)
		changed, err := grub.Apply(backup)
		if err != nil {
			tuner.PrintError("GRUB tuning failed: %v", err)
			failedModules = append(failedModules, "grub")
		}
		if changed {
			rebootRequired = true
		}
	}

	// Apply sysctl tuning
	if !noSysctl {
		sysctl := tuner.NewSysctlTuner(dryRun)
		if err := sysctl.Apply(backup); err != nil {
			tuner.PrintError("Sysctl tuning failed: %v", err)
			failedModules = append(failedModules, "sysctl")
		}
	}

	// Apply fstab tuning
	if !noFstab {
		fstab := tuner.NewFstabTuner(dryRun)
		if err := fstab.Apply(backup); err != nil {
			tuner.PrintError("Fstab tuning failed: %v", err)
			failedModules = append(failedModules, "fstab")
		}
	}

	// Apply I/O scheduler tuning
	if !noIO {
		scheduler := tuner.NewSchedulerTuner(dryRun)
		if err := scheduler.Apply(backup); err != nil {
			tuner.PrintError("I/O scheduler tuning failed: %v", err)
			failedModules = append(failedModules, "io-scheduler")
		}
	}

	// Apply network tuning
	if !noNet {
		network := tuner.NewNetworkTuner(dryRun)
		if err := network.Apply(backup); err != nil {
			tuner.PrintError("Network tuning failed: %v", err)
			failedModules = append(failedModules, "network")
		}
	}

	// Apply VM Tools
	if installTools {
		tools := tuner.NewVMToolsTuner(dryRun, distro)
		if err := tools.Apply(hasInternet); err != nil {
			tuner.PrintError("VM Tools tuning failed: %v", err)
			failedModules = append(failedModules, "vm-tools")
		}
	}

	// Apply Debloat (Interactive or Flag)
	debloat := tuner.NewDebloatTuner(dryRun)
	if doDebloat {
		// Flag provided: do it automatically
		if err := debloat.Apply(backup); err != nil {
			tuner.PrintError("Debloat failed: %v", err)
			failedModules = append(failedModules, "debloat")
		}
	} else if !dryRun {
		// No flag: ask interactively
		services := debloat.GetBloatServices()
		if len(services) > 0 {
			tuner.PrintStep("Server Slim Mode (Optional)")
			tuner.PrintInfo("Found %d services that are usually unnecessary on servers:", len(services))
			for _, svc := range services {
				fmt.Printf("  - %s: %s\n", svc.Name, svc.Description)
			}
			fmt.Println()
			if tuner.AskUser("Do you want to disable these services?") {
				if err := debloat.DisableServices(services, backup); err != nil {
					tuner.PrintError("Debloat failed: %v", err)
					failedModules = append(failedModules, "debloat")
				}
			} else {
				tuner.PrintInfo("Skipping Server Slim optimization")
			}
		}
	}

	if dryRun {
		fmt.Println()
		tuner.PrintInfo("DRY RUN completed - no changes were made")
		tuner.PrintInfo("Run without --dry-run to apply changes")
		return nil
	}

	if len(failedModules) > 0 {
		fmt.Println()
		tuner.PrintError("Tuning finished WITH ERRORS — failed modules: %s", strings.Join(failedModules, ", "))
		tuner.PrintInfo("Backups disponibles dans %s", backup.BackupDir)
		return fmt.Errorf("%d tuning module(s) failed: %s", len(failedModules), strings.Join(failedModules, ", "))
	}

	tuner.CompletionMessage(rebootRequired)

	if rebootRequired {
		if tuner.AskUser("Do you want to reboot now?") {
			tuner.PrintInfo("Rebooting system...")
			if err := tuner.RunSilent("reboot"); err != nil {
				tuner.PrintError("Reboot failed: %v — please reboot manually", err)
				return fmt.Errorf("reboot failed: %w", err)
			}
		} else {
			tuner.PrintInfo("Please remember to reboot later")
		}
	}

	return nil
}

// runInteractiveMenu shows the main menu. It returns errExitToTune when the
// user picks the tuning entry, nil on normal exit.
func runInteractiveMenu(hasInternet bool) error {
	// Initialize distro manager for all interactive commands
	distro, err := tuner.NewDistroManager()
	if err != nil {
		// Fallback if detection fails
		distro = &tuner.DistroManager{Type: tuner.DistroUnknown}
	}

	type MenuOption struct {
		Label       string
		Action      func() error
		RequireRoot bool
	}

	menu := map[int]MenuOption{
		1: {"Optimize this VM (Tuning)", func() error {
			return errExitToTune
		}, true},
		2: {"Restore a backup (Rollback)", runRollbackInteractive, true},
		3: {"Audit System (Score)", func() error { return tuner.NewAuditTuner(distro).RunAudit() }, true},
		4: {"Expand Disk", func() error { return tuner.NewDiskTuner(distro).ExpandRoot(hasInternet) }, true},
		5: {"Fix Time Sync", func() error { return tuner.NewTimeSyncTuner(distro).Run(hasInternet) }, true},
		6: {"Clean System", func() error { return tuner.NewCleanerTuner(distro).Run() }, true},
		7: {"Secure SSH", func() error {
			backup := tuner.NewBackupManager()
			if err := backup.Initialize(); err != nil {
				return err
			}
			return tuner.NewSSHTuner(backup).Run()
		}, true},
		8:  {"Schedule Maintenance", func() error { return tuner.NewCronTuner().Run() }, true},
		9:  {"System Info", func() error { return tuner.NewInfoTuner().Run() }, false},
		10: {"Network Benchmark", func() error { return tuner.NewBenchmarkTuner().Run(hasInternet) }, false},
		11: {"Seal VM for Template (Expert)", func() error { return tuner.NewTemplateTuner().Run() }, true},
		12: {"Check Virtual Hardware", func() error { return tuner.NewHardwareTuner(distro).Run() }, false},
		13: {"Manage Swap", func() error {
			backup := tuner.NewBackupManager()
			if err := backup.Initialize(); err != nil {
				return err
			}
			return tuner.NewSwapTuner().Run(backup)
		}, true},
		14: {"Scan Logs for Errors", func() error { return tuner.NewLogDoctorTuner(distro).Run() }, true},
		// 15 is dynamic (Docker)
		16: {"Safe System Update", func() error {
			return tuner.NewUpdateTuner(distro).Run(hasInternet)
		}, true},
	}

	// Add Docker option if installed
	_, dockerLookupErr := exec.LookPath("docker")
	dockerInstalled := dockerLookupErr == nil
	if dockerInstalled {
		menu[15] = MenuOption{"Optimize Docker", func() error { return tuner.NewDockerTuner().Run() }, true}
	}

	for {
		tuner.Banner()
		fmt.Println("What do you want to do?")

		// Print menu items in numeric order (the Docker placeholder keeps
		// its slot even when the option is unavailable)
		var keys []int
		for k := range menu {
			keys = append(keys, k)
		}
		sort.Ints(keys)

		for _, k := range keys {
			if k == 16 && !dockerInstalled {
				color.Red("  [15] Optimize Docker (Not Installed)")
			}
			fmt.Printf("  [%d] %s\n", k, menu[k].Label)
		}
		fmt.Println("  [0]  Exit")
		fmt.Println()
		fmt.Print("Choice: ")

		input, err := tuner.ReadLine()
		if err != nil {
			// stdin is exhausted: exit cleanly instead of spinning forever
			fmt.Println()
			tuner.PrintInfo("End of input, exiting...")
			return nil
		}

		if input == "0" {
			tuner.PrintInfo("Exiting...")
			return nil
		}

		choice, err := strconv.Atoi(input)
		if err != nil || choice < 0 {
			tuner.PrintError("Invalid choice")
			tuner.Pause()
			continue
		}

		option, exists := menu[choice]
		if !exists {
			tuner.PrintError("Invalid choice")
			tuner.Pause()
			continue
		}

		if option.RequireRoot {
			if err := tuner.CheckRoot(); err != nil {
				tuner.PrintError("%v", err)
				tuner.Pause()
				continue
			}
		}

		err = option.Action()
		if errors.Is(err, errExitToTune) {
			return errExitToTune
		}
		if err != nil {
			tuner.PrintError("%v", err)
		}

		tuner.Pause()

		// Clear screen for next iteration
		fmt.Print("\033[H\033[2J")
	}
}

func showConfig(cmd *cobra.Command, args []string) error {
	tuner.Banner()
	tuner.PrintInfo("Current System Configuration")
	fmt.Println()

	// Initialize distro manager for config paths
	distro, _ := tuner.NewDistroManager()

	// Show GRUB config
	grub := tuner.NewGrubTuner(false, distro)
	if err := grub.ShowCurrent(); err != nil {
		tuner.PrintWarning("Could not show GRUB config: %v", err)
	}

	// Show sysctl config
	sysctl := tuner.NewSysctlTuner(false)
	if err := sysctl.ShowCurrent(); err != nil {
		tuner.PrintWarning("Could not show sysctl config: %v", err)
	}

	// Show fstab config
	fstab := tuner.NewFstabTuner(false)
	if err := fstab.ShowCurrent(); err != nil {
		tuner.PrintWarning("Could not show fstab config: %v", err)
	}

	// Show I/O scheduler config
	scheduler := tuner.NewSchedulerTuner(false)
	if err := scheduler.ShowCurrent(); err != nil {
		tuner.PrintWarning("Could not show I/O scheduler config: %v", err)
	}

	// Show network config
	network := tuner.NewNetworkTuner(false)
	if err := network.ShowCurrent(); err != nil {
		tuner.PrintWarning("Could not show network config: %v", err)
	}

	return nil
}

func verifyConfig(cmd *cobra.Command, args []string) error {
	tuner.Banner()
	tuner.PrintStep("Verifying tuning configuration")

	allGood := true

	// Verify GRUB
	distro, _ := tuner.NewDistroManager()
	grub := tuner.NewGrubTuner(false, distro)
	if err := grub.Verify(); err != nil {
		tuner.PrintWarning("GRUB: %v", err)
		allGood = false
	}

	// Verify sysctl
	sysctl := tuner.NewSysctlTuner(false)
	if err := sysctl.Verify(); err != nil {
		tuner.PrintWarning("Sysctl: %v", err)
		allGood = false
	}

	// Verify fstab
	fstab := tuner.NewFstabTuner(false)
	if err := fstab.Verify(); err != nil {
		tuner.PrintWarning("Fstab: %v", err)
		allGood = false
	}

	// Verify I/O scheduler
	scheduler := tuner.NewSchedulerTuner(false)
	if err := scheduler.Verify(); err != nil {
		tuner.PrintWarning("I/O Scheduler: %v", err)
		allGood = false
	}

	// Verify network
	network := tuner.NewNetworkTuner(false)
	if err := network.Verify(); err != nil {
		tuner.PrintWarning("Network: %v", err)
		allGood = false
	}

	fmt.Println()
	if !allGood {
		tuner.PrintWarning("Some tuning configurations are missing")
		tuner.PrintInfo("Run 'vmware-tuner' to apply tuning")
		// A non-zero exit code is the whole point of a verify command
		return fmt.Errorf("some tuning configurations are missing")
	}

	tuner.PrintSuccess("All tuning configurations are present")
	return nil
}

func runRollbackInteractive() error {
	tuner.PrintStep("Restore Backup (Native Rollback)")

	backups, err := tuner.ListBackups()
	if err != nil {
		return fmt.Errorf("failed to list backups: %w", err)
	}

	if len(backups) == 0 {
		tuner.PrintWarning("No backups found.")
		return nil
	}

	fmt.Println("Available backups:")
	for i, backup := range backups {
		fmt.Printf("  [%d] %s\n", i+1, backup)
	}
	fmt.Println("  [c] Cancel")
	fmt.Println()

	fmt.Print("Select backup to restore: ")
	selection, _ := tuner.ReadLine()

	if selection == "c" || selection == "C" {
		tuner.PrintInfo("Rollback cancelled")
		return nil
	}

	index, err := strconv.Atoi(selection)
	if err != nil || index < 1 || index > len(backups) {
		tuner.PrintError("Invalid selection")
		return nil
	}

	targetBackup := backups[index-1]
	bm := tuner.NewBackupManagerAt(targetBackup)

	// Check if manifest exists
	if !tuner.FileExists(filepath.Join(bm.BackupDir, "manifest.json")) {
		// Fallback to legacy script if manifest is missing (backward compatibility)
		scriptPath := filepath.Join(bm.BackupDir, "rollback.sh")
		info, statErr := os.Stat(scriptPath)
		if statErr == nil {
			// Refuse group/world-writable scripts: they run as root
			if info.Mode().Perm()&0o022 != 0 {
				return fmt.Errorf("legacy rollback script %s is group/world-writable; refusing to execute it as root", scriptPath)
			}
			tuner.PrintWarning("Manifest missing, falling back to legacy rollback.sh")
			tuner.PrintInfo("Executing rollback script from %s...", targetBackup)
			cmd := exec.Command("/bin/bash", scriptPath)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			cmd.Stdin = os.Stdin
			return cmd.Run()
		}
		return fmt.Errorf("no manifest or rollback script found in %s", bm.BackupDir)
	}

	return bm.RestoreFromManifest()
}
