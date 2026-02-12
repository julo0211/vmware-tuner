package tuner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBackupFile_Security(t *testing.T) {
	// Setup temp dirs
	tmpDir, err := os.MkdirTemp("", "tuner-test-backup")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	sourceDir := filepath.Join(tmpDir, "source")
	backupDir := filepath.Join(tmpDir, "backup")
	if err := os.MkdirAll(sourceDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(backupDir, 0700); err != nil {
		t.Fatal(err)
	}

	bm := &BackupManager{
		BackupDir: backupDir,
		Timestamp: "20230101-000000",
	}

	// Case 1: Normal backup
	sourceFile := filepath.Join(sourceDir, "testfile.conf")
	if err := os.WriteFile(sourceFile, []byte("secret-config"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := bm.BackupFile(sourceFile); err != nil {
		t.Fatalf("BackupFile failed: %v", err)
	}

	// Verify backup exists
	backupPath := filepath.Join(backupDir, "testfile.conf")
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		t.Errorf("Backup file not created")
	}

	// Case 2: Security check - Pre-existing file (simulating attack or race)
	// Create a NEW source file to backup
	sourceFile2 := filepath.Join(sourceDir, "testfile2.conf")
	if err := os.WriteFile(sourceFile2, []byte("new-config"), 0644); err != nil {
		t.Fatal(err)
	}

	// Pre-create the backup file (simulating attacker created it or pre-existing)
	backupPath2 := filepath.Join(backupDir, "testfile2.conf")
	attackerContent := "attacker-content"
	if err := os.WriteFile(backupPath2, []byte(attackerContent), 0644); err != nil {
		t.Fatal(err)
	}

	// Try to backup.
	// EXPECTED BEHAVIOR:
	// - Before fix: Succeeded (overwrote file) -> Test FAIL
	// - After fix: Fail (O_EXCL check) -> Test PASS
	err = bm.BackupFile(sourceFile2)

	// Check content after attempt
	content, _ := os.ReadFile(backupPath2)
	contentStr := string(content)

	// We want the behavior: DO NOT OVERWRITE.
	if contentStr != attackerContent {
		t.Errorf("SECURITY FAIL: BackupFile overwrote existing file! Content became: %s", contentStr)
	}

	// We also expect an error from BackupFile because file exists
	if err == nil {
		t.Errorf("SECURITY FAIL: BackupFile should return error when destination exists (O_EXCL missing)")
	}
}
