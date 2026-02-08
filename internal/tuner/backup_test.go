package tuner

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestBackupManager_RestoreFromManifest(t *testing.T) {
	// Setup Temp Dirs
	tmpDir, err := os.MkdirTemp("", "vmware_tuner_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	backupDir := filepath.Join(tmpDir, "backups", "20230101-120000")
	if err := os.MkdirAll(backupDir, 0700); err != nil {
		t.Fatalf("Failed to create backup dir: %v", err)
	}

	// Create a fake system file to restore to
	sysFile := filepath.Join(tmpDir, "etc", "sysctl.conf")
	if err := os.MkdirAll(filepath.Dir(sysFile), 0755); err != nil {
		t.Fatalf("Failed to create sys dir: %v", err)
	}
	// Initial content (corrupted or old)
	if err := os.WriteFile(sysFile, []byte("bad_config=1"), 0644); err != nil {
		t.Fatalf("Failed to write sys file: %v", err)
	}

	// Create the backup file
	backupFile := "sysctl.conf"
	backupPath := filepath.Join(backupDir, backupFile)
	expectedContent := "vm.swappiness=10\n"
	if err := os.WriteFile(backupPath, []byte(expectedContent), 0644); err != nil {
		t.Fatalf("Failed to write backup file: %v", err)
	}

	// Create Manifest
	manifest := Manifest{
		Timestamp: "20230101-120000",
		Entries: []ManifestEntry{
			{
				OriginalPath: sysFile,
				BackupPath:   backupFile,
				Mode:         0644,
			},
		},
	}
	manifestData, _ := json.Marshal(manifest)
	if err := os.WriteFile(filepath.Join(backupDir, "manifest.json"), manifestData, 0644); err != nil {
		t.Fatalf("Failed to write manifest: %v", err)
	}

	// Setup Mock Executor
	mockExec := NewMockExecutor()
	mockExec.LookPathResult = "/usr/sbin/update-grub" // Pretend update-grub exists

	// Create BackupManager
	bm := &BackupManager{
		BackupDir: backupDir,
		Timestamp: "20230101-120000",
		Executor:  mockExec,
	}

	// Run Restore
	err = bm.RestoreFromManifest()
	if err != nil {
		t.Fatalf("RestoreFromManifest failed: %v", err)
	}

	// Verify File Content
	content, err := os.ReadFile(sysFile)
	if err != nil {
		t.Fatalf("Failed to read restored file: %v", err)
	}
	if string(content) != expectedContent {
		t.Errorf("Expected content '%s', got '%s'", expectedContent, string(content))
	}

	// Verify System Calls
	verifyCall(t, mockExec.RunCalls, "systemctl daemon-reload")
	verifyCall(t, mockExec.RunCalls, "sysctl --system")

	// We mocked update-grub presence, but it only runs if /etc/default/grub exists.
	// In our temp env it doesn't, so it shouldn't be called unless we mock that file existence too.
	// The code does: if _, err := os.Stat("/etc/default/grub"); err == nil
	// Since we can't easily mock os.Stat for absolute paths without more refactoring (FileSystem interface),
	// we accept that grub update won't be called in this test.
}
