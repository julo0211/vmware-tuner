package tuner

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// backupRoot is the single source of truth for where backups live.
const backupRoot = "/root/.vmware-tuner-backups"

// BackupManager handles configuration file backups
type BackupManager struct {
	BackupDir string
	Timestamp string
}

// ManifestEntry represents a single backed up file.
// Created marks files that did NOT exist before tuning: a restore removes
// them instead of copying a backup back.
type ManifestEntry struct {
	OriginalPath string      `json:"original_path"`
	BackupPath   string      `json:"backup_path,omitempty"`
	Mode         os.FileMode `json:"mode,omitempty"`
	Created      bool        `json:"created,omitempty"`
}

// Manifest represents the backup manifest. Services lists systemd units
// disabled by the debloat module so a restore can re-enable them.
type Manifest struct {
	Timestamp string          `json:"timestamp"`
	Entries   []ManifestEntry `json:"entries"`
	Services  []string        `json:"services,omitempty"`
}

// NewBackupManager creates a new backup manager with a fresh timestamp
func NewBackupManager() *BackupManager {
	timestamp := time.Now().Format("20060102-150405")
	return &BackupManager{
		BackupDir: filepath.Join(backupRoot, timestamp),
		Timestamp: timestamp,
	}
}

// NewBackupManagerAt returns a manager pointing at an existing backup
// directory (used by the restore flow).
func NewBackupManagerAt(timestamp string) *BackupManager {
	return &BackupManager{
		BackupDir: filepath.Join(backupRoot, timestamp),
		Timestamp: timestamp,
	}
}

// Initialize creates the backup directory
func (bm *BackupManager) Initialize() error {
	if err := os.MkdirAll(bm.BackupDir, 0700); err != nil {
		return fmt.Errorf("failed to create backup directory: %w", err)
	}
	return nil
}

// backupNameFor derives a collision-free backup file name from the full
// original path (/etc/default/grub -> etc_default_grub), so two files with
// the same base name cannot overwrite each other within one run.
func (bm *BackupManager) backupNameFor(originalPath string) string {
	return strings.ReplaceAll(strings.TrimPrefix(filepath.ToSlash(originalPath), "/"), "/", "_")
}

// BackupPathFor returns the on-disk backup location for an original path.
func (bm *BackupManager) BackupPathFor(originalPath string) string {
	return filepath.Join(bm.BackupDir, bm.backupNameFor(originalPath))
}

// BackupFile records the pre-tuning state of filePath. An existing file is
// copied into the backup directory; a missing file is recorded as "created"
// so the restore can delete it. A failure to persist the manifest is an
// error: proceeding would leave a destructive edit without a rollback record.
func (bm *BackupManager) BackupFile(filePath string) error {
	sourceInfo, err := os.Stat(filePath)
	if os.IsNotExist(err) {
		return bm.addEntry(ManifestEntry{OriginalPath: filePath, Created: true})
	}
	if err != nil {
		return fmt.Errorf("failed to stat %s: %w", filePath, err)
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w", filePath, err)
	}

	backupName := bm.backupNameFor(filePath)
	backupPath := filepath.Join(bm.BackupDir, backupName)
	if err := os.WriteFile(backupPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write backup file: %w", err)
	}
	if err := os.Chmod(backupPath, sourceInfo.Mode().Perm()); err != nil {
		PrintWarning("Could not preserve permissions on %s: %v", backupPath, err)
	}

	return bm.addEntry(ManifestEntry{
		OriginalPath: filePath,
		BackupPath:   backupName,
		Mode:         sourceInfo.Mode().Perm(),
	})
}

// BackupServices records systemd units disabled by the debloat module so
// the restore flow can re-enable them.
func (bm *BackupManager) BackupServices(services []string) error {
	manifest, err := bm.loadManifest()
	if err != nil {
		return err
	}
	known := make(map[string]bool, len(manifest.Services))
	for _, s := range manifest.Services {
		known[s] = true
	}
	for _, s := range services {
		if !known[s] {
			manifest.Services = append(manifest.Services, s)
		}
	}
	return bm.saveManifest(manifest)
}

// addEntry appends a file entry to the manifest, keeping only the first
// entry per original path (the true pre-tuning state).
func (bm *BackupManager) addEntry(entry ManifestEntry) error {
	manifest, err := bm.loadManifest()
	if err != nil {
		return err
	}
	for _, existing := range manifest.Entries {
		if existing.OriginalPath == entry.OriginalPath {
			return nil
		}
	}
	manifest.Entries = append(manifest.Entries, entry)
	return bm.saveManifest(manifest)
}

