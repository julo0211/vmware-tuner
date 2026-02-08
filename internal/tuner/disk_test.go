package tuner

import (
	"bytes"
	"os"
	"testing"
)

func TestDiskTuner_ExpandRoot_Ext4(t *testing.T) {
	// Setup Mock
	mockExec := NewMockExecutor()

	// Mock lsblk output
	lsblkJSON := `{
		"blockdevices": [
			{
				"name": "sda",
				"type": "disk",
				"children": [
					{
						"name": "sda1",
						"type": "part",
						"mountpoint": "/"
					}
				]
			}
		]
	}`
	mockExec.RunSilentOutputs["lsblk -J -o NAME,TYPE,MOUNTPOINT"] = lsblkJSON

	// Mock findmnt
	mockExec.RunSilentOutputs["findmnt / -o FSTYPE -n"] = "ext4"

	// Mock growpart check
	mockExec.LookPathResult = "/usr/bin/growpart"

	// Mock User Input (Yes)
	var buf bytes.Buffer
	buf.WriteString("yes\n")
	InputReader = &buf
	defer func() { InputReader = os.Stdin }() // Restore

	// Create Tuner
	dt := &DiskTuner{
		Distro:   &DistroManager{},
		Executor: mockExec,
	}

	// Run
	err := dt.ExpandRoot(true)
	if err != nil {
		t.Fatalf("ExpandRoot failed: %v", err)
	}

	// Verify calls
	verifyCall(t, mockExec.RunSilentCalls, "growpart /dev/sda 1")
	verifyCall(t, mockExec.RunSilentCalls, "resize2fs /dev/sda1")
}

func TestDiskTuner_ExpandRoot_XFS_NVMe(t *testing.T) {
	// Setup Mock
	mockExec := NewMockExecutor()

	// Mock lsblk output for NVMe
	lsblkJSON := `{
		"blockdevices": [
			{
				"name": "nvme0n1",
				"type": "disk",
				"children": [
					{
						"name": "nvme0n1p2",
						"type": "part",
						"mountpoint": "/"
					}
				]
			}
		]
	}`
	mockExec.RunSilentOutputs["lsblk -J -o NAME,TYPE,MOUNTPOINT"] = lsblkJSON

	// Mock findmnt
	mockExec.RunSilentOutputs["findmnt / -o FSTYPE -n"] = "xfs"

	// Mock growpart check
	mockExec.LookPathResult = "/usr/bin/growpart"

	// Mock User Input (Yes)
	var buf bytes.Buffer
	buf.WriteString("y\n")
	InputReader = &buf
	defer func() { InputReader = os.Stdin }() // Restore

	// Create Tuner
	dt := &DiskTuner{
		Distro:   &DistroManager{},
		Executor: mockExec,
	}

	// Run
	err := dt.ExpandRoot(true)
	if err != nil {
		t.Fatalf("ExpandRoot failed: %v", err)
	}

	// Verify calls
	// Partition parsing: nvme0n1p2 -> Disk: nvme0n1, Part: 2
	verifyCall(t, mockExec.RunSilentCalls, "growpart /dev/nvme0n1 2")
	// XFS uses xfs_growfs /
	verifyCall(t, mockExec.RunSilentCalls, "xfs_growfs /")
}
