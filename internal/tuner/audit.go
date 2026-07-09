package tuner

import (
	"fmt"
	"strings"
)

// AuditTuner handles system auditing
type AuditTuner struct {
	Distro *DistroManager
}

// NewAuditTuner creates a new audit tuner
func NewAuditTuner(distro *DistroManager) *AuditTuner {
	return &AuditTuner{
		Distro: distro,
	}
}

// RunAudit performs the audit and prints the report
func (at *AuditTuner) RunAudit() error {
	PrintStep("System Optimization Audit")

	score := 0
	maxScore := 100

	// 1. Check VM Tools (30 points)
	tools := NewVMToolsTuner(true, at.Distro)
	installed, updateAvailable, days, _ := tools.CheckUpdateStatus()

	if installed {
		if !updateAvailable {
			PrintSuccess("VMware Tools installed and up-to-date (+30)")
			score += 30
		} else {
			// Update available, deduct points based on age
			points := 25
			if days > 180 {
				points = 10
			} else if days > 90 {
				points = 15
			} else if days > 30 {
				points = 20
			}
			PrintWarning("VMware Tools update available (installed %d days ago) (+%d/30)", days, points)
			PrintInfo("Recommendation: Run 'Safe System Update' or update open-vm-tools")
			score += points
		}
	} else {
		PrintError("VMware Tools missing (0/30)")
	}

	// 2. Check GRUB memory pages (15 points)
	grub := NewGrubTuner(true, at.Distro)
	config, _, err := grub.ParseGrubConfig()
	if err == nil {
		cmdline := config["GRUB_CMDLINE_LINUX_DEFAULT"]
		if strings.Contains(cmdline, "transparent_hugepage=madvise") {
			PrintSuccess("Memory pages optimized (+15)")
			score += 15
		} else {
			PrintWarning("Memory pages not optimized (0/15)")
		}
	} else {
		PrintWarning("Could not read GRUB config")
	}

	// 2b. Check I/O scheduler (15 points) — set via udev rules, not a boot param
	if FileExists(NewSchedulerTuner(true).UdevRulePath) {
		PrintSuccess("I/O Scheduler optimized (+15)")
		score += 15
	} else {
		PrintWarning("I/O Scheduler not optimized (0/15)")
	}

	// 3. Check Bloatware (20 points)
	debloat := NewDebloatTuner(true)
	bloat := debloat.GetBloatServices()
	if len(bloat) == 0 {
		PrintSuccess("No unnecessary services found (+20)")
		score += 20
	} else {
		PrintWarning("Found %d unnecessary services (0/20)", len(bloat))
		for _, svc := range bloat {
			fmt.Printf("    - %s\n", svc.Name)
		}
	}

	// 4. Check Sysctl (20 points)
	// Simple check: if the config file this tool writes exists, count it
	if FileExists(NewSysctlTuner(true).ConfigPath) {
		PrintSuccess("Sysctl optimizations present (+20)")
		score += 20
	} else {
		PrintWarning("Sysctl optimizations missing (0/20)")
	}

	fmt.Println()
	PrintStep("Audit Result")

	fmt.Printf("Final Score: %d/%d\n", score, maxScore)

	if score == 100 {
		PrintSuccess("System is fully optimized! 🚀")
	} else if score >= 70 {
		PrintInfo("System is well optimized, but could be better.")
	} else {
		PrintWarning("System requires optimization.")
		PrintInfo("Run 'Optimize this VM' from the main menu.")
	}

	return nil
}
