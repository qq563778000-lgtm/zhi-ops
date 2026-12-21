package agentupgrade

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const (
	ChannelStable = "stable"
	ChannelEdge   = "edge"
	EdgeTag       = "edge"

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

var (
	sha256HexRe = regexp.MustCompile(`^[a-fA-F0-9]{64}$`)
	validTagRe  = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+([+-][0-9A-Za-z.-]+)?$`)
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

type BackupItem struct {
	Name      string `json:"name"`
	Path      string `json:"path"`
	CreatedAt string `json:"createdAt"`
}

func UpgradeDir(installDir string) string {
	return filepath.Join(installDir, "zhiops", "upgrade")
}

func UpgradeTmpDir(installDir string) string {
	return filepath.Join(installDir, "zhiops", "tmp", "upgrade")
}

func UpgradeStagingDir(installDir string) string {
	return filepath.Join(UpgradeTmpDir(installDir), "staging")
}

func NormalizeChannel(channel string) string {
	if strings.EqualFold(strings.TrimSpace(channel), ChannelEdge) {
		return ChannelEdge
	}
	return ChannelStable
}

func SanitizeTag(tag string) (string, error) {
	trimmed := strings.TrimSpace(tag)
	if strings.EqualFold(trimmed, EdgeTag) {
		return EdgeTag, nil
	}
	if !validTagRe.MatchString(trimmed) {
		return "", fmt.Errorf("invalid release version tag: %q", tag)
	}
	return trimmed, nil
}

func IsValidSHA256(val string) bool {
	return sha256HexRe.MatchString(strings.TrimSpace(val))
}

func LoadBuildMeta(installDir string) (*BuildMeta, error) {
	data, err := os.ReadFile(filepath.Join(UpgradeDir(installDir), "current.json"))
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

func LoadUpgradeStatus(installDir string) (*UpgradeStatus, error) {
	data, err := os.ReadFile(filepath.Join(UpgradeDir(installDir), "status.json"))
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
	target := filepath.Join(UpgradeDir(installDir), "status.json")
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(status, "", "  ")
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
	indicators := []string{
		"/usr/local/bin/zhiops-core",
		"/etc/systemd/system/zhiops-core.service",
		"/etc/init.d/zhiops-core",
	}
	for _, p := range indicators {
		if _, err := os.Stat(p); err == nil {
			return "all-in-one"
		}
	}
	return "agent-only"
}

func ListBackups(installDir string) []BackupItem {
	root := UpgradeTmpDir(installDir)
	entries, err := os.ReadDir(root)
	if err != nil {
		return []BackupItem{}
	}
	type scored struct {
		item    BackupItem
		modTime int64
	}
	var list []scored
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasPrefix(name, "v") && !strings.HasPrefix(name, EdgeTag+"-") {
			continue
		}
		fullPath := filepath.Join(root, name)
		info, err := entry.Info()
		if err != nil {
			continue
		}
		list = append(list, scored{
			item: BackupItem{
				Name:      name,
				Path:      fullPath,
				CreatedAt: info.ModTime().Format("2006-01-02 15:04:05"),
			},
			modTime: info.ModTime().UnixNano(),
		})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].modTime != list[j].modTime {
			return list[i].modTime > list[j].modTime
		}
		return list[i].item.Name > list[j].item.Name
	})
	res := make([]BackupItem, 0, len(list))
	for _, s := range list {
		res = append(res, s.item)
	}
	return res
}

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

func WriteAndVerifyStream(dst string, r io.Reader, expectedHex string, maxBytes int64) (string, int64, error) {
	expected := strings.ToLower(strings.TrimSpace(expectedHex))
	if !sha256HexRe.MatchString(expected) {
		return "", 0, fmt.Errorf("invalid expected sha256: %q", expectedHex)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return "", 0, err
	}
	tmp := dst + ".part"
	_ = os.Remove(tmp)
	f, err := os.Create(tmp)
	if err != nil {
		return "", 0, err
	}
	success := false
	defer func() {
		_ = f.Close()
		if !success {
			_ = os.Remove(tmp)
		}
	}()

	reader := r
	if maxBytes > 0 {
		reader = io.LimitReader(r, maxBytes+1)
	}
	h := sha256.New()
	written, err := io.Copy(io.MultiWriter(f, h), reader)
	if err != nil {
		return "", written, err
	}
	if maxBytes > 0 && written > maxBytes {
		return "", written, fmt.Errorf("uploaded package exceeds maximum allowed size (%d bytes)", maxBytes)
	}
	actual := hex.EncodeToString(h.Sum(nil))
	if actual != expected {
		return actual, written, fmt.Errorf("sha256 mismatch: expected %s, got %s", expected, actual)
	}
	if err := f.Sync(); err != nil {
		return actual, written, err
	}
	if err := f.Close(); err != nil {
		return actual, written, err
	}
	if err := os.Rename(tmp, dst); err != nil {
		return actual, written, err
	}
	success = true
	return actual, written, nil
}

func ValidateArchive(tarGzPath, targetArch string, requireCore bool) error {
	f, err := os.Open(tarGzPath)
	if err != nil {
		return err
	}
	defer f.Close()

	gzr, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("invalid gzip archive: %w", err)
	}
	defer gzr.Close()

	tr := tar.NewReader(gzr)
	var (
		hasCore       bool
		hasAgent      bool
		hasCtl        bool
		hasLang       bool
		hasInitscript bool
		rootPrefix    string
		coreChecked   bool
		agentChecked  bool
	)

	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("invalid tar archive: %w", err)
		}
		if err := validateTarEntryName(hdr.Name); err != nil {
			return err
		}
		if hdr.Typeflag == tar.TypeSymlink || hdr.Typeflag == tar.TypeLink {
			if err := validateTarLinkTarget(hdr.Name, hdr.Linkname); err != nil {
				return err
			}
		}

		clean := strings.TrimPrefix(path.Clean(strings.ReplaceAll(hdr.Name, "\\", "/")), "./")
		if clean == "." || clean == "" {
			continue
		}
		parts := strings.SplitN(clean, "/", 2)
		if rootPrefix == "" && len(parts) == 2 {
			rootPrefix = parts[0]
		}
		rel := clean
		if rootPrefix != "" && strings.HasPrefix(clean, rootPrefix+"/") {
			rel = strings.TrimPrefix(clean, rootPrefix+"/")
		}

		switch {
		case rel == "zhiops-core":
			hasCore = true
			if targetArch != "" && hdr.Typeflag == tar.TypeReg {
				if err := checkELFArch(tr, targetArch); err != nil {
					return fmt.Errorf("zhiops-core arch check failed: %w", err)
				}
				coreChecked = true
			}
		case rel == "zhiops-agent":
			hasAgent = true
			if targetArch != "" && hdr.Typeflag == tar.TypeReg {
				if err := checkELFArch(tr, targetArch); err != nil {
					return fmt.Errorf("zhiops-agent arch check failed: %w", err)
				}
				agentChecked = true
			}
		case rel == "zhictl":
			hasCtl = true
		case rel == "lang" || strings.HasPrefix(rel, "lang/"):
			hasLang = true
		case rel == "initscript" || strings.HasPrefix(rel, "initscript/"):
			hasInitscript = true
		}
	}

	if !hasAgent {
		return errors.New("release archive missing zhiops-agent")
	}
	if requireCore && !hasCore {
		return errors.New("release archive missing zhiops-core")
	}
	if !hasCtl {
		return errors.New("release archive missing zhictl")
	}
	if !hasLang {
		return errors.New("release archive missing lang directory")
	}
	if !hasInitscript {
		return errors.New("release archive missing initscript directory")
	}
	if targetArch != "" && !agentChecked {
		return errors.New("release archive zhiops-agent is not a regular binary file")
	}
	if requireCore && targetArch != "" && !coreChecked {
		return errors.New("release archive zhiops-core is not a regular binary file")
	}
	return nil
}

func validateTarEntryName(name string) error {
	norm := strings.ReplaceAll(name, "\\", "/")
	if strings.HasPrefix(norm, "/") {
		return fmt.Errorf("archive contains absolute path: %s", name)
	}
	cleaned := path.Clean(norm)
	if cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return fmt.Errorf("archive contains path traversal: %s", name)
	}
	for _, seg := range strings.Split(norm, "/") {
		if seg == ".." {
			return fmt.Errorf("archive contains path traversal: %s", name)
		}
	}
	return nil
}

func validateTarLinkTarget(name, linkname string) error {
	norm := strings.ReplaceAll(linkname, "\\", "/")
	if strings.HasPrefix(norm, "/") {
		return fmt.Errorf("archive symlink %s points to absolute path %s", name, linkname)
	}
	target := path.Clean(path.Join(path.Dir(strings.ReplaceAll(name, "\\", "/")), norm))
	if target == ".." || strings.HasPrefix(target, "../") {
		return fmt.Errorf("archive symlink %s escapes root: %s", name, linkname)
	}
	return nil
}

func checkELFArch(r io.Reader, targetArch string) error {
	var hdr [20]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return fmt.Errorf("unable to read ELF header: %w", err)
	}
	if string(hdr[0:4]) != "\x7fELF" {
		return errors.New("binary is not a valid Linux ELF executable")
	}
	var machine uint16
	switch hdr[5] {
	case 1:
		machine = binary.LittleEndian.Uint16(hdr[18:20])
	case 2:
		machine = binary.BigEndian.Uint16(hdr[18:20])
	default:
		return fmt.Errorf("unknown ELF endianness: %d", hdr[5])
	}
	switch targetArch {
	case "amd64":
		if machine != 0x3e {
			return fmt.Errorf("expected amd64 (EM_X86_64), got ELF machine 0x%x", machine)
		}
	case "arm64":
		if machine != 0xb7 {
			return fmt.Errorf("expected arm64 (EM_AARCH64), got ELF machine 0x%x", machine)
		}
	default:
		return fmt.Errorf("unsupported target architecture: %s", targetArch)
	}
	return nil
}
