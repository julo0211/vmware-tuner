package tuner

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

// CommandExecutor defines an interface for executing shell commands
type CommandExecutor interface {
	Run(name string, args ...string) error
	RunSilent(name string, args ...string) (string, error)
	LookPath(file string) (string, error)
}

// RealExecutor implements CommandExecutor using os/exec
type RealExecutor struct{}

func (e *RealExecutor) Run(name string, args ...string) error {
	PrintInfo("Running: %s %s", name, strings.Join(args, " "))
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("command failed: %w", err)
	}
	return nil
}

func (e *RealExecutor) RunSilent(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	output, err := cmd.CombinedOutput()
	return string(output), err
}

func (e *RealExecutor) LookPath(file string) (string, error) {
	return exec.LookPath(file)
}

// Default executor instance
var Executor CommandExecutor = &RealExecutor{}

// RunCommand executes a shell command using the default executor
func RunCommand(name string, args ...string) error {
	return Executor.Run(name, args...)
}

// RunCommandSilent executes a shell command silently using the default executor
func RunCommandSilent(name string, args ...string) (string, error) {
	return Executor.RunSilent(name, args...)
}

// InputReader is the source for user input, defaults to os.Stdin
var InputReader io.Reader = os.Stdin

// AskUser prompts the user with a question and returns true for yes, false for no
func AskUser(question string) bool {
	reader := bufio.NewReader(InputReader)
	for {
		fmt.Printf("%s (y/n): ", question)
		input, _ := reader.ReadString('\n')
		input = strings.ToLower(strings.TrimSpace(input))

		if input == "y" || input == "yes" {
			return true
		}
		if input == "n" || input == "no" {
			return false
		}
		PrintWarning("Please answer 'y' or 'n'")
	}
}

// Pause waits for the user to press Enter
func Pause() {
	fmt.Println()
	fmt.Println("Press Enter to return to menu...")
	bufio.NewReader(InputReader).ReadBytes('\n')
}
