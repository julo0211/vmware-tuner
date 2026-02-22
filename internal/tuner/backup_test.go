package tuner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBackupFile(t *testing.T) {
	// Setup temporary directory for backups
	backupDir, err := os.MkdirTemp("", "vmware-tuner-backup-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(backupDir)

	// Setup source file
	sourceFile, err := os.CreateTemp("", "source-file")
	if err != nil {
		t.Fatalf("Failed to create source file: %v", err)
	}
	defer os.Remove(sourceFile.Name())

	content := []byte("test content")
	if _, err := sourceFile.Write(content); err != nil {
		t.Fatalf("Failed to write to source file: %v", err)
	}
	sourceFile.Close()

	// Initialize BackupManager
	bm := &BackupManager{
		BackupDir: backupDir,
		Timestamp: "test-timestamp",
	}

	if err := bm.Initialize(); err != nil {
		t.Fatalf("Failed to initialize backup manager: %v", err)
	}

	// execute BackupFile
	if err := bm.BackupFile(sourceFile.Name()); err != nil {
		t.Fatalf("BackupFile failed: %v", err)
	}

	// Verify backup exists
	backupPath := filepath.Join(backupDir, filepath.Base(sourceFile.Name()))
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		t.Errorf("Backup file not created at %s", backupPath)
	}

	// Verify content
	backupContent, err := os.ReadFile(backupPath)
	if err != nil {
		t.Fatalf("Failed to read backup file: %v", err)
	}
	if string(backupContent) != string(content) {
		t.Errorf("Content mismatch: expected %s, got %s", content, backupContent)
	}

	// Verify manifest exists
	manifestPath := filepath.Join(backupDir, "manifest.json")
	if _, err := os.Stat(manifestPath); os.IsNotExist(err) {
		t.Errorf("Manifest file not created at %s", manifestPath)
	}
}
