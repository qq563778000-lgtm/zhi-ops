package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/qq563778000-lgtm/zhi-ops/agent/app/dto"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/repo"
	"github.com/qq563778000-lgtm/zhi-ops/agent/global"
	"github.com/qq563778000-lgtm/zhi-ops/agent/utils/agentupgrade"
	"github.com/qq563778000-lgtm/zhi-ops/agent/utils/common"
)

const (
	maxAgentUploadBytes = 512 << 20 // 512 MiB
	maxExecOutputBytes  = 128 << 10 // 128 KiB per stream
)

var agentUpgradeActionMu sync.Mutex

type NodeOpsService struct{}

type INodeOpsService interface {
	GetUpgradeStatus() (*dto.AgentUpgradeStatusResp, error)
	TriggerDirectUpgrade(req dto.AgentDirectUpgradeReq) error
	UploadAndUpgrade(body io.Reader, version, expectedSha256, filename string) error
	RollbackUpgrade(req dto.AgentRollbackReq) error
	ExecCommand(req dto.AgentNodeExecReq) (*dto.AgentNodeExecRes, error)
}

func NewINodeOpsService() INodeOpsService {
	return &NodeOpsService{}
}

func resolveAgentInstallDir() string {
	if d := strings.TrimSpace(global.CONF.Base.InstallDir); d != "" {
		return d
	}
	if d := strings.TrimSpace(global.Dir.BaseDir); d != "" {
		return filepath.Dir(filepath.Clean(d))
	}
	return "/opt"
}

func currentAgentVersionAndSha(installDir string) (string, string) {
	ver := strings.TrimSpace(common.LoadParamsWithoutPanic("ORIGINAL_VERSION"))
	if ver == "" {
		if val, err := repo.NewISettingRepo().GetValueByKey("SystemVersion"); err == nil && strings.TrimSpace(val) != "" {
			ver = strings.TrimSpace(val)
		}
	}
	sha := ""
	if meta, err := agentupgrade.LoadBuildMeta(installDir); err == nil && meta != nil {
		sha = meta.Sha256
		if meta.Version != "" {
			ver = meta.Version
		}
	}
	return ver, sha
}

