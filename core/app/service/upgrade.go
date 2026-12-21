package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/qq563778000-lgtm/zhi-ops/core/app/dto"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/repo"
	"github.com/qq563778000-lgtm/zhi-ops/core/buserr"
	"github.com/qq563778000-lgtm/zhi-ops/core/global"
	"github.com/qq563778000-lgtm/zhi-ops/core/utils/common"
	"github.com/qq563778000-lgtm/zhi-ops/core/utils/encrypt"
	upgradeUtil "github.com/qq563778000-lgtm/zhi-ops/core/utils/upgrade"
)

var upgradeActionMu sync.Mutex

type UpgradeService struct{}

type IUpgradeService interface {
	Upgrade(req dto.Upgrade) error
	Rollback(req dto.OperateByID) error
	LoadNotes(req dto.Upgrade) (string, error)
	SearchUpgrade() (*dto.UpgradeInfo, error)
	LoadRelease() ([]dto.ReleasesNotes, error)
	GetUpgradeStatus() (*dto.UpgradeStatusResp, error)
}

func NewIUpgradeService() IUpgradeService {
	return &UpgradeService{}
}

func (u *UpgradeService) loadHTTPClient(timeout time.Duration) (*http.Client, error) {
	proxyType, _ := settingRepo.GetValueByKey("ProxyType")
	proxyURL, _ := settingRepo.GetValueByKey("ProxyUrl")
	proxyPort, _ := settingRepo.GetValueByKey("ProxyPort")
	proxyUser, _ := settingRepo.GetValueByKey("ProxyUser")
	proxyPassRaw, _ := settingRepo.GetValueByKey("ProxyPasswd")
	proxyPass := proxyPassRaw
	if proxyPassRaw != "" {
		if decrypted, err := encrypt.StringDecrypt(proxyPassRaw); err == nil {
			proxyPass = decrypted
		}
	}
	return upgradeUtil.NewHTTPClient(proxyType, proxyURL, proxyPort, proxyUser, proxyPass, timeout)
}

