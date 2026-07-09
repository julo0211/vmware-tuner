package tuner

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestOptimizeEntry_AddsAndRemovesOptions(t *testing.T) {
	ft := NewFstabTuner(false)
	entry := &FstabEntry{
		FSType:     "ext4",
		MountPoint: "/",
		Options:    []string{"defaults", "discard"},
	}

	modified := ft.OptimizeEntry(entry)

	if !modified {
		t.Fatal("expected entry to be modified")
	}
	// discard removed, noatime/nodiratime/commit=60 added, sorted output
	want := []string{"commit=60", "defaults", "noatime", "nodiratime"}
	if !reflect.DeepEqual(entry.Options, want) {
		t.Errorf("options = %v, want %v", entry.Options, want)
	}
}

func TestOptimizeEntry_RemovesConflictingAtimeOptions(t *testing.T) {
	ft := NewFstabTuner(false)
	entry := &FstabEntry{
		FSType:     "ext4",
		MountPoint: "/data",
		Options:    []string{"defaults", "strictatime", "relatime"},
	}

	if !ft.OptimizeEntry(entry) {
		t.Fatal("expected entry to be modified")
	}
	for _, opt := range entry.Options {
		if opt == "strictatime" || opt == "relatime" {
			t.Errorf("conflicting option %q survived: %v", opt, entry.Options)
		}
	}
	joined := strings.Join(entry.Options, ",")
	if !strings.Contains(joined, "noatime") {
		t.Errorf("noatime missing from %v", entry.Options)
	}
}

func TestOptimizeEntry_AlreadyOptimizedIsNoOp(t *testing.T) {
	ft := NewFstabTuner(false)
	entry := &FstabEntry{
		FSType:     "ext4",
		MountPoint: "/",
		Options:    []string{"commit=30", "defaults", "noatime", "nodiratime"},
	}
	before := append([]string(nil), entry.Options...)

	if ft.OptimizeEntry(entry) {
		t.Errorf("already-optimized entry reported as modified (options: %v)", entry.Options)
	}
	if !reflect.DeepEqual(entry.Options, before) {
		t.Errorf("options changed on a no-op: %v -> %v", before, entry.Options)
	}
}

func TestOptimizeEntry_SkipsNonExt4(t *testing.T) {
	ft := NewFstabTuner(false)
	for _, fsType := range []string{"xfs", "swap", "vfat", "btrfs"} {
		entry := &FstabEntry{FSType: fsType, MountPoint: "/x", Options: []string{"defaults", "discard"}}
		if ft.OptimizeEntry(entry) {
			t.Errorf("entry with fstype %s should not be modified", fsType)
		}
	}
}

// The determinism test must NOT sort before comparing: sorting would hide
// exactly the non-deterministic map iteration it exists to catch.
func TestOptimizeEntry_Deterministic(t *testing.T) {
	ft := NewFstabTuner(false)

	var first []string
	for i := 0; i < 100; i++ {
		entry := &FstabEntry{
			FSType:     "ext4",
			MountPoint: "/",
			Options:    []string{"defaults", "discard", "strictatime"},
		}
		ft.OptimizeEntry(entry)

		if i == 0 {
			first = append([]string(nil), entry.Options...)
			continue
		}
		if !reflect.DeepEqual(first, entry.Options) {
			t.Fatalf("non-deterministic result at iteration %d: %v vs %v", i, first, entry.Options)
		}
	}
}

func TestFstabRoundTripPreservesContent(t *testing.T) {
	// "broken incomplete line" has fewer than 4 fields, which is the
	// parser's threshold for keeping a line verbatim as a comment
	content := `# /etc/fstab: static file system information
UUID=abc-123                                  /               ext4    errors=remount-ro 0 1
/dev/sdb1 /data ext4 defaults
broken incomplete line
/swapfile                                     none            swap    sw 0 0
`
	tmp := filepath.Join(t.TempDir(), "fstab")
	if err := os.WriteFile(tmp, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	ft := &FstabTuner{FstabPath: tmp}
	entries, err := ft.ParseFstab()
	if err != nil {
		t.Fatal(err)
	}

	regenerated := ft.GenerateFstab(entries)

	// Comments and malformed lines survive verbatim
	for _, verbatim := range []string{"# /etc/fstab: static file system information", "broken incomplete line"} {
		if !strings.Contains(regenerated, verbatim) {
			t.Errorf("line %q lost in round trip:\n%s", verbatim, regenerated)
		}
	}
	// Short entries get default dump/pass fields
	var dataEntry *FstabEntry
	for i := range entries {
		if entries[i].MountPoint == "/data" {
			dataEntry = &entries[i]
		}
	}
	if dataEntry == nil {
		t.Fatal("/data entry not parsed")
	}
	if dataEntry.Dump != "0" || dataEntry.Pass != "0" {
		t.Errorf("default dump/pass = %q/%q, want 0/0", dataEntry.Dump, dataEntry.Pass)
	}
	// Every device still present
	for _, device := range []string{"UUID=abc-123", "/dev/sdb1", "/swapfile"} {
		if !strings.Contains(regenerated, device) {
			t.Errorf("device %q lost in round trip:\n%s", device, regenerated)
		}
	}
}

func TestFstabOptimizeIsIdempotent(t *testing.T) {
	ft := NewFstabTuner(false)
	entry := &FstabEntry{FSType: "ext4", MountPoint: "/", Options: []string{"defaults", "discard"}}

	if !ft.OptimizeEntry(entry) {
		t.Fatal("first pass should modify")
	}
	afterFirst := append([]string(nil), entry.Options...)
	if ft.OptimizeEntry(entry) {
		t.Errorf("second pass modified again: %v -> %v", afterFirst, entry.Options)
	}
}