func (bm *BackupManager) manifestPath() string {
	return filepath.Join(bm.BackupDir, "manifest.json")
}

// loadManifest reads the manifest, returning an empty one if none exists
// yet. A corrupted manifest is an error, not a silent reset: overwriting it
// would destroy the rollback history.
func (bm *BackupManager) loadManifest() (*Manifest, error) {
	data, err := os.ReadFile(bm.manifestPath())
	if os.IsNotExist(err) {
		return &Manifest{Timestamp: bm.Timestamp, Entries: []ManifestEntry{}}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read manifest: %w", err)
	}
	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("manifest %s is corrupted: %w", bm.manifestPath(), err)
	}
	return &manifest, nil
}

func (bm *BackupManager) saveManifest(manifest *Manifest) error {
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal manifest: %w", err)
	}
	return WriteFileAtomic(bm.manifestPath(), data, 0644)
}

// RestoreFromManifest restores files based on the manifest.json: backed-up
// files are written back atomically, files created by the tuning are
// removed, and services disabled by the debloat module are re-enabled.
// It fails if any element could not be restored.
func (bm *BackupManager) RestoreFromManifest() error {
	if !FileExists(bm.manifestPath()) {
		return fmt.Errorf("manifest not found in %s", bm.BackupDir)
	}
	manifest, err := bm.loadManifest()
	if err != nil {
		return err
	}

	PrintInfo("Restauration du backup du %s...", manifest.Timestamp)
	var failures []string

	for _, entry := range manifest.Entries {
		if entry.Created {
			PrintInfo("Suppression du fichier créé par le tuning : %s", entry.OriginalPath)
			if err := os.Remove(entry.OriginalPath); err != nil && !os.IsNotExist(err) {
				failures = append(failures, fmt.Sprintf("%s: %v", entry.OriginalPath, err))
			}
			continue
		}

		PrintInfo("Restauration %s -> %s", entry.BackupPath, entry.OriginalPath)
		data, err := os.ReadFile(filepath.Join(bm.BackupDir, entry.BackupPath))
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s: %v", entry.OriginalPath, err))
			continue
		}
		mode := entry.Mode
		if mode == 0 {
			mode = 0644
		}
		if err := WriteFileAtomic(entry.OriginalPath, data, mode); err != nil {
			failures = append(failures, fmt.Sprintf("%s: %v", entry.OriginalPath, err))
			continue
		}
		if err := os.Chmod(entry.OriginalPath, mode); err != nil {
			PrintWarning("Impossible de restaurer les permissions de %s : %v", entry.OriginalPath, err)
		}
	}

	for _, svc := range manifest.Services {
		PrintInfo("Réactivation du service %s...", svc)
		if err := RunSilent("systemctl", "enable", "--now", svc); err != nil {
			failures = append(failures, fmt.Sprintf("service %s: %v", svc, err))
		}
	}

	// Trigger system reloads so the restored state takes effect
	if err := RunSilent("systemctl", "daemon-reload"); err != nil {
		PrintWarning("daemon-reload: %v", err)
	}
	if FileExists("/etc/default/grub") {
		if distro, derr := NewDistroManager(); derr == nil {
			if err := distro.UpdateGrub(); err != nil {
				failures = append(failures, fmt.Sprintf("grub: %v", err))
			}
		} else {
			PrintWarning("Distribution non détectée : régénérez GRUB manuellement (update-grub / grub2-mkconfig)")
		}
	}
	if err := RunSilent("sysctl", "--system"); err != nil {
		PrintWarning("sysctl --system: %v", err)
	}

	if len(failures) > 0 {
		for _, f := range failures {
			PrintError("Échec de restauration : %s", f)
		}
		return fmt.Errorf("restauration incomplète : %d élément(s) en échec", len(failures))
	}

	PrintSuccess("Restauration terminée.")
	PrintWarning("Un redémarrage est recommandé pour revenir complètement à l'état restauré.")
	return nil
}

// ListBackups lists all available backup timestamps
func ListBackups() ([]string, error) {
	if _, err := os.Stat(backupRoot); os.IsNotExist(err) {
		return []string{}, nil
	}

	entries, err := os.ReadDir(backupRoot)
	if err != nil {
		return nil, err
	}

	var backups []string
	for _, entry := range entries {
		if entry.IsDir() {
			backups = append(backups, entry.Name())
		}
	}
	return backups, nil
}
