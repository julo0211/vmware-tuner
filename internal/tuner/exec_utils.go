package tuner

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// stdinReader is the single shared reader for all interactive input.
// Using one buffered reader everywhere prevents losing piped input that a
// throwaway reader would have buffered, and lets EOF be detected reliably.
var stdinReader = bufio.NewReader(os.Stdin)

// ReadLine reads one line from stdin, trimmed of surrounding whitespace.
// When input is exhausted it returns the final partial line (if any) with a
// nil error first, then an error on subsequent calls.
func ReadLine() (string, error) {
	line, err := stdinReader.ReadString('\n')
	line = strings.TrimSpace(line)
	if err != nil && line == "" {
		return "", err
	}
	return line, nil
}

// RunSilent executes a command without streaming output. On failure the
// returned error includes the command's combined output so callers can
// surface a meaningful message instead of discarding it.
func RunSilent(name string, args ...string) error {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		if msg := strings.TrimSpace(string(out)); msg != "" {
			return fmt.Errorf("%s: %v (%s)", name, err, msg)
		}
		return fmt.Errorf("%s: %v", name, err)
	}
	return nil
}

// AskUser prompts the user with a question and returns true for yes, false
// for no. End of input (EOF) is treated as "no" so the tool cannot spin
// forever when running without a terminal.
func AskUser(question string) bool {
	for {
		fmt.Printf("%s (y/n): ", question)
		input, err := ReadLine()
		switch strings.ToLower(input) {
		case "y", "yes":
			return true
		case "n", "no":
			return false
		}
		if err != nil {
			fmt.Println()
			PrintWarning("No answer (end of input), assuming 'no'")
			return false
		}
		PrintWarning("Please answer 'y' or 'n'")
	}
}

// Pause waits for the user to press Enter.
func Pause() {
	fmt.Println()
	fmt.Println("Press Enter to return to menu...")
	_, _ = stdinReader.ReadString('\n')
}
