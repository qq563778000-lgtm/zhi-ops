package upgrade

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type BuildMeta struct {
	Version          string `json:"version"`
	Sha256           string `json:"sha256"`
	AssetName        string `json:"assetName"`
	ReleaseUpdatedAt string `json:"releaseUpdatedAt"`
	InstalledAt      string `json:"installedAt"`
}

type UpgradeStatus struct {
	State         string `json:"state"`
	Step          string `json:"step"`
	Message       string `json:"message"`
	Error         string `json:"error,omitempty"`
	DeployMode    string `json:"deployMode,omitempty"`
	OldVersion    string `json:"oldVersion,omitempty"`
	OldSha256     string `json:"oldSha256,omitempty"`
	TargetVersion string `json:"targetVersion,omitempty"`
	TargetSha256  string `json:"targetSha256,omitempty"`
	BackupDir     string `json:"backupDir,omitempty"`
	StartedAt     string `json:"startedAt,omitempty"`
	UpdatedAt     string `json:"updatedAt,omitempty"`
	FinishedAt    string `json:"finishedAt,omitempty"`
}

const (
	StateIdle        = "idle"
	StateDownloading = "downloading"
	StateStaging     = "staging"
	StateBackingUp   = "backing_up"
	StateStopping    = "stopping"
	StateReplacing   = "replacing"
	StateRestarting  = "restarting"
	StateVerifying   = "verifying"
	StateSucceeded   = "succeeded"
	StateFailed      = "failed"
	StateRolledBack  = "rolled_back"
)

func UpgradeDir(installDir string) string {
	return filepath.Join(installDir, "zhiops", "upgrade")
}

func UpgradeTmpDir(installDir string) string {
	return filepath.Join(installDir, "zhiops", "tmp", "upgrade")
}

func UpgradeStagingDir(installDir string) string {
	return filepath.Join(UpgradeTmpDir(installDir), "staging")
}

func MetaFilePath(installDir string) string {
	return filepath.Join(UpgradeDir(installDir), "current.json")
}

func StatusFilePath(installDir string) string {
	return filepath.Join(UpgradeDir(installDir), "status.json")
}

func LoadBuildMeta(installDir string) (*BuildMeta, error) {
	data, err := os.ReadFile(MetaFilePath(installDir))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var meta BuildMeta
	if err := json.Unmarshal(data, &meta); err != nil {
		return nil, err
	}
	meta.Version = strings.TrimSpace(meta.Version)
	meta.Sha256 = strings.ToLower(strings.TrimSpace(meta.Sha256))
	return &meta, nil
}

func SaveBuildMeta(installDir string, meta BuildMeta) error {
	return writeJSONAtomic(MetaFilePath(installDir), meta)
}

func LoadUpgradeStatus(installDir string) (*UpgradeStatus, error) {
	data, err := os.ReadFile(StatusFilePath(installDir))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return &UpgradeStatus{State: StateIdle}, nil
		}
		return nil, err
	}
	var status UpgradeStatus
	if err := json.Unmarshal(data, &status); err != nil {
		return nil, err
	}
	if status.State == "" {
		status.State = StateIdle
	}
	return &status, nil
}

func SaveUpgradeStatus(installDir string, status UpgradeStatus) error {
	return writeJSONAtomic(StatusFilePath(installDir), status)
}

func writeJSONAtomic(target string, payload interface{}) error {
	dir := filepath.Dir(target)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	tmp := target + ".tmp"
	if err := os.WriteFile(tmp, raw, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, target)
}

func DetectDeployMode() string {
	coreIndicators := []string{
		"/usr/local/bin/zhiops-core",
		"/etc/systemd/system/zhiops-core.service",
		"/etc/init.d/zhiops-core",
	}
	for _, p := range coreIndicators {
		if _, err := os.Stat(p); err == nil {
			return "all-in-one"
		}
	}
	return "agent-only"
}

// ResolveBackupDir validates that backupDir resolves strictly within
// <installDir>/zhiops/tmp/upgrade and rejects path traversal.
func ResolveBackupDir(installDir, backupDir string) (string, error) {
	clean := strings.TrimSpace(backupDir)
	if clean == "" {
		return "", errors.New("backup directory is empty")
	}
	rootAbs, err := filepath.Abs(UpgradeTmpDir(installDir))
	if err != nil {
		return "", err
	}
	targetAbs, err := filepath.Abs(clean)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(rootAbs, targetAbs)
	if err != nil {
		return "", fmt.Errorf("invalid backup directory: %w", err)
	}
	if rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("backup directory must reside under %s", rootAbs)
	}
	return targetAbs, nil
}
