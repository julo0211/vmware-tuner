package tuner

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestMergeParams_ReplacesManagedKeyInPlace(t *testing.T) {
	gt := &GrubTuner{}
	existing := []string{"quiet", "transparent_hugepage=never", "splash"}
	additions := []string{"transparent_hugepage=madvise", "nmi_watchdog=0"}

	result := gt.mergeParams(existing, additions)

	want := []string{"quiet", "transparent_hugepage=madvise", "splash", "nmi_watchdog=0"}
	if !reflect.DeepEqual(result, want) {
		t.Errorf("mergeParams = %v, want %v", result, want)
	}
}

// console= (and video=, earlycon=) may appear several times on a cmdline;
// merging must never collapse them.
func TestMergeParams_PreservesRepeatableParams(t *testing.T) {
	gt := &GrubTuner{}
	existing := []string{"console=tty0", "console=ttyS0,115200", "quiet"}
	additions := []string{"nmi_watchdog=0"}

	result := gt.mergeParams(existing, additions)

	want := []string{"console=tty0", "console=ttyS0,115200", "quiet", "nmi_watchdog=0"}
	if !reflect.DeepEqual(result, want) {
		t.Errorf("mergeParams = %v, want %v", result, want)
	}
}

func TestMergeParams_Idempotent(t *testing.T) {
	gt := &GrubTuner{}
	existing := []string{"quiet", "console=tty0", "console=ttyS0"}
	additions := gt.VMwareBootParams()

	once := gt.mergeParams(existing, additions)
	twice := gt.mergeParams(once, additions)

	if !reflect.DeepEqual(once, twice) {
		t.Errorf("merge not idempotent:\n once=%v\ntwice=%v", once, twice)
	}
}

func TestUpdateGrubLines_ReplacesExistingDefinition(t *testing.T) {
	gt := &GrubTuner{}
	lines := []string{
		"# comment",
		`GRUB_CMDLINE_LINUX_DEFAULT="quiet splash"`,
		`GRUB_TIMEOUT=5`,
	}

	result := gt.updateGrubLines(lines, "quiet nmi_watchdog=0")

	joined := strings.Join(result, "\n")
	if !strings.Contains(joined, `GRUB_CMDLINE_LINUX_DEFAULT="quiet nmi_watchdog=0"`) {
		t.Errorf("new cmdline missing:\n%s", joined)
	}
	if strings.Contains(joined, "quiet splash") {
		t.Errorf("old cmdline still present:\n%s", joined)
	}
	if !strings.Contains(joined, "GRUB_TIMEOUT=5") {
		t.Errorf("unrelated line lost:\n%s", joined)
	}
}

// Stock RHEL /etc/default/grub often has no GRUB_CMDLINE_LINUX_DEFAULT line
// at all; the update must add it, not silently do nothing.
func TestUpdateGrubLines_AppendsWhenMissing(t *testing.T) {
	gt := &GrubTuner{}
	lines := []string{
		`GRUB_TIMEOUT=5`,
		`GRUB_CMDLINE_LINUX="crashkernel=auto"`,
	}

	result := gt.updateGrubLines(lines, "nmi_watchdog=0")

	joined := strings.Join(result, "\n")
	if !strings.Contains(joined, `GRUB_CMDLINE_LINUX_DEFAULT="nmi_watchdog=0"`) {
		t.Errorf("missing definition was not appended:\n%s", joined)
	}
	if !strings.Contains(joined, `GRUB_CMDLINE_LINUX="crashkernel=auto"`) {
		t.Errorf("GRUB_CMDLINE_LINUX line must remain untouched:\n%s", joined)
	}
}

func TestParseGrubConfig_HandlesBothQuoteStyles(t *testing.T) {
	content := `GRUB_TIMEOUT=5
GRUB_CMDLINE_LINUX_DEFAULT="quiet splash"
GRUB_CMDLINE_LINUX='crashkernel=auto rhgb'
`
	tmp := filepath.Join(t.TempDir(), "grub")
	if err := os.WriteFile(tmp, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	gt := &GrubTuner{GrubPath: tmp}
	config, lines, err := gt.ParseGrubConfig()
	if err != nil {
		t.Fatal(err)
	}

	if got := config["GRUB_CMDLINE_LINUX_DEFAULT"]; got != "quiet splash" {
		t.Errorf("double-quoted value = %q, want %q", got, "quiet splash")
	}
	if got := config["GRUB_CMDLINE_LINUX"]; got != "crashkernel=auto rhgb" {
		t.Errorf("single-quoted value = %q, want %q", got, "crashkernel=auto rhgb")
	}
	if len(lines) != 3 {
		t.Errorf("expected 3 raw lines, got %d", len(lines))
	}
}
