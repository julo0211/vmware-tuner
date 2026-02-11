package tuner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRemoveFilesByPattern(t *testing.T) {
	// Create a temporary directory
	tempDir, err := os.MkdirTemp("", "tuner_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create files
	files := []string{
		"keep_me.txt",
		"delete_me_1.log",
		"delete_me_2.log",
		"other.dat",
	}

	for _, f := range files {
		path := filepath.Join(tempDir, f)
		if err := os.WriteFile(path, []byte("test"), 0644); err != nil {
			t.Fatalf("Failed to create file %s: %v", f, err)
		}
	}

	// Instance of TemplateTuner
	tt := &TemplateTuner{}

	// Pattern to delete: *.log in tempDir
	pattern := filepath.Join(tempDir, "*.log")

	// Call the function
	tt.removeFilesByPattern(pattern)

	// Verify
	if _, err := os.Stat(filepath.Join(tempDir, "keep_me.txt")); os.IsNotExist(err) {
		t.Error("keep_me.txt was incorrectly deleted")
	}

	if _, err := os.Stat(filepath.Join(tempDir, "delete_me_1.log")); err == nil {
		t.Error("delete_me_1.log was NOT deleted")
	}

	if _, err := os.Stat(filepath.Join(tempDir, "delete_me_2.log")); err == nil {
		t.Error("delete_me_2.log was NOT deleted")
	}
}