func (u *UpgradeService) fetchJSON(ctx context.Context, client *http.Client, targetURL string, out interface{}) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "zhi-ops-updater")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("request %s failed with status %d: %s", targetURL, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (u *UpgradeService) fetchText(ctx context.Context, client *http.Client, targetURL string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "zhi-ops-updater")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("request %s failed with status %d", targetURL, resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (u *UpgradeService) downloadToFile(ctx context.Context, client *http.Client, targetURL, dst string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "zhi-ops-updater")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s failed with status %d", targetURL, resp.StatusCode)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	tmp := dst + ".part"
	_ = os.Remove(tmp)
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	success := false
	defer func() {
		_ = f.Close()
		if !success {
			_ = os.Remove(tmp)
		}
	}()
	written, err := io.Copy(f, resp.Body)
	if err != nil {
		return err
	}
	if resp.ContentLength > 0 && written != resp.ContentLength {
		return fmt.Errorf("download incomplete: expected %d bytes, got %d bytes", resp.ContentLength, written)
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := os.Rename(tmp, dst); err != nil {
		return err
	}
	success = true
	return nil
}

func (u *UpgradeService) resolveTargetSha256(ctx context.Context, client *http.Client, release *upgradeUtil.GitHubRelease, version, arch string) (assetName, sha256Hex, downloadURL, updatedAt string) {
	assetName = upgradeUtil.AssetNameFor(version, arch)
	checksumName := upgradeUtil.ChecksumAssetNameFor(version, arch)
	downloadURL = upgradeUtil.ReleaseDownloadURL(global.RepoURL(), version, assetName)
	checksumURL := upgradeUtil.ReleaseDownloadURL(global.RepoURL(), version, checksumName)

	if asset := upgradeUtil.FindAsset(release, assetName); asset != nil {
		if asset.UpdatedAt != "" {
			updatedAt = asset.UpdatedAt
		}
		if digest := upgradeUtil.NormalizeAssetDigest(asset.Digest); digest != "" {
			sha256Hex = digest
		}
		if asset.BrowserDownloadURL != "" && strings.TrimSpace(os.Getenv("ZHIOPS_REPO_URL")) == "" {
			downloadURL = asset.BrowserDownloadURL
		}
	}
	if sha256Hex == "" {
		if chkAsset := upgradeUtil.FindAsset(release, checksumName); chkAsset != nil && chkAsset.BrowserDownloadURL != "" && strings.TrimSpace(os.Getenv("ZHIOPS_REPO_URL")) == "" {
			checksumURL = chkAsset.BrowserDownloadURL
		}
		if content, err := u.fetchText(ctx, client, checksumURL); err == nil {
			if parsed, parseErr := upgradeUtil.ParseChecksumFile(content, assetName); parseErr == nil {
				sha256Hex = parsed
			}
		}
	}
	if updatedAt == "" && release != nil {
		if release.UpdatedAt != "" {
			updatedAt = release.UpdatedAt
		} else {
			updatedAt = release.PublishedAt
		}
	}
	return assetName, sha256Hex, downloadURL, updatedAt
}

func (u *UpgradeService) currentInstallInfo() (currentVersion, currentSha256, deployMode string) {
	currentVersion, _ = settingRepo.GetValueByKey("SystemVersion")
	currentVersion = strings.TrimSpace(currentVersion)
	if meta, err := upgradeUtil.LoadBuildMeta(global.CONF.Base.InstallDir); err == nil && meta != nil {
		currentSha256 = meta.Sha256
		if currentVersion == "" && meta.Version != "" {
			currentVersion = meta.Version
		}
	}
	deployMode = upgradeUtil.DetectDeployMode()
	return currentVersion, currentSha256, deployMode
}

func (u *UpgradeService) SearchUpgrade() (*dto.UpgradeInfo, error) {
	currentVersion, currentSha256, deployMode := u.currentInstallInfo()
	arch, err := common.LoadArch()
	if err != nil {
		return nil, fmt.Errorf("detect system architecture failed: %w", err)
	}
	client, err := u.loadHTTPClient(25 * time.Second)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	rawChannel, _ := settingRepo.GetValueByKey("UpgradeChannel")
	channel := upgradeUtil.NormalizeChannel(rawChannel)

	var release upgradeUtil.GitHubRelease
	apiURL := upgradeUtil.GitHubAPIBaseURL() + "/releases/latest"
	if channel == upgradeUtil.ChannelEdge {
		apiURL = upgradeUtil.GitHubAPIBaseURL() + "/releases/tags/" + upgradeUtil.EdgeTag
	}
	if err := u.fetchJSON(ctx, client, apiURL, &release); err != nil {
		return nil, fmt.Errorf("check latest release (%s channel) failed: %w", channel, err)
	}
	targetTag, err := upgradeUtil.SanitizeTag(release.TagName)
	if err != nil {
		return nil, err
	}

	assetName, targetSha256, _, updatedAt := u.resolveTargetSha256(ctx, client, &release, targetTag, arch)
	hasUpdate, updateType := upgradeUtil.EvaluateUpdate(currentVersion, currentSha256, targetTag, targetSha256)

	info := &dto.UpgradeInfo{
		HasUpdate:        hasUpdate,
		UpdateType:       updateType,
		Channel:          channel,
		CurrentVersion:   currentVersion,
		CurrentSha256:    currentSha256,
		TargetVersion:    targetTag,
		TargetSha256:     targetSha256,
		AssetName:        assetName,
		ReleaseUpdatedAt: updatedAt,
		DeployMode:       deployMode,
		ReleaseNote:      release.Body,
		SourceURL:        global.RepoURL(),
	}
	if hasUpdate {
		info.LatestVersion = targetTag
	}
	return info, nil
}

func (u *UpgradeService) LoadNotes(req dto.Upgrade) (string, error) {
	tag, err := upgradeUtil.SanitizeTag(req.Version)
	if err != nil {
		return "", err
	}
	client, err := u.loadHTTPClient(20 * time.Second)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	var release upgradeUtil.GitHubRelease
	apiURL := fmt.Sprintf("%s/releases/tags/%s", upgradeUtil.GitHubAPIBaseURL(), tag)
	if err := u.fetchJSON(ctx, client, apiURL, &release); err != nil {
		return "", err
	}
	return release.Body, nil
}

func (u *UpgradeService) LoadRelease() ([]dto.ReleasesNotes, error) {
	client, err := u.loadHTTPClient(20 * time.Second)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	var releases []upgradeUtil.GitHubRelease
	apiURL := upgradeUtil.GitHubAPIBaseURL() + "/releases?per_page=10"
	if err := u.fetchJSON(ctx, client, apiURL, &releases); err != nil {
		return nil, err
	}
	items := make([]dto.ReleasesNotes, 0, len(releases))
	for _, r := range releases {
		if r.Draft {
			continue
		}
		newCount, optCount, fixCount := upgradeUtil.ParseReleaseNotesCounts(r.Body)
		createdAt := r.PublishedAt
		if r.UpdatedAt != "" {
			createdAt = r.UpdatedAt
		}
		items = append(items, dto.ReleasesNotes{
			Version:           r.TagName,
			CreatedAt:         createdAt,
			Content:           r.Body,
			Prerelease:        r.Prerelease,
			NewCount:          newCount,
			OptimizationCount: optCount,
			FixCount:          fixCount,
		})
	}
	return items, nil
}

func (u *UpgradeService) isUpgradeInProgress() bool {
	status, err := upgradeUtil.LoadUpgradeStatus(global.CONF.Base.InstallDir)
	if err != nil || status == nil {
		return false
	}
	switch status.State {
	case upgradeUtil.StateDownloading, upgradeUtil.StateStaging, upgradeUtil.StateBackingUp,
		upgradeUtil.StateStopping, upgradeUtil.StateReplacing, upgradeUtil.StateRestarting, upgradeUtil.StateVerifying:
		if status.UpdatedAt != "" {
			if t, parseErr := time.Parse(time.RFC3339, status.UpdatedAt); parseErr == nil {
				if time.Since(t) > 15*time.Minute {
					return false
				}
			}
		}
		return true
	default:
		return false
	}
}

func (u *UpgradeService) Upgrade(req dto.Upgrade) error {
	upgradeActionMu.Lock()
	defer upgradeActionMu.Unlock()

	if u.isUpgradeInProgress() {
		return errors.New("an upgrade task is already in progress")
	}

	tag, err := upgradeUtil.SanitizeTag(req.Version)
	if err != nil {
		return err
	}
	arch, err := common.LoadArch()
	if err != nil {
		return fmt.Errorf("detect system architecture failed: %w", err)
	}
	currentVersion, currentSha256, deployMode := u.currentInstallInfo()
	now := time.Now().Format(time.RFC3339)
	installDir := global.CONF.Base.InstallDir

	failStatus := func(step, msg string, cause error) error {
		errText := ""
		if cause != nil {
			errText = cause.Error()
		}
		_ = upgradeUtil.SaveUpgradeStatus(installDir, upgradeUtil.UpgradeStatus{
			State:         upgradeUtil.StateFailed,
			Step:          step,
			Message:       msg,
			Error:         errText,
			DeployMode:    deployMode,
			OldVersion:    currentVersion,
			OldSha256:     currentSha256,
			TargetVersion: tag,
			StartedAt:     now,
			UpdatedAt:     time.Now().Format(time.RFC3339),
			FinishedAt:    time.Now().Format(time.RFC3339),
		})
		return cause
	}

	_ = upgradeUtil.SaveUpgradeStatus(installDir, upgradeUtil.UpgradeStatus{
		State:         upgradeUtil.StateDownloading,
		Step:          "downloading",
		Message:       fmt.Sprintf("正在下载 %s 安装包...", tag),
		DeployMode:    deployMode,
		OldVersion:    currentVersion,
		OldSha256:     currentSha256,
		TargetVersion: tag,
		TargetSha256:  strings.ToLower(strings.TrimSpace(req.Sha256)),
		StartedAt:     now,
		UpdatedAt:     now,
	})

	client, err := u.loadHTTPClient(5 * time.Minute)
	if err != nil {
		return failStatus("downloading", "初始化 HTTP 客户端失败", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	var release upgradeUtil.GitHubRelease
	apiURL := fmt.Sprintf("%s/releases/tags/%s", upgradeUtil.GitHubAPIBaseURL(), tag)
	_ = u.fetchJSON(ctx, client, apiURL, &release)

	assetName, expectedSha, downloadURL, _ := u.resolveTargetSha256(ctx, client, &release, tag, arch)
	if expectedSha == "" {
		expectedSha = strings.ToLower(strings.TrimSpace(req.Sha256))
	}
	if expectedSha == "" {
		return failStatus("downloading", "缺少 SHA256 校验信息", errors.New("unable to obtain sha256 checksum for target release"))
	}

	stagingDir := upgradeUtil.UpgradeStagingDir(installDir)
	if err := os.MkdirAll(stagingDir, 0755); err != nil {
		return failStatus("downloading", "创建升级暂存目录失败", err)
	}
	packagePath := filepath.Join(stagingDir, assetName)
	if err := u.downloadToFile(ctx, client, downloadURL, packagePath); err != nil {
		return failStatus("downloading", "下载升级包失败", err)
	}

	_ = upgradeUtil.SaveUpgradeStatus(installDir, upgradeUtil.UpgradeStatus{
		State:         upgradeUtil.StateStaging,
		Step:          "verifying_package",
		Message:       "正在校验安装包完整性与架构...",
		DeployMode:    deployMode,
		OldVersion:    currentVersion,
		OldSha256:     currentSha256,
		TargetVersion: tag,
		TargetSha256:  expectedSha,
		StartedAt:     now,
		UpdatedAt:     time.Now().Format(time.RFC3339),
	})

	if _, err := upgradeUtil.VerifyFileSHA256(packagePath, expectedSha); err != nil {
		_ = os.Remove(packagePath)
		return failStatus("verifying_package", "SHA256 校验失败", err)
	}
	if err := upgradeUtil.ValidateArchive(packagePath, arch, deployMode == "all-in-one"); err != nil {
		_ = os.Remove(packagePath)
		return failStatus("verifying_package", "安装包结构或架构校验失败", err)
	}

	args := []string{
		"upgrade",
		"--package", packagePath,
		"--version", tag,
		"--sha256", expectedSha,
		"--yes",
	}
	if err := launchDetachedZhictl(args); err != nil {
		return failStatus("launching", "启动独立升级任务失败", err)
	}
	return nil
}

func (u *UpgradeService) Rollback(req dto.OperateByID) error {
	upgradeActionMu.Lock()
	defer upgradeActionMu.Unlock()

	if u.isUpgradeInProgress() {
		return errors.New("an upgrade or rollback task is already in progress")
	}

	logRecord, err := upgradeLogRepo.Get(repo.WithByID(req.ID))
	if err != nil || logRecord.ID == 0 {
		return buserr.New("ErrRecordNotFound")
	}
	installDir := global.CONF.Base.InstallDir
	resolved, err := upgradeUtil.ResolveBackupDir(installDir, logRecord.BackupFile)
	if err != nil {
		return err
	}
	if _, err := os.Stat(resolved); err != nil {
		return fmt.Errorf("backup directory is unavailable: %w", err)
	}

	currentVersion, currentSha256, deployMode := u.currentInstallInfo()
	now := time.Now().Format(time.RFC3339)
	_ = upgradeUtil.SaveUpgradeStatus(installDir, upgradeUtil.UpgradeStatus{
		State:         upgradeUtil.StateBackingUp,
		Step:          "rollback",
		Message:       fmt.Sprintf("正在回滚至备份 %s...", filepath.Base(resolved)),
		DeployMode:    deployMode,
		OldVersion:    currentVersion,
		OldSha256:     currentSha256,
		TargetVersion: logRecord.OldVersion,
		BackupDir:     resolved,
		StartedAt:     now,
		UpdatedAt:     now,
	})

	args := []string{
		"upgrade",
		"--rollback", resolved,
		"--yes",
	}
	if err := launchDetachedZhictl(args); err != nil {
		_ = upgradeUtil.SaveUpgradeStatus(installDir, upgradeUtil.UpgradeStatus{
			State:         upgradeUtil.StateFailed,
			Step:          "rollback",
			Message:       "启动回滚任务失败",
			Error:         err.Error(),
			DeployMode:    deployMode,
			OldVersion:    currentVersion,
			TargetVersion: logRecord.OldVersion,
			BackupDir:     resolved,
			StartedAt:     now,
			UpdatedAt:     time.Now().Format(time.RFC3339),
			FinishedAt:    time.Now().Format(time.RFC3339),
		})
		return err
	}
	return nil
}

func (u *UpgradeService) GetUpgradeStatus() (*dto.UpgradeStatusResp, error) {
	installDir := global.CONF.Base.InstallDir
	status, err := upgradeUtil.LoadUpgradeStatus(installDir)
	if err != nil {
		return nil, err
	}
	logs, _ := upgradeLogRepo.List()
	items := make([]dto.UpgradeLogItem, 0, len(logs))
	for i := len(logs) - 1; i >= 0 && len(items) < 20; i-- {
		item := logs[i]
		canRollback := false
		if resolved, resolveErr := upgradeUtil.ResolveBackupDir(installDir, item.BackupFile); resolveErr == nil {
			if st, statErr := os.Stat(resolved); statErr == nil && st.IsDir() {
				canRollback = true
			}
		}
		items = append(items, dto.UpgradeLogItem{
			ID:          item.ID,
			OldVersion:  item.OldVersion,
			NewVersion:  item.NewVersion,
			BackupFile:  item.BackupFile,
			CanRollback: canRollback,
			CreatedAt:   item.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return &dto.UpgradeStatusResp{
		State:         status.State,
		Step:          status.Step,
		Message:       status.Message,
		Error:         status.Error,
		DeployMode:    status.DeployMode,
		OldVersion:    status.OldVersion,
		OldSha256:     status.OldSha256,
		TargetVersion: status.TargetVersion,
		TargetSha256:  status.TargetSha256,
		BackupDir:     status.BackupDir,
		StartedAt:     status.StartedAt,
		UpdatedAt:     status.UpdatedAt,
		FinishedAt:    status.FinishedAt,
		Logs:          items,
	}, nil
}

func launchDetachedZhictl(args []string) error {
	zhictlPath := "/usr/local/bin/zhictl"
	if _, err := os.Stat(zhictlPath); err != nil {
		if found, lookErr := exec.LookPath("zhictl"); lookErr == nil {
			zhictlPath = found
		} else {
			return fmt.Errorf("zhictl executable not found: %w", err)
		}
	}

	if systemdRun, err := exec.LookPath("systemd-run"); err == nil {
		if _, statErr := os.Stat("/run/systemd/system"); statErr == nil {
			unit := fmt.Sprintf("zhiops-upgrade-%d", time.Now().Unix())
			runArgs := append([]string{"--unit=" + unit, "--collect", "--quiet", zhictlPath}, args...)
			cmd := exec.Command(systemdRun, runArgs...)
			if out, runErr := cmd.CombinedOutput(); runErr != nil {
				return fmt.Errorf("systemd-run launch failed: %s: %w", strings.TrimSpace(string(out)), runErr)
			}
			return nil
		}
	}

	logPath := path.Join(global.CONF.Base.InstallDir, "zhiops", "upgrade", "upgrade.log")
	_ = os.MkdirAll(filepath.Dir(logPath), 0755)
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	defer logFile.Close()

	var cmd *exec.Cmd
	if setsidPath, lookErr := exec.LookPath("setsid"); lookErr == nil {
		allArgs := append([]string{zhictlPath}, args...)
		cmd = exec.Command(setsidPath, allArgs...)
	} else {
		cmd = exec.Command(zhictlPath, args...)
	}
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	if devNull, err := os.Open(os.DevNull); err == nil {
		cmd.Stdin = devNull
		defer devNull.Close()
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func dropBackupCopies() {
	backupCopies, _ := settingRepo.GetValueByKey("UpgradeBackupCopies")
	if err := upgradeUtil.DropBackupCopies(global.CONF.Base.InstallDir, backupCopies); err != nil {
		global.LOG.Errorf("read upgrade dir failed, err: %v", err)
	}
}
