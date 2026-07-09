package tuner

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// DockerTuner handles Docker optimization
type DockerTuner struct{}

// NewDockerTuner creates a new docker tuner
func NewDockerTuner() *DockerTuner {
	return &DockerTuner{}
}

// Run performs the optimization
func (dt *DockerTuner) Run() error {
	PrintStep("Docker Optimizer")

	// 1. Check if Docker is installed
	if _, err := exec.LookPath("docker"); err != nil {
		PrintWarning("Docker is not installed.")
		return nil
	}
	PrintSuccess("Docker is installed")

	// 2. Check Log Rotation
	daemonFile := "/etc/docker/daemon.json"
	needsRotation := true

	if _, err := os.Stat(daemonFile); err == nil {
		content, err := os.ReadFile(daemonFile)
		if err != nil {
			PrintWarning("Could not read %s: %v", daemonFile, err)
		} else if strings.Contains(string(content), "max-size") {
			PrintSuccess("Log rotation is already configured")
			needsRotation = false
		}
	}

	if needsRotation {
		PrintWarning("Docker log rotation is NOT configured.")
		PrintInfo("Containers can fill the disk with logs.")
		if AskUser("Configure log rotation (max-size=10m, max-file=3)?") {
			// Only create the file when none exists; merging into an existing
			// custom config automatically is riskier than asking the user
			if _, err := os.Stat(daemonFile); os.IsNotExist(err) {
				content := `{
  "log-driver": "json-file",
  "log-opts": {
    "max-size": "10m",
    "max-file": "3"
  }
}
`
				if err := WriteFileAtomic(daemonFile, []byte(content), 0644); err != nil {
					PrintWarning("Failed to write daemon.json: %v", err)
				} else {
					PrintSuccess("Configuration created.")
					PrintInfo("Restarting Docker to apply...")
					if err := RunSilent("systemctl", "restart", "docker"); err != nil {
						PrintError("Docker restart failed: %v", err)
						PrintWarning("Check 'systemctl status docker' — the daemon may be stopped.")
						return fmt.Errorf("docker restart failed: %w", err)
					}
					PrintSuccess("Docker restarted with log rotation enabled")
				}
			} else {
				PrintWarning("daemon.json exists. Please add log-opts manually to avoid overwriting custom config.")
			}
		}
	}

	// 3. Prune
	fmt.Println()
	PrintInfo("Docker System Prune")
	PrintInfo("This will remove:")
	PrintInfo("  - Stopped containers")
	PrintInfo("  - Unused networks")
	PrintInfo("  - Dangling images")
	PrintInfo("  - Build cache")
	if AskUser("Run prune?") {
		cmd := exec.Command("docker", "system", "prune", "-f")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			PrintWarning("Prune failed: %v", err)
		} else {
			PrintSuccess("System pruned")
		}
	}

	return nil
}
