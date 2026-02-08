package tuner

import (
	"strings"
)

type MockExecutor struct {
	RunCalls         []string
	RunSilentCalls   []string
	RunError         error
	RunSilentOutputs map[string]string // Key can be full command or just executable name
	RunSilentError   error
	LookPathResult   string
	LookPathError    error
}

func NewMockExecutor() *MockExecutor {
	return &MockExecutor{
		RunCalls:         []string{},
		RunSilentCalls:   []string{},
		RunSilentOutputs: make(map[string]string),
	}
}

func (m *MockExecutor) Run(name string, args ...string) error {
	cmd := name
	if len(args) > 0 {
		cmd += " " + strings.Join(args, " ")
	}
	m.RunCalls = append(m.RunCalls, cmd)
	return m.RunError
}

func (m *MockExecutor) RunSilent(name string, args ...string) (string, error) {
	cmd := name
	if len(args) > 0 {
		cmd += " " + strings.Join(args, " ")
	}
	m.RunSilentCalls = append(m.RunSilentCalls, cmd)

	// Check exact match first
	if val, ok := m.RunSilentOutputs[cmd]; ok {
		return val, m.RunSilentError
	}

	// Check command name only (fallback)
	if val, ok := m.RunSilentOutputs[name]; ok {
		return val, m.RunSilentError
	}

	return "", m.RunSilentError
}

func (m *MockExecutor) LookPath(file string) (string, error) {
	if m.LookPathError != nil {
		return "", m.LookPathError
	}
	if m.LookPathResult != "" {
		return m.LookPathResult, nil
	}
	return "/usr/bin/" + file, nil
}
