package tuner

import (
	"strings"
	"testing"
)

// sshd uses the FIRST active occurrence of a directive; hardening must
// rewrite that occurrence, not append a value that would be ignored.
func TestSetSSHDirective_ReplacesFirstAndCommentsLater(t *testing.T) {
	content := "Port 22\nPermitRootLogin yes\nX11Forwarding no\nPermitRootLogin prohibit-password\n"

	result, changed := setSSHDirective(content, "PermitRootLogin", "no")

	if !changed {
		t.Fatal("expected a change")
	}
	if !sshDirectiveIs(result, "PermitRootLogin", "no") {
		t.Errorf("effective value is not 'no':\n%s", result)
	}
	// The later duplicate must be neutralized, not left active
	activeCount := 0
	for _, line := range strings.Split(result, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "PermitRootLogin") {
			activeCount++
		}
	}
	if activeCount != 1 {
		t.Errorf("expected exactly 1 active PermitRootLogin line, got %d:\n%s", activeCount, result)
	}
	if !strings.Contains(result, "X11Forwarding no") {
		t.Errorf("unrelated directive lost:\n%s", result)
	}
}

func TestSetSSHDirective_AppendsWhenAbsentOrOnlyCommented(t *testing.T) {
	content := "Port 22\n#PermitRootLogin yes\n"

	result, changed := setSSHDirective(content, "PermitRootLogin", "no")

	if !changed {
		t.Fatal("expected a change")
	}
	if !sshDirectiveIs(result, "PermitRootLogin", "no") {
		t.Errorf("directive was not effectively set:\n%s", result)
	}
	if !strings.Contains(result, "#PermitRootLogin yes") {
		t.Errorf("commented line should be preserved as-is:\n%s", result)
	}
}

func TestSetSSHDirective_NoChangeWhenAlreadyEffective(t *testing.T) {
	content := "PermitRootLogin no\nPort 22\n"

	result, changed := setSSHDirective(content, "PermitRootLogin", "no")

	if changed {
		t.Errorf("no change expected, got:\n%s", result)
	}
}

// A commented "#PermitRootLogin no" must NOT count as hardening applied —
// that false positive made the original tool skip the fix entirely.
func TestSSHDirectiveIs_IgnoresCommentsAndUsesFirstMatch(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    bool
	}{
		{"commented no does not count", "#PermitRootLogin no\n", false},
		{"first match wins over later value", "PermitRootLogin yes\nPermitRootLogin no\n", false},
		{"first match is no", "PermitRootLogin no\nPermitRootLogin yes\n", true},
		{"case-insensitive keyword", "permitrootlogin NO\n", true},
		{"absent", "Port 22\n", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := sshDirectiveIs(tc.content, "PermitRootLogin", "no"); got != tc.want {
				t.Errorf("sshDirectiveIs(%q) = %v, want %v", tc.content, got, tc.want)
			}
		})
	}
}
