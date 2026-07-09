package tuner

import (
	"testing"
)

// extractPartitionNumber feeds `growpart /dev/<disk> <n>` — a destructive
// partition-table operation — so its heuristic must be pinned down.
func TestExtractPartitionNumber(t *testing.T) {
	dt := &DiskTuner{}
	cases := []struct {
		disk, partition, want string
	}{
		{"sda", "sda1", "1"},
		{"sda", "sda12", "12"},
		{"vda", "vda2", "2"},
		{"nvme0n1", "nvme0n1p1", "1"},
		{"nvme0n1", "nvme0n1p10", "10"},
		{"mmcblk0", "mmcblk0p2", "2"},
	}
	for _, tc := range cases {
		if got := dt.extractPartitionNumber(tc.disk, tc.partition); got != tc.want {
			t.Errorf("extractPartitionNumber(%q, %q) = %q, want %q", tc.disk, tc.partition, got, tc.want)
		}
	}
}

func TestFindRootInTree(t *testing.T) {
	dt := &DiskTuner{}

	t.Run("root on a partition", func(t *testing.T) {
		devices := []BlockDevice{
			{Name: "sda", Type: "disk", Children: []BlockDevice{
				{Name: "sda1", Type: "part", Mountpoint: "/boot"},
				{Name: "sda2", Type: "part", Mountpoint: "/"},
			}},
		}
		disk, part, err := dt.findRootInTree(devices)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if disk != "sda" || part != "2" {
			t.Errorf("got (%q, %q), want (sda, 2)", disk, part)
		}
	})

	t.Run("root on a raw disk is refused", func(t *testing.T) {
		devices := []BlockDevice{{Name: "sda", Type: "disk", Mountpoint: "/"}}
		if _, _, err := dt.findRootInTree(devices); err == nil {
			t.Error("expected an error for a raw-disk root")
		}
	})

	t.Run("LVM root is refused", func(t *testing.T) {
		devices := []BlockDevice{
			{Name: "sda", Type: "disk", Children: []BlockDevice{
				{Name: "sda1", Type: "part", Children: []BlockDevice{
					{Name: "vg-root", Type: "lvm", Mountpoint: "/"},
				}},
			}},
		}
		if _, _, err := dt.findRootInTree(devices); err == nil {
			t.Error("expected an error for an LVM root")
		}
	})

	t.Run("no root found", func(t *testing.T) {
		devices := []BlockDevice{{Name: "sdb", Type: "disk"}}
		if _, _, err := dt.findRootInTree(devices); err == nil {
			t.Error("expected an error when no root exists")
		}
	})
}