func isAgentUpgradeActive(installDir string) bool {
	st, err := agentupgrade.LoadUpgradeStatus(installDir)
	if err != nil || st == nil {
		return false
	}
	switch st.State {
	case agentupgrade.StateDownloading, agentupgrade.StateStaging, agentupgrade.StateBackingUp,
		agentupgrade.StateStopping, agentupgrade.StateReplacing, agentupgrade.StateRestarting, agentupgrade.StateVerifying:
		if st.UpdatedAt != "" {
			if t, parseErr := time.Parse(time.RFC3339, st.UpdatedAt); parseErr == nil {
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

func (s *NodeOpsService) GetUpgradeStatus() (*dto.AgentUpgradeStatusResp, error) {
	installDir := resolveAgentInstallDir()
	st, err := agentupgrade.LoadUpgradeStatus(installDir)
	if err != nil {
		return nil, err
	}
	ver, sha := currentAgentVersionAndSha(installDir)
	deployMode := st.DeployMode
	if deployMode == "" {
		deployMode = agentupgrade.DetectDeployMode()
	}
	return &dto.AgentUpgradeStatusResp{
		DeployMode:    deployMode,
		Arch:          runtime.GOARCH,
		Version:       ver,
		Sha256:        sha,
		State:         st.State,
		Step:          st.Step,
		Message:       st.Message,
		Error:         st.Error,
		OldVersion:    st.OldVersion,
		TargetVersion: st.TargetVersion,
		TargetSha256:  st.TargetSha256,
		BackupDir:     st.BackupDir,
		StartedAt:     st.StartedAt,
		UpdatedAt:     st.UpdatedAt,
		FinishedAt:    st.FinishedAt,
		Backups:       agentupgrade.ListBackups(installDir),
	}, nil
}

func (s *NodeOpsService) TriggerDirectUpgrade(req dto.AgentDirectUpgradeReq) error {
	agentUpgradeActionMu.Lock()
	defer agentUpgradeActionMu.Unlock()

	installDir := resolveAgentInstallDir()
	if isAgentUpgradeActive(installDir) {
		return errors.New("an upgrade task is already in progress on this node")
	}

	channel := agentupgrade.NormalizeChannel(req.Channel)
	args := []string{"upgrade", "--channel", channel, "--yes"}

	targetTag := strings.TrimSpace(req.Version)
	if targetTag != "" {
		cleanTag, err := agentupgrade.SanitizeTag(targetTag)
		if err != nil {
			return err
		}
		targetTag = cleanTag
		args = append(args, "--version", cleanTag)
	}
	if sha := strings.ToLower(strings.TrimSpace(req.Sha256)); sha != "" {
		if !agentupgrade.IsValidSHA256(sha) {
			return fmt.Errorf("invalid sha256 checksum: %q", req.Sha256)
		}
		args = append(args, "--sha256", sha)
	}
	if repoURL := strings.TrimSpace(req.RepoURL); repoURL != "" {
		args = append(args, "--repo-url", repoURL)
	}
	if apiURL := strings.TrimSpace(req.APIURL); apiURL != "" {
		args = append(args, "--api-url", apiURL)
	}

	curVer, curSha := currentAgentVersionAndSha(installDir)
	deployMode := agentupgrade.DetectDeployMode()
	now := time.Now().Format(time.RFC3339)

	_ = agentupgrade.SaveUpgradeStatus(installDir, agentupgrade.UpgradeStatus{
		State:         agentupgrade.StateDownloading,
		Step:          "downloading",
		Message:       fmt.Sprintf("已接收主控直连升级指令（通道 %s）...", channel),
		DeployMode:    deployMode,
		OldVersion:    curVer,
		OldSha256:     curSha,
		TargetVersion: targetTag,
		TargetSha256:  strings.ToLower(strings.TrimSpace(req.Sha256)),
		StartedAt:     now,
		UpdatedAt:     now,
	})

	if err := launchDetachedAgentZhictl(installDir, args); err != nil {
		_ = agentupgrade.SaveUpgradeStatus(installDir, agentupgrade.UpgradeStatus{
			State:         agentupgrade.StateFailed,
			Step:          "launching",
			Message:       "启动独立升级任务失败",
			Error:         err.Error(),
			DeployMode:    deployMode,
			OldVersion:    curVer,
			TargetVersion: targetTag,
			StartedAt:     now,
			UpdatedAt:     time.Now().Format(time.RFC3339),
			FinishedAt:    time.Now().Format(time.RFC3339),
		})
		return err
	}
	return nil
}

func (s *NodeOpsService) UploadAndUpgrade(body io.Reader, version, expectedSha256, filename string) error {
	agentUpgradeActionMu.Lock()
	defer agentUpgradeActionMu.Unlock()

	installDir := resolveAgentInstallDir()
	if isAgentUpgradeActive(installDir) {
		return errors.New("an upgrade task is already in progress on this node")
	}

	tag, err := agentupgrade.SanitizeTag(version)
	if err != nil {
		return err
	}
	expectedSha := strings.ToLower(strings.TrimSpace(expectedSha256))
	if !agentupgrade.IsValidSHA256(expectedSha) {
		return fmt.Errorf("valid sha256 header is required")
	}

	safeName := filepath.Base(strings.TrimSpace(filename))
	if safeName == "" || safeName == "." || safeName == "/" {
		safeName = fmt.Sprintf("zhiops-%s-linux-%s.tar.gz", tag, runtime.GOARCH)
	}
	stagingPath := filepath.Join(agentupgrade.UpgradeStagingDir(installDir), safeName)

	curVer, curSha := currentAgentVersionAndSha(installDir)
	deployMode := agentupgrade.DetectDeployMode()
	now := time.Now().Format(time.RFC3339)

	fail := func(step, msg string, cause error) error {
		_ = os.Remove(stagingPath)
		_ = agentupgrade.SaveUpgradeStatus(installDir, agentupgrade.UpgradeStatus{
			State:         agentupgrade.StateFailed,
			Step:          step,
			Message:       msg,
			Error:         cause.Error(),
			DeployMode:    deployMode,
			OldVersion:    curVer,
			OldSha256:     curSha,
			TargetVersion: tag,
			TargetSha256:  expectedSha,
			StartedAt:     now,
			UpdatedAt:     time.Now().Format(time.RFC3339),
			FinishedAt:    time.Now().Format(time.RFC3339),
		})
		return cause
	}

	_ = agentupgrade.SaveUpgradeStatus(installDir, agentupgrade.UpgradeStatus{
		State:         agentupgrade.StateStaging,
		Step:          "receiving_package",
		Message:       fmt.Sprintf("正在接收主控推送的安装包 %s...", safeName),
		DeployMode:    deployMode,
		OldVersion:    curVer,
		OldSha256:     curSha,
		TargetVersion: tag,
		TargetSha256:  expectedSha,
		StartedAt:     now,
		UpdatedAt:     now,
	})

	if _, _, err := agentupgrade.WriteAndVerifyStream(stagingPath, body, expectedSha, maxAgentUploadBytes); err != nil {
		return fail("receiving_package", "接收安装包或校验 SHA256 失败", err)
	}
	if err := agentupgrade.ValidateArchive(stagingPath, runtime.GOARCH, deployMode == "all-in-one"); err != nil {
		return fail("verifying_package", "安装包结构或架构校验失败", err)
	}

	args := []string{
		"upgrade",
		"--package", stagingPath,
		"--version", tag,
		"--sha256", expectedSha,
		"--yes",
	}
	if err := launchDetachedAgentZhictl(installDir, args); err != nil {
		return fail("launching", "启动独立升级任务失败", err)
	}
	return nil
}

func (s *NodeOpsService) RollbackUpgrade(req dto.AgentRollbackReq) error {
	agentUpgradeActionMu.Lock()
	defer agentUpgradeActionMu.Unlock()

	installDir := resolveAgentInstallDir()
	if isAgentUpgradeActive(installDir) {
		return errors.New("an upgrade or rollback task is already in progress on this node")
	}

	targetDir := strings.TrimSpace(req.BackupDir)
	if targetDir == "" {
		backups := agentupgrade.ListBackups(installDir)
		if len(backups) == 0 {
			return errors.New("no available upgrade backup found on this node")
		}
		targetDir = backups[0].Path
	}
	resolved, err := agentupgrade.ResolveBackupDir(installDir, targetDir)
	if err != nil {
		return err
	}
	if st, statErr := os.Stat(resolved); statErr != nil || !st.IsDir() {
		return fmt.Errorf("backup directory unavailable: %s", resolved)
	}

	curVer, curSha := currentAgentVersionAndSha(installDir)
	deployMode := agentupgrade.DetectDeployMode()
	now := time.Now().Format(time.RFC3339)

	_ = agentupgrade.SaveUpgradeStatus(installDir, agentupgrade.UpgradeStatus{
		State:         agentupgrade.StateBackingUp,
		Step:          "rollback",
		Message:       fmt.Sprintf("正在回滚至备份 %s...", filepath.Base(resolved)),
		DeployMode:    deployMode,
		OldVersion:    curVer,
		OldSha256:     curSha,
		BackupDir:     resolved,
		StartedAt:     now,
		UpdatedAt:     now,
	})

	args := []string{"upgrade", "--rollback", resolved, "--yes"}
	if err := launchDetachedAgentZhictl(installDir, args); err != nil {
		_ = agentupgrade.SaveUpgradeStatus(installDir, agentupgrade.UpgradeStatus{
			State:      agentupgrade.StateFailed,
			Step:       "rollback",
			Message:    "启动回滚任务失败",
			Error:      err.Error(),
			DeployMode: deployMode,
			OldVersion: curVer,
			BackupDir:  resolved,
			StartedAt:  now,
			UpdatedAt:  time.Now().Format(time.RFC3339),
			FinishedAt: time.Now().Format(time.RFC3339),
		})
		return err
	}
	return nil
}

func launchDetachedAgentZhictl(installDir string, args []string) error {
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
			unit := fmt.Sprintf("zhiops-agent-upgrade-%d", time.Now().UnixNano())
			runArgs := append([]string{"--unit=" + unit, "--collect", "--quiet", zhictlPath}, args...)
			cmd := exec.Command(systemdRun, runArgs...)
			if out, runErr := cmd.CombinedOutput(); runErr != nil {
				return fmt.Errorf("systemd-run launch failed: %s: %w", strings.TrimSpace(string(out)), runErr)
			}
			return nil
		}
	}

	logPath := path.Join(installDir, "zhiops", "upgrade", "upgrade.log")
	_ = os.MkdirAll(filepath.Dir(logPath), 0755)
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	defer logFile.Close()

	var cmd *exec.Cmd
	if setsidPath, lookErr := exec.LookPath("setsid"); lookErr == nil {
		cmd = exec.Command(setsidPath, append([]string{zhictlPath}, args...)...)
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

type boundedBuffer struct {
	mu        sync.Mutex
	buf       bytes.Buffer
	limit     int
	truncated bool
}

func (b *boundedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.limit <= 0 {
		return b.buf.Write(p)
	}
	rem := b.limit - b.buf.Len()
	if rem <= 0 {
		b.truncated = true
		return len(p), nil
	}
	if len(p) > rem {
		_, _ = b.buf.Write(p[:rem])
		b.truncated = true
		return len(p), nil
	}
	return b.buf.Write(p)
}

func (s *NodeOpsService) ExecCommand(req dto.AgentNodeExecReq) (*dto.AgentNodeExecRes, error) {
	command := strings.TrimSpace(req.Command)
	if command == "" {
		return nil, errors.New("command cannot be empty")
	}
	timeoutSec := req.TimeoutSec
	if timeoutSec <= 0 {
		timeoutSec = 60
	} else if timeoutSec > 300 {
		timeoutSec = 300
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSec)*time.Second)
	defer cancel()

	shellBin := "bash"
	if _, err := exec.LookPath("bash"); err != nil {
		shellBin = "sh"
	}
	cmd := exec.Command(shellBin, "-c", command)
	if workDir := strings.TrimSpace(req.WorkDir); workDir != "" {
		if st, err := os.Stat(workDir); err != nil || !st.IsDir() {
			return nil, fmt.Errorf("invalid workDir: %s", workDir)
		}
		cmd.Dir = workDir
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	stdoutBuf := &boundedBuffer{limit: maxExecOutputBytes}
	stderrBuf := &boundedBuffer{limit: maxExecOutputBytes}
	cmd.Stdout = stdoutBuf
	cmd.Stderr = stderrBuf

	start := time.Now()
	if err := cmd.Start(); err != nil {
		return nil, err
	}

	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()

	var runErr error
	timedOut := false
	select {
	case runErr = <-done:
	case <-ctx.Done():
		timedOut = true
		if cmd.Process != nil {
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
		runErr = <-done
	}

	durationMs := time.Since(start).Milliseconds()
	exitCode := 0
	if timedOut {
		exitCode = 124
	} else if runErr != nil {
		var exitErr *exec.ExitError
		if errors.As(runErr, &exitErr) {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = 1
		}
	}

	return &dto.AgentNodeExecRes{
		ExitCode:   exitCode,
		Stdout:     stdoutBuf.buf.String(),
		Stderr:     stderrBuf.buf.String(),
		DurationMs: durationMs,
		TimedOut:   timedOut,
		Truncated:  stdoutBuf.truncated || stderrBuf.truncated,
	}, nil
}
