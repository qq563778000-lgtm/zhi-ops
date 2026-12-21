package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/qq563778000-lgtm/zhi-ops/agent/app/dto/request"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/dto/response"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/model"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/repo"
	"github.com/qq563778000-lgtm/zhi-ops/agent/constant"
	"github.com/qq563778000-lgtm/zhi-ops/agent/global"
	"github.com/qq563778000-lgtm/zhi-ops/agent/utils/controller"
	"gorm.io/gorm"
)

type JavaAppService struct{}

type IJavaAppService interface {
	Page(req request.JavaAppSearch) (int64, []response.JavaAppInfo, error)
	ListAll() ([]response.JavaAppInfo, error)
	Get(id uint) (*response.JavaAppInfo, error)
	Create(req request.JavaAppCreate) (*response.JavaAppInfo, error)
	Update(req request.JavaAppUpdate) (*response.JavaAppInfo, error)
	Delete(req request.JavaAppDeleteReq) error
	Operate(req request.JavaAppOperateReq) error
	BatchOperate(req request.JavaAppBatchOperateReq) error
	HealthCheck(id uint) (*response.JavaAppHealthCheckRes, error)
	SwitchMode(req request.JavaAppSwitchModeReq) error
	Upgrade(req request.JavaAppUpgradeReq) error
	ListBackups(id uint) ([]response.JavaAppBackupInfo, error)
	Rollback(req request.JavaAppRollbackReq) error
	DeleteBackup(req request.JavaAppDeleteBackupReq) error
	Logs(req request.JavaAppLogReq) (*response.JavaAppLogRes, error)
	Preview(id uint) (*response.JavaAppScriptPreview, error)
	Scan() ([]response.JavaAppScanItem, error)
	Adopt(req request.JavaAppAdoptReq) (*response.JavaAppInfo, error)
	GetPipelineConfig(appID uint) (*response.JavaAppPipelineInfo, error)
	SavePipelineConfig(req request.JavaAppPipelineSaveReq) (*response.JavaAppPipelineInfo, error)
	RotatePipelineToken(appID uint) (*response.JavaAppPipelineInfo, error)
	TriggerPipeline(req request.JavaAppPipelineTriggerReq) error
}

func NewIJavaAppService() IJavaAppService {
	return &JavaAppService{}
}

var javaAppNameRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}$`)

func withJavaAppJdkID(jdkID uint) repo.DBOption {
	return func(g *gorm.DB) *gorm.DB {
		return g.Where("jdk_id = ?", jdkID)
	}
}

func withJavaAppDeployMode(mode string) repo.DBOption {
	return func(g *gorm.DB) *gorm.DB {
		if strings.TrimSpace(mode) == "" {
			return g
		}
		return g.Where("deploy_mode = ?", mode)
	}
}

func defaultJavaAppWorkDir(name string) string {
	base := "/opt/zhiops/java"
	if strings.TrimSpace(global.Dir.BaseDir) != "" {
		base = filepath.Join(global.Dir.BaseDir, "java")
	}
	return filepath.Join(base, name)
}

func defaultJavaServiceName(name string) string {
	return "zhiops-java-" + name + ".service"
}

func normalizeServiceName(name, custom string) string {
	s := strings.TrimSpace(custom)
	if s == "" {
		return defaultJavaServiceName(name)
	}
	if !strings.HasSuffix(s, ".service") {
		s += ".service"
	}
	return s
}

func (s *JavaAppService) Page(req request.JavaAppSearch) (int64, []response.JavaAppInfo, error) {
	var opts []repo.DBOption
	if strings.TrimSpace(req.Name) != "" {
		opts = append(opts, repo.WithByLikeName(strings.TrimSpace(req.Name)))
	}
	if strings.TrimSpace(req.DeployMode) != "" {
		opts = append(opts, withJavaAppDeployMode(strings.TrimSpace(req.DeployMode)))
	}
	if strings.TrimSpace(req.Status) != "" {
		opts = append(opts, repo.WithByStatus(strings.TrimSpace(req.Status)))
	}
	total, items, err := javaAppRepo.Page(req.Page, req.PageSize, opts...)
	if err != nil {
		return 0, nil, err
	}
	res := make([]response.JavaAppInfo, 0, len(items))
	for i := range items {
		res = append(res, s.enrichJavaAppInfo(&items[i]))
	}
	return total, res, nil
}

func (s *JavaAppService) ListAll() ([]response.JavaAppInfo, error) {
	items, err := javaAppRepo.List()
	if err != nil {
		return nil, err
	}
	res := make([]response.JavaAppInfo, 0, len(items))
	for i := range items {
		res = append(res, s.enrichJavaAppInfo(&items[i]))
	}
	return res, nil
}

func (s *JavaAppService) Get(id uint) (*response.JavaAppInfo, error) {
	item, err := javaAppRepo.GetFirst(repo.WithByID(id))
	if err != nil {
		return nil, fmt.Errorf("Java application not found")
	}
	info := s.enrichJavaAppInfo(item)
	return &info, nil
}

func (s *JavaAppService) Create(req request.JavaAppCreate) (*response.JavaAppInfo, error) {
	name := strings.TrimSpace(req.Name)
	if !javaAppNameRe.MatchString(name) {
		return nil, fmt.Errorf("invalid application name %q: only letters, digits, ., _, - are allowed", name)
	}
	if exist, _ := javaAppRepo.GetFirst(repo.WithByName(name)); exist != nil {
		return nil, fmt.Errorf("Java application %q already exists", name)
	}

	workDir := strings.TrimSpace(req.WorkDir)
	if workDir == "" {
		workDir = defaultJavaAppWorkDir(name)
	}
	workDir = filepath.Clean(workDir)

	if req.Port < 0 || req.Port > 65535 {
		return nil, fmt.Errorf("invalid port %d", req.Port)
	}

	if req.AppType != constant.JavaAppTypeCustom && strings.TrimSpace(req.PackagePath) == "" {
		return nil, fmt.Errorf("packagePath is required for %s deployments", req.AppType)
	}
	if req.AppType == constant.JavaAppTypeCustom && strings.TrimSpace(req.CustomCmd) == "" {
		return nil, fmt.Errorf("customCmd is required for custom deployments")
	}

	if _, _, _, err := resolveAppJavaBinary(req.JdkID, req.CustomJavaHome); err != nil {
		return nil, err
	}

	envJSON, err := marshalEnvList(req.EnvVars)
	if err != nil {
		return nil, err
	}

	maxBackups := req.MaxBackups
	if maxBackups <= 0 {
		maxBackups = 5
	}
	logPath := strings.TrimSpace(req.LogPath)
	if logPath == "" {
		logPath = filepath.Join(workDir, "logs", "app.log")
	}
	runUser := strings.TrimSpace(req.RunUser)
	if runUser == "" {
		runUser = "root"
	}
	version := strings.TrimSpace(req.Version)
	if version == "" {
		version = "1.0.0"
	}
	displayName := strings.TrimSpace(req.DisplayName)
	if displayName == "" {
		displayName = name
	}

	app := &model.JavaApp{
		Name:           name,
		DisplayName:    displayName,
		DeployMode:     req.DeployMode,
		AppType:        req.AppType,
		JdkID:          req.JdkID,
		CustomJavaHome: normalizeJdkHomePath(req.CustomJavaHome),
		WorkDir:        workDir,
		PackagePath:    strings.TrimSpace(req.PackagePath),
		CurrentRelease: version,
		Version:        version,
		CustomCmd:      strings.TrimSpace(req.CustomCmd),
		Port:           req.Port,
		JvmOpts:        strings.TrimSpace(req.JvmOpts),
		ProgramArgs:    strings.TrimSpace(req.ProgramArgs),
		EnvVars:        envJSON,
		RunUser:        runUser,
		AutoStart:      req.AutoStart,
		HealthCheckURL: strings.TrimSpace(req.HealthCheckURL),
		LogPath:        filepath.Clean(logPath),
		ServiceName:    normalizeServiceName(name, req.ServiceName),
		MaxBackups:     maxBackups,
		Status:         constant.StatusStopped,
		Remark:         strings.TrimSpace(req.Remark),
	}

	if err := syncJavaAppArtifacts(app); err != nil {
		return nil, err
	}

	ctx := context.Background()
	if err := javaAppRepo.Create(ctx, app); err != nil {
		return nil, err
	}

	if app.DeployMode == constant.JavaDeployModeService && app.AutoStart {
		_ = controller.Handle("enable", app.ServiceName)
	}
	if req.StartNow {
		if err := s.Operate(request.JavaAppOperateReq{ID: app.ID, Operate: "start"}); err != nil {
			app.Status = constant.StatusError
			app.Message = err.Error()
			_ = javaAppRepo.Save(ctx, app)
		}
	}
	info := s.enrichJavaAppInfo(app)
	return &info, nil
}

func (s *JavaAppService) Update(req request.JavaAppUpdate) (*response.JavaAppInfo, error) {
	app, err := javaAppRepo.GetFirst(repo.WithByID(req.ID))
	if err != nil {
		return nil, fmt.Errorf("Java application not found")
	}
	if req.Port < 0 || req.Port > 65535 {
		return nil, fmt.Errorf("invalid port %d", req.Port)
	}
	if req.AppType != constant.JavaAppTypeCustom && strings.TrimSpace(req.PackagePath) == "" {
		return nil, fmt.Errorf("packagePath is required for %s deployments", req.AppType)
	}
	if req.AppType == constant.JavaAppTypeCustom && strings.TrimSpace(req.CustomCmd) == "" {
		return nil, fmt.Errorf("customCmd is required for custom deployments")
	}
	if _, _, _, err := resolveAppJavaBinary(req.JdkID, req.CustomJavaHome); err != nil {
		return nil, err
	}
	envJSON, err := marshalEnvList(req.EnvVars)
	if err != nil {
		return nil, err
	}

	prevMode := app.DeployMode
	prevServiceName := app.ServiceName
	prevExternal := isExternalJavaUnit(prevServiceName, app.UnitPath)

	app.DisplayName = strings.TrimSpace(req.DisplayName)
	if app.DisplayName == "" {
		app.DisplayName = app.Name
	}
	app.DeployMode = req.DeployMode
	app.AppType = req.AppType
	app.JdkID = req.JdkID
	app.CustomJavaHome = normalizeJdkHomePath(req.CustomJavaHome)
	app.WorkDir = filepath.Clean(strings.TrimSpace(req.WorkDir))
	app.PackagePath = strings.TrimSpace(req.PackagePath)
	if strings.TrimSpace(req.Version) != "" {
		app.Version = strings.TrimSpace(req.Version)
	}
	app.CustomCmd = strings.TrimSpace(req.CustomCmd)
	app.Port = req.Port
	app.JvmOpts = strings.TrimSpace(req.JvmOpts)
	app.ProgramArgs = strings.TrimSpace(req.ProgramArgs)
	app.EnvVars = envJSON
	if strings.TrimSpace(req.RunUser) != "" {
		app.RunUser = strings.TrimSpace(req.RunUser)
	}
	app.AutoStart = req.AutoStart
	app.HealthCheckURL = strings.TrimSpace(req.HealthCheckURL)
	if strings.TrimSpace(req.LogPath) != "" {
		app.LogPath = filepath.Clean(strings.TrimSpace(req.LogPath))
	}
	if req.PidFile != "" || app.PidFile != "" {
		app.PidFile = strings.TrimSpace(req.PidFile)
	}
	if req.PreserveScripts != nil {
		app.PreserveScripts = *req.PreserveScripts
	}
	app.ServiceName = normalizeServiceName(app.Name, req.ServiceName)
	if req.MaxBackups > 0 {
		app.MaxBackups = req.MaxBackups
	}
	app.Remark = strings.TrimSpace(req.Remark)

	if prevMode == constant.JavaDeployModeService && !prevExternal && (app.DeployMode != constant.JavaDeployModeService || prevServiceName != app.ServiceName) {
		_ = removeSystemdUnit(prevServiceName)
	}

	if err := syncJavaAppArtifacts(app); err != nil {
		return nil, err
	}
	ctx := context.Background()
	if err := javaAppRepo.Save(ctx, app); err != nil {
		return nil, err
	}
	if app.DeployMode == constant.JavaDeployModeService && !app.PreserveScripts {
		if app.AutoStart {
			_ = controller.Handle("enable", app.ServiceName)
		} else {
			_ = controller.Handle("disable", app.ServiceName)
		}
	}
	if req.RestartAfter {
		if err := s.Operate(request.JavaAppOperateReq{ID: app.ID, Operate: "restart"}); err != nil {
			return nil, err
		}
	}
	info := s.enrichJavaAppInfo(app)
	return &info, nil
}

func (s *JavaAppService) Scan() ([]response.JavaAppScanItem, error) {
	existing, err := javaAppRepo.List()
	if err != nil {
		existing = nil
	}
	return scanHostJavaApps(existing), nil
}

func (s *JavaAppService) Adopt(req request.JavaAppAdoptReq) (*response.JavaAppInfo, error) {
	name := strings.TrimSpace(req.Name)
	if !javaAppNameRe.MatchString(name) {
		return nil, fmt.Errorf("invalid application name %q: only letters, digits, ., _, - are allowed", name)
	}
	if exist, _ := javaAppRepo.GetFirst(repo.WithByName(name)); exist != nil {
		return nil, fmt.Errorf("Java application %q already exists", name)
	}
	if req.Port < 0 || req.Port > 65535 {
		return nil, fmt.Errorf("invalid port %d", req.Port)
	}
	workDir := filepath.Clean(strings.TrimSpace(req.WorkDir))
	if workDir == "" || workDir == "." {
		return nil, fmt.Errorf("workDir is required")
	}
	if req.AppType != constant.JavaAppTypeCustom && strings.TrimSpace(req.PackagePath) == "" && strings.TrimSpace(req.CustomCmd) == "" {
		return nil, fmt.Errorf("packagePath or customCmd is required")
	}

	jdkID := req.JdkID
	customJavaHome := normalizeJdkHomePath(req.CustomJavaHome)
	if jdkID == 0 && customJavaHome != "" {
		if envItem, err := javaEnvRepo.GetFirst(withJdkPath(customJavaHome)); err == nil && envItem != nil {
			jdkID = envItem.ID
			customJavaHome = ""
		}
	}
	if !req.PreserveScripts {
		if _, _, _, err := resolveAppJavaBinary(jdkID, customJavaHome); err != nil {
			return nil, err
		}
	}

	envJSON, err := marshalEnvList(req.EnvVars)
	if err != nil {
		return nil, err
	}
	maxBackups := req.MaxBackups
	if maxBackups <= 0 {
		maxBackups = 5
	}
	runUser := strings.TrimSpace(req.RunUser)
	if runUser == "" {
		runUser = "root"
	}
	version := strings.TrimSpace(req.Version)
	if version == "" {
		version = "adopted"
	}
	displayName := strings.TrimSpace(req.DisplayName)
	if displayName == "" {
		displayName = name
	}
	logPath := strings.TrimSpace(req.LogPath)
	if logPath != "" {
		logPath = filepath.Clean(logPath)
	} else if !req.PreserveScripts {
		logPath = filepath.Join(workDir, "logs", "app.log")
	}
	serviceName := strings.TrimSpace(req.ServiceName)
	if req.DeployMode == constant.JavaDeployModeService || serviceName != "" {
		serviceName = normalizeServiceName(name, serviceName)
	}
	unitPath := strings.TrimSpace(req.UnitPath)
	if unitPath == "" && req.DeployMode == constant.JavaDeployModeService && serviceName != "" {
		for _, dir := range []string{"/etc/systemd/system", "/lib/systemd/system", "/usr/lib/systemd/system"} {
			candidate := filepath.Join(dir, serviceName)
			if fileExistsNonDir(candidate) {
				unitPath = candidate
				break
			}
		}
	}

	app := &model.JavaApp{
		Name:            name,
		DisplayName:     displayName,
		DeployMode:      req.DeployMode,
		AppType:         req.AppType,
		JdkID:           jdkID,
		CustomJavaHome:  customJavaHome,
		WorkDir:         workDir,
		PackagePath:     strings.TrimSpace(req.PackagePath),
		CurrentRelease:  version,
		Version:         version,
		CustomCmd:       strings.TrimSpace(req.CustomCmd),
		Port:            req.Port,
		JvmOpts:         strings.TrimSpace(req.JvmOpts),
		ProgramArgs:     strings.TrimSpace(req.ProgramArgs),
		EnvVars:         envJSON,
		RunUser:         runUser,
		AutoStart:       req.AutoStart,
		HealthCheckURL:  strings.TrimSpace(req.HealthCheckURL),
		LogPath:         logPath,
		ServiceName:     serviceName,
		MaxBackups:      maxBackups,
		Adopted:         true,
		PreserveScripts: req.PreserveScripts,
		PidFile:         strings.TrimSpace(req.PidFile),
		UnitPath:        unitPath,
		Status:          constant.StatusStopped,
		Remark:          strings.TrimSpace(req.Remark),
	}

	if !app.PreserveScripts {
		if err := syncJavaAppArtifacts(app); err != nil {
			return nil, err
		}
	}

	ctx := context.Background()
	if err := javaAppRepo.Create(ctx, app); err != nil {
		return nil, err
	}

	info := s.enrichJavaAppInfo(app)
	if info.Status != app.Status {
		app.Status = info.Status
		_ = javaAppRepo.Save(ctx, app)
	}
	return &info, nil
}

func (s *JavaAppService) Delete(req request.JavaAppDeleteReq) error {
	app, err := javaAppRepo.GetFirst(repo.WithByID(req.ID))
	if err != nil {
		return fmt.Errorf("Java application not found")
	}
	isExternal := app.PreserveScripts || isExternalJavaUnit(app.ServiceName, app.UnitPath)
	if !isExternal || req.RemoveUnit {
		_ = s.stopJavaApp(app)
		if app.DeployMode == constant.JavaDeployModeService || app.ServiceName != "" {
			_ = removeSystemdUnit(app.ServiceName)
		}
	}
	if req.RemoveWork && app.WorkDir != "" && app.WorkDir != "/" {
		_ = os.RemoveAll(app.WorkDir)
	}
	return javaAppRepo.DeleteBy(repo.WithByID(req.ID))
}

func (s *JavaAppService) Operate(req request.JavaAppOperateReq) error {
	app, err := javaAppRepo.GetFirst(repo.WithByID(req.ID))
	if err != nil {
		return fmt.Errorf("Java application not found")
	}
	ctx := context.Background()
	var opErr error
	switch req.Operate {
	case "start":
		if err := syncJavaAppArtifacts(app); err != nil {
			return err
		}
		opErr = s.startJavaApp(app)
	case "stop":
		opErr = s.stopJavaApp(app)
	case "restart":
		if err := syncJavaAppArtifacts(app); err != nil {
			return err
		}
		opErr = s.restartJavaApp(app)
	case "enable":
		if app.DeployMode != constant.JavaDeployModeService {
			return fmt.Errorf("enable/disable autostart is only supported in service mode")
		}
		app.AutoStart = true
		opErr = controller.Handle("enable", app.ServiceName)
	case "disable":
		if app.DeployMode != constant.JavaDeployModeService {
			return fmt.Errorf("enable/disable autostart is only supported in service mode")
		}
		app.AutoStart = false
		opErr = controller.Handle("disable", app.ServiceName)
	}
	if opErr != nil {
		app.Status = constant.StatusError
		app.Message = opErr.Error()
		_ = javaAppRepo.Save(ctx, app)
		return opErr
	}
	app.Message = ""
	info := s.enrichJavaAppInfo(app)
	app.Status = info.Status
	return javaAppRepo.Save(ctx, app)
}

func (s *JavaAppService) BatchOperate(req request.JavaAppBatchOperateReq) error {
	var errs []string
	for _, id := range req.IDs {
		if err := s.Operate(request.JavaAppOperateReq{ID: id, Operate: req.Operate}); err != nil {
			errs = append(errs, fmt.Sprintf("id=%d: %v", id, err))
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("batch %s partially failed: %s", req.Operate, strings.Join(errs, "; "))
	}
	return nil
}

func (s *JavaAppService) HealthCheck(id uint) (*response.JavaAppHealthCheckRes, error) {
	app, err := javaAppRepo.GetFirst(repo.WithByID(id))
	if err != nil {
		return nil, fmt.Errorf("Java application not found")
	}
	_, running := detectJavaAppProcess(app)
	portListening := app.Port > 0 && isLocalPortOpen(app.Port)
	res := &response.JavaAppHealthCheckRes{
		ProcessRunning: running,
		PortListening:  portListening,
	}
	if !running {
		res.Message = "process is not running"
		return res, nil
	}
	if strings.TrimSpace(app.HealthCheckURL) != "" {
		res.Target = strings.TrimSpace(app.HealthCheckURL)
		start := time.Now()
		client := &http.Client{Timeout: 4 * time.Second}
		resp, reqErr := client.Get(res.Target)
		res.LatencyMs = time.Since(start).Milliseconds()
		if reqErr != nil {
			res.Message = reqErr.Error()
			return res, nil
		}
		defer resp.Body.Close()
		res.StatusCode = resp.StatusCode
		res.Healthy = resp.StatusCode >= 200 && resp.StatusCode < 400
		if res.Healthy {
			res.Message = fmt.Sprintf("HTTP %d (%dms)", resp.StatusCode, res.LatencyMs)
		} else {
			res.Message = fmt.Sprintf("HTTP %d unhealthy", resp.StatusCode)
		}
		return res, nil
	}
	if app.Port > 0 {
		res.Target = fmt.Sprintf("127.0.0.1:%d", app.Port)
		res.Healthy = portListening
		if portListening {
			res.Message = fmt.Sprintf("TCP port %d listening", app.Port)
		} else {
			res.Message = fmt.Sprintf("TCP port %d is not listening", app.Port)
		}
		return res, nil
	}
	res.Target = "process"
	res.Healthy = running
	res.Message = "process is running"
	return res, nil
}

func (s *JavaAppService) SwitchMode(req request.JavaAppSwitchModeReq) error {
	app, err := javaAppRepo.GetFirst(repo.WithByID(req.ID))
	if err != nil {
		return fmt.Errorf("Java application not found")
	}
	if app.DeployMode == req.DeployMode {
		return nil
	}
	wasRunning := isJavaAppRunning(app)
	if wasRunning {
		_ = s.stopJavaApp(app)
	}
	if app.DeployMode == constant.JavaDeployModeService && !isExternalJavaUnit(app.ServiceName, app.UnitPath) {
		_ = removeSystemdUnit(app.ServiceName)
	}
	app.DeployMode = req.DeployMode
	app.PreserveScripts = false
	if app.ServiceName == "" || (req.DeployMode == constant.JavaDeployModeService && !strings.HasPrefix(app.ServiceName, "zhiops-java-")) {
		app.ServiceName = defaultJavaServiceName(app.Name)
		app.UnitPath = filepath.Join("/etc/systemd/system", app.ServiceName)
	}
	if app.LogPath == "" {
		app.LogPath = filepath.Join(app.WorkDir, "logs", "app.log")
	}
	if err := syncJavaAppArtifacts(app); err != nil {
		return err
	}
	if app.DeployMode == constant.JavaDeployModeService && app.AutoStart {
		_ = controller.Handle("enable", app.ServiceName)
	}
	if err := javaAppRepo.Save(context.Background(), app); err != nil {
		return err
	}
	if req.RestartAfter || wasRunning {
		return s.Operate(request.JavaAppOperateReq{ID: app.ID, Operate: "start"})
	}
	return nil
}

func (s *JavaAppService) Upgrade(req request.JavaAppUpgradeReq) error {
	app, err := javaAppRepo.GetFirst(repo.WithByID(req.ID))
	if err != nil {
		return fmt.Errorf("Java application not found")
	}
	if app.PackagePath == "" {
		return fmt.Errorf("application does not have a target packagePath configured")
	}

	newPkg := strings.TrimSpace(req.PackagePath)
	downloadedTemp := ""
	if newPkg == "" && strings.TrimSpace(req.ArtifactURL) != "" {
		staged, dlErr := downloadJavaArtifact(app.WorkDir, req.ArtifactURL, req.AuthHeader, req.ExpectedSHA256)
		if dlErr != nil {
			return dlErr
		}
		newPkg = staged
		downloadedTemp = staged
		defer func() {
			if downloadedTemp != "" {
				_ = os.Remove(downloadedTemp)
			}
		}()
	}
	if newPkg == "" {
		return fmt.Errorf("packagePath or artifactURL is required")
	}
	newPkg = filepath.Clean(newPkg)
	if !fileExistsNonDir(newPkg) {
		return fmt.Errorf("upgrade package %q not found", newPkg)
	}

	// 可选：宿主机 Nginx Upstream 优雅摘流，并在升级或回滚结束后自动恢复切流
	if strings.TrimSpace(req.NginxSitePath) != "" {
		backend := strings.TrimSpace(req.NginxBackend)
		if backend == "" && app.Port > 0 {
			backend = fmt.Sprintf("127.0.0.1:%d", app.Port)
		}
		restoreNginx, drainErr := drainHostNginxUpstream(req.NginxSitePath, backend, req.DrainSeconds)
		if drainErr != nil {
			return drainErr
		}
		defer func() {
			if restoreErr := restoreNginx(); restoreErr != nil && global.LOG != nil {
				global.LOG.Errorf("[java-upgrade] restore host nginx upstream failed: %v", restoreErr)
			}
		}()
	}

	// 1. Backup current package & config metadata before stopping
	backupInfo, err := createJavaAppBackup(app, req.Note)
	if err != nil {
		return fmt.Errorf("backup current release failed: %w", err)
	}

	// 2. Gracefully stop running app
	wasRunning := isJavaAppRunning(app)
	if wasRunning {
		if err := s.stopJavaApp(app); err != nil {
			return fmt.Errorf("stop application before upgrade failed: %w", err)
		}
	}

	// 3. Replace package atomically
	targetPkg := filepath.Clean(app.PackagePath)
	if newPkg != targetPkg {
		if err := copyFileAtomic(newPkg, targetPkg); err != nil {
			return fmt.Errorf("deploy new package failed: %w", err)
		}
	}

	// 4. Apply optional config updates
	if req.JdkID != nil {
		app.JdkID = *req.JdkID
	}
	if req.CustomJava != nil {
		app.CustomJavaHome = normalizeJdkHomePath(*req.CustomJava)
	}
	if req.JvmOpts != nil {
		app.JvmOpts = strings.TrimSpace(*req.JvmOpts)
	}
	if req.ProgramArgs != nil {
		app.ProgramArgs = strings.TrimSpace(*req.ProgramArgs)
	}
	if req.UpdateEnv {
		envJSON, err := marshalEnvList(req.EnvVars)
		if err != nil {
			return err
		}
		app.EnvVars = envJSON
	}
	if strings.TrimSpace(req.Version) != "" {
		app.Version = strings.TrimSpace(req.Version)
	} else {
		app.Version = time.Now().Format("v20060102-150405")
	}
	app.CurrentRelease = app.Version

	if err := syncJavaAppArtifacts(app); err != nil {
		return err
	}

	// 5. Start & optionally health-check with auto-rollback
	if err := s.startJavaApp(app); err != nil {
		if req.AutoRollback && backupInfo != nil {
			_ = s.Rollback(request.JavaAppRollbackReq{
				ID:            app.ID,
				BackupID:      backupInfo.BackupID,
				RestoreConfig: true,
				RestartAfter:  true,
			})
			return fmt.Errorf("upgrade start failed (rolled back to %s): %w", backupInfo.BackupID, err)
		}
		app.Status = constant.StatusError
		app.Message = err.Error()
		_ = javaAppRepo.Save(context.Background(), app)
		return err
	}

	if req.HealthCheck {
		waitSec := req.WaitSeconds
		if waitSec <= 0 {
			waitSec = 30
		}
		if err := waitForJavaAppHealth(app, time.Duration(waitSec)*time.Second); err != nil {
			if req.AutoRollback && backupInfo != nil {
				_ = s.Rollback(request.JavaAppRollbackReq{
					ID:            app.ID,
					BackupID:      backupInfo.BackupID,
					RestoreConfig: true,
					RestartAfter:  true,
				})
				return fmt.Errorf("upgrade health check failed (rolled back to %s): %w", backupInfo.BackupID, err)
			}
			app.Status = constant.StatusError
			app.Message = err.Error()
			_ = javaAppRepo.Save(context.Background(), app)
			return err
		}
	}

	pruneJavaAppBackups(app)
	app.Status = constant.StatusRunning
	app.Message = ""
	return javaAppRepo.Save(context.Background(), app)
}

func (s *JavaAppService) ListBackups(id uint) ([]response.JavaAppBackupInfo, error) {
	app, err := javaAppRepo.GetFirst(repo.WithByID(id))
	if err != nil {
		return nil, fmt.Errorf("Java application not found")
	}
	return listJavaAppBackupsDir(javaAppBackupsDir(app)), nil
}

func (s *JavaAppService) Rollback(req request.JavaAppRollbackReq) error {
	app, err := javaAppRepo.GetFirst(repo.WithByID(req.ID))
	if err != nil {
		return fmt.Errorf("Java application not found")
	}
	backupDir := filepath.Join(javaAppBackupsDir(app), filepath.Base(req.BackupID))
	metaPath := filepath.Join(backupDir, "meta.json")
	rawMeta, err := os.ReadFile(metaPath)
	if err != nil {
		return fmt.Errorf("backup %q not found", req.BackupID)
	}
	var meta response.JavaAppBackupInfo
	if err := json.Unmarshal(rawMeta, &meta); err != nil {
		return fmt.Errorf("invalid backup metadata: %w", err)
	}
	pkgBackup := filepath.Join(backupDir, meta.PackageName)
	if !fileExistsNonDir(pkgBackup) {
		return fmt.Errorf("backup artifact %q is missing", meta.PackageName)
	}

	_ = s.stopJavaApp(app)
	if err := copyFileAtomic(pkgBackup, app.PackagePath); err != nil {
		return fmt.Errorf("restore package failed: %w", err)
	}
	if req.RestoreConfig {
		app.JdkID = meta.JdkID
		app.CustomJavaHome = meta.CustomJavaHome
		app.JvmOpts = meta.JvmOpts
		app.ProgramArgs = meta.ProgramArgs
		envJSON, _ := marshalEnvList(meta.EnvVars)
		app.EnvVars = envJSON
	}
	if meta.Version != "" {
		app.Version = meta.Version
		app.CurrentRelease = meta.Version
	}
	if err := syncJavaAppArtifacts(app); err != nil {
		return err
	}
	if req.RestartAfter {
		if err := s.startJavaApp(app); err != nil {
			app.Status = constant.StatusError
			app.Message = err.Error()
			_ = javaAppRepo.Save(context.Background(), app)
			return err
		}
		app.Status = constant.StatusRunning
		app.Message = ""
	} else {
		app.Status = constant.StatusStopped
	}
	return javaAppRepo.Save(context.Background(), app)
}

func (s *JavaAppService) DeleteBackup(req request.JavaAppDeleteBackupReq) error {
	app, err := javaAppRepo.GetFirst(repo.WithByID(req.ID))
	if err != nil {
		return fmt.Errorf("Java application not found")
	}
	target := filepath.Join(javaAppBackupsDir(app), filepath.Base(req.BackupID))
	if !isWithinDir(javaAppBackupsDir(app), target) {
		return fmt.Errorf("invalid backup ID")
	}
	return os.RemoveAll(target)
}

func (s *JavaAppService) Logs(req request.JavaAppLogReq) (*response.JavaAppLogRes, error) {
	app, err := javaAppRepo.GetFirst(repo.WithByID(req.ID))
	if err != nil {
		return nil, fmt.Errorf("Java application not found")
	}
	lines := req.Lines
	if lines <= 0 || lines > 2000 {
		lines = 200
	}
	source := strings.TrimSpace(req.Source)
	if source == "" {
		source = "file"
	}
	if (source == "journal" || (source == "file" && strings.TrimSpace(app.LogPath) == "")) && app.DeployMode == constant.JavaDeployModeService && app.ServiceName != "" {
		out, cmdErr := exec.Command("journalctl", "-u", app.ServiceName, "-n", strconv.Itoa(lines), "--no-pager").CombinedOutput()
		if cmdErr != nil && len(out) == 0 {
			return nil, fmt.Errorf("journalctl failed: %w", cmdErr)
		}
		return &response.JavaAppLogRes{
			Source:  "journal",
			Path:    app.ServiceName,
			Content: filterLogLines(string(out), req.Filter),
		}, nil
	}
	if strings.TrimSpace(app.LogPath) == "" {
		return &response.JavaAppLogRes{Source: "file", Path: "", Content: ""}, nil
	}
	content, err := tailFileLines(app.LogPath, lines)
	if err != nil {
		if os.IsNotExist(err) {
			return &response.JavaAppLogRes{Source: "file", Path: app.LogPath, Content: ""}, nil
		}
		return nil, err
	}
	return &response.JavaAppLogRes{
		Source:  "file",
		Path:    app.LogPath,
		Content: filterLogLines(content, req.Filter),
	}, nil
}

func filterLogLines(content, filter string) string {
	f := strings.TrimSpace(filter)
	if f == "" || content == "" {
		return content
	}
	low := strings.ToLower(f)
	var matched []string
	for _, line := range strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n") {
		if strings.Contains(strings.ToLower(line), low) {
			matched = append(matched, line)
		}
	}
	return strings.Join(matched, "\n")
}

func (s *JavaAppService) Preview(id uint) (*response.JavaAppScriptPreview, error) {
	app, err := javaAppRepo.GetFirst(repo.WithByID(id))
	if err != nil {
		return nil, fmt.Errorf("Java application not found")
	}
	javaHome, javaBin, jdkEnvVars, err := resolveAppJavaBinary(app.JdkID, app.CustomJavaHome)
	if err != nil {
		javaHome = app.CustomJavaHome
		if javaHome != "" {
			javaBin = filepath.Join(javaHome, "bin", "java")
		} else {
			javaBin = "java"
		}
	}
	servicePath := strings.TrimSpace(app.UnitPath)
	if servicePath == "" && app.ServiceName != "" {
		servicePath = filepath.Join("/etc/systemd/system", app.ServiceName)
	}
	serviceUnit := renderJavaSystemdUnit(app)
	if app.PreserveScripts && servicePath != "" {
		if existingUnit, readErr := os.ReadFile(servicePath); readErr == nil {
			serviceUnit = string(existingUnit)
		}
	}
	statusInfo := ""
	if app.DeployMode == constant.JavaDeployModeService && app.ServiceName != "" {
		if out, err := exec.Command("systemctl", "status", app.ServiceName, "--no-pager").CombinedOutput(); err == nil || len(out) > 0 {
			statusInfo = string(out)
		}
	}
	return &response.JavaAppScriptPreview{
		DeployMode:  app.DeployMode,
		ServiceName: app.ServiceName,
		ServicePath: servicePath,
		ServiceUnit: serviceUnit,
		EnvScript:   renderJavaAppEnvScript(app, javaHome, jdkEnvVars),
		RunScript:   renderJavaRunScript(app, javaBin),
		StartScript: renderJavaTraditionalStartScript(app),
		StopScript:  renderJavaTraditionalStopScript(app),
		StatusInfo:  statusInfo,
	}, nil
}

func (s *JavaAppService) startJavaApp(app *model.JavaApp) error {
	if app.DeployMode == constant.JavaDeployModeService {
		return controller.HandleStart(app.ServiceName)
	}
	startScript := filepath.Join(app.WorkDir, "bin", "start.sh")
	if fileExistsNonDir(startScript) {
		out, err := exec.Command("/bin/sh", startScript).CombinedOutput()
		if err != nil {
			return fmt.Errorf("start failed: %v (%s)", err, strings.TrimSpace(string(out)))
		}
		return nil
	}
	if !app.PreserveScripts {
		return fmt.Errorf("start script %q not found", startScript)
	}
	// Fallback for adopted traditional process without start.sh
	if _, running := detectJavaAppProcess(app); running {
		return nil
	}
	_, javaBin, _, err := resolveAppJavaBinary(app.JdkID, app.CustomJavaHome)
	if err != nil {
		javaBin = "java"
	}
	logTarget := strings.TrimSpace(app.LogPath)
	if logTarget == "" {
		logTarget = filepath.Join(app.WorkDir, "logs", app.Name+".log")
	}
	_ = os.MkdirAll(filepath.Dir(logTarget), constant.DirPerm)
	pidTarget := strings.TrimSpace(app.PidFile)
	if pidTarget == "" {
		pidTarget = javaAppPidFile(app)
	}
	_ = os.MkdirAll(filepath.Dir(pidTarget), constant.DirPerm)
	var cmdBody string
	if app.AppType == constant.JavaAppTypeCustom && strings.TrimSpace(app.CustomCmd) != "" {
		cmdBody = strings.TrimSpace(app.CustomCmd)
	} else {
		parts := []string{shellSingleQuote(javaBin)}
		if strings.TrimSpace(app.JvmOpts) != "" {
			parts = append(parts, strings.TrimSpace(app.JvmOpts))
		}
		parts = append(parts, "-jar", shellSingleQuote(app.PackagePath))
		if strings.TrimSpace(app.ProgramArgs) != "" {
			parts = append(parts, strings.TrimSpace(app.ProgramArgs))
		}
		cmdBody = strings.Join(parts, " ")
	}
	shellLine := fmt.Sprintf("cd %s && nohup %s >> %s 2>&1 & echo $! > %s",
		shellSingleQuote(app.WorkDir), cmdBody, shellSingleQuote(logTarget), shellSingleQuote(pidTarget))
	out, err := exec.Command("/bin/sh", "-c", shellLine).CombinedOutput()
	if err != nil {
		return fmt.Errorf("start adopted process failed: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	time.Sleep(800 * time.Millisecond)
	return nil
}

func (s *JavaAppService) stopJavaApp(app *model.JavaApp) error {
	if app.DeployMode == constant.JavaDeployModeService {
		exist, _ := controller.CheckExist(app.ServiceName)
		if !exist {
			return nil
		}
		return controller.HandleStop(app.ServiceName)
	}
	stopScript := filepath.Join(app.WorkDir, "bin", "stop.sh")
	if fileExistsNonDir(stopScript) {
		out, err := exec.Command("/bin/sh", stopScript).CombinedOutput()
		if err != nil {
			return fmt.Errorf("stop failed: %v (%s)", err, strings.TrimSpace(string(out)))
		}
		return nil
	}
	pid, running := detectJavaAppProcess(app)
	if !running || pid <= 0 {
		return nil
	}
	if err := stopProcessGracefully(pid); err != nil {
		return err
	}
	if app.PidFile != "" {
		_ = os.Remove(app.PidFile)
	}
	_ = os.Remove(javaAppPidFile(app))
	return nil
}

func (s *JavaAppService) restartJavaApp(app *model.JavaApp) error {
	if app.DeployMode == constant.JavaDeployModeService {
		return controller.HandleRestart(app.ServiceName)
	}
	restartScript := filepath.Join(app.WorkDir, "bin", "restart.sh")
	if fileExistsNonDir(restartScript) && !app.PreserveScripts {
		out, err := exec.Command("/bin/sh", restartScript).CombinedOutput()
		if err != nil {
			return fmt.Errorf("restart failed: %v (%s)", err, strings.TrimSpace(string(out)))
		}
		return nil
	}
	if err := s.stopJavaApp(app); err != nil {
		return err
	}
	return s.startJavaApp(app)
}

func (s *JavaAppService) enrichJavaAppInfo(app *model.JavaApp) response.JavaAppInfo {
	info := response.JavaAppInfo{
		ID:              app.ID,
		CreatedAt:       app.CreatedAt,
		UpdatedAt:       app.UpdatedAt,
		Name:            app.Name,
		DisplayName:     app.DisplayName,
		DeployMode:      app.DeployMode,
		AppType:         app.AppType,
		JdkID:           app.JdkID,
		CustomJavaHome:  app.CustomJavaHome,
		WorkDir:         app.WorkDir,
		PackagePath:     app.PackagePath,
		CurrentRelease:  app.CurrentRelease,
		Version:         app.Version,
		CustomCmd:       app.CustomCmd,
		Port:            app.Port,
		JvmOpts:         app.JvmOpts,
		ProgramArgs:     app.ProgramArgs,
		EnvVars:         unmarshalEnvList(app.EnvVars),
		RunUser:         app.RunUser,
		AutoStart:       app.AutoStart,
		HealthCheckURL:  app.HealthCheckURL,
		LogPath:         app.LogPath,
		ServiceName:     app.ServiceName,
		MaxBackups:      app.MaxBackups,
		Adopted:         app.Adopted,
		PreserveScripts: app.PreserveScripts,
		PidFile:         app.PidFile,
		UnitPath:        app.UnitPath,
		Status:          app.Status,
		Message:         app.Message,
		Remark:          app.Remark,
	}

	if app.JdkID > 0 {
		if jdk, err := javaEnvRepo.GetFirst(repo.WithByID(app.JdkID)); err == nil && jdk != nil {
			info.JdkName = jdk.Name
			info.JdkVersion = jdk.Version
			info.ResolvedJava = jdk.JavaBin
		}
	} else if app.CustomJavaHome != "" {
		info.JdkName = "Custom Path"
		info.ResolvedJava = filepath.Join(app.CustomJavaHome, "bin", "java")
	} else if def, err := javaEnvRepo.GetFirst(withDefaultJdk()); err == nil && def != nil {
		info.JdkName = def.Name + " (Default)"
		info.JdkVersion = def.Version
		info.ResolvedJava = def.JavaBin
	} else {
		info.JdkName = "System PATH"
		info.ResolvedJava = "java"
	}

	pid, running := detectJavaAppProcess(app)
	info.PID = pid
	if running {
		info.Status = constant.StatusRunning
		info.MemoryMB = readProcMemoryMB(pid)
	} else if app.Status != constant.StatusError {
		info.Status = constant.StatusStopped
	}
	if app.Port > 0 {
		info.PortListening = isLocalPortOpen(app.Port)
	}
	return info
}

func resolveAppJavaBinary(jdkID uint, customHome string) (javaHome string, javaBin string, jdkEnvVars []request.Environment, err error) {
	if strings.TrimSpace(customHome) != "" {
		v := validateJdkInstallation(customHome)
		if !v.Valid {
			return "", "", nil, fmt.Errorf("custom JDK at %q is invalid: %s", customHome, v.Error)
		}
		return v.JdkPath, v.JavaBin, nil, nil
	}
	if jdkID > 0 {
		jdk, dbErr := javaEnvRepo.GetFirst(repo.WithByID(jdkID))
		if dbErr != nil {
			return "", "", nil, fmt.Errorf("selected JDK environment (id=%d) not found", jdkID)
		}
		v := validateJdkInstallation(jdk.JdkPath)
		if !v.Valid {
			return "", "", nil, fmt.Errorf("selected JDK %q at %q is invalid: %s", jdk.Name, jdk.JdkPath, v.Error)
		}
		return v.JdkPath, v.JavaBin, unmarshalEnvList(jdk.EnvVars), nil
	}
	if def, dbErr := javaEnvRepo.GetFirst(withDefaultJdk()); dbErr == nil && def != nil {
		v := validateJdkInstallation(def.JdkPath)
		if v.Valid {
			return v.JdkPath, v.JavaBin, unmarshalEnvList(def.EnvVars), nil
		}
	}
	if bin, lookErr := exec.LookPath("java"); lookErr == nil {
		v := validateJdkInstallation(bin)
		if v.Valid {
			return v.JdkPath, v.JavaBin, nil, nil
		}
		return filepath.Dir(filepath.Dir(bin)), bin, nil, nil
	}
	return "", "", nil, fmt.Errorf("no valid JDK found: please configure a JDK environment or specify a custom JAVA_HOME path")
}

func syncJavaAppArtifacts(app *model.JavaApp) error {
	if app.PreserveScripts {
		return nil
	}
	javaHome, javaBin, jdkEnvVars, err := resolveAppJavaBinary(app.JdkID, app.CustomJavaHome)
	if err != nil {
		return err
	}
	binDir := filepath.Join(app.WorkDir, "bin")
	runDir := filepath.Join(app.WorkDir, "run")
	logDir := filepath.Dir(app.LogPath)
	for _, dir := range []string{app.WorkDir, binDir, runDir, logDir, javaAppBackupsDir(app)} {
		if err := os.MkdirAll(dir, constant.DirPerm); err != nil {
			return err
		}
	}

	envScript := renderJavaAppEnvScript(app, javaHome, jdkEnvVars)
	if err := os.WriteFile(filepath.Join(binDir, "env.sh"), []byte(envScript), 0755); err != nil {
		return err
	}
	runScript := renderJavaRunScript(app, javaBin)
	if err := os.WriteFile(filepath.Join(binDir, "run.sh"), []byte(runScript), 0755); err != nil {
		return err
	}
	startScript := renderJavaTraditionalStartScript(app)
	if err := os.WriteFile(filepath.Join(binDir, "start.sh"), []byte(startScript), 0755); err != nil {
		return err
	}
	stopScript := renderJavaTraditionalStopScript(app)
	if err := os.WriteFile(filepath.Join(binDir, "stop.sh"), []byte(stopScript), 0755); err != nil {
		return err
	}
	restartScript := "#!/bin/sh\nset -e\nDIR=$(dirname \"$0\")\n\"$DIR/stop.sh\"\n\"$DIR/start.sh\"\n"
	if err := os.WriteFile(filepath.Join(binDir, "restart.sh"), []byte(restartScript), 0755); err != nil {
		return err
	}
	statusScript := renderJavaTraditionalStatusScript(app)
	if err := os.WriteFile(filepath.Join(binDir, "status.sh"), []byte(statusScript), 0755); err != nil {
		return err
	}

	if app.DeployMode == constant.JavaDeployModeService {
		unitPath := filepath.Join("/etc/systemd/system", app.ServiceName)
		if err := os.MkdirAll(filepath.Dir(unitPath), constant.DirPerm); err != nil {
			return err
		}
		unitContent := renderJavaSystemdUnit(app)
		if err := os.WriteFile(unitPath, []byte(unitContent), 0644); err != nil {
			return err
		}
		if err := controller.Reload(); err != nil {
			global.LOG.Warnf("systemctl daemon-reload after writing %s failed: %v", unitPath, err)
		}
	}
	return nil
}

func removeSystemdUnit(serviceName string) error {
	if strings.TrimSpace(serviceName) == "" {
		return nil
	}
	_ = controller.Handle("stop", serviceName)
	_ = controller.Handle("disable", serviceName)
	unitPath := filepath.Join("/etc/systemd/system", serviceName)
	if err := os.Remove(unitPath); err != nil && !os.IsNotExist(err) {
		return err
	}
	return controller.Reload()
}

func renderJavaAppEnvScript(app *model.JavaApp, javaHome string, jdkEnvVars []request.Environment) string {
	var b strings.Builder
	b.WriteString("#!/bin/sh\n# Managed by ZhiOps Java Deployment\n")
	if javaHome != "" {
		b.WriteString(fmt.Sprintf("export JAVA_HOME=%s\n", shellSingleQuote(javaHome)))
		b.WriteString("export PATH=\"$JAVA_HOME/bin:$PATH\"\n")
	}
	merged := make([]request.Environment, 0, len(jdkEnvVars)+8)
	seen := make(map[string]int)
	for _, ev := range jdkEnvVars {
		k := strings.TrimSpace(ev.Key)
		if !javaEnvKeyRe.MatchString(k) {
			continue
		}
		seen[k] = len(merged)
		merged = append(merged, request.Environment{Key: k, Value: ev.Value})
	}
	for _, ev := range unmarshalEnvList(app.EnvVars) {
		k := strings.TrimSpace(ev.Key)
		if !javaEnvKeyRe.MatchString(k) {
			continue
		}
		if idx, ok := seen[k]; ok {
			merged[idx].Value = ev.Value
		} else {
			seen[k] = len(merged)
			merged = append(merged, request.Environment{Key: k, Value: ev.Value})
		}
	}
	for _, ev := range merged {
		if ev.Key == "JAVA_HOME" || ev.Key == "PATH" {
			continue
		}
		b.WriteString(fmt.Sprintf("export %s=%s\n", ev.Key, shellSingleQuote(ev.Value)))
	}
	return b.String()
}

func renderJavaRunScript(app *model.JavaApp, javaBin string) string {
	var b strings.Builder
	b.WriteString("#!/bin/sh\nset -e\n")
	b.WriteString(fmt.Sprintf("cd %s\n", shellSingleQuote(app.WorkDir)))
	b.WriteString(fmt.Sprintf(". %s\n", shellSingleQuote(filepath.Join(app.WorkDir, "bin", "env.sh"))))
	b.WriteString(fmt.Sprintf("mkdir -p %s\n", shellSingleQuote(filepath.Dir(app.LogPath))))
	b.WriteString(fmt.Sprintf("exec >> %s 2>&1\n", shellSingleQuote(app.LogPath)))

	if app.AppType == constant.JavaAppTypeCustom && strings.TrimSpace(app.CustomCmd) != "" {
		b.WriteString("exec " + strings.TrimSpace(app.CustomCmd) + "\n")
		return b.String()
	}

	parts := []string{"exec", shellSingleQuote(javaBin)}
	if strings.TrimSpace(app.JvmOpts) != "" {
		parts = append(parts, strings.TrimSpace(app.JvmOpts))
	}
	parts = append(parts, "-jar", shellSingleQuote(app.PackagePath))
	if strings.TrimSpace(app.ProgramArgs) != "" {
		parts = append(parts, strings.TrimSpace(app.ProgramArgs))
	}
	b.WriteString(strings.Join(parts, " ") + "\n")
	return b.String()
}

func renderJavaSystemdUnit(app *model.JavaApp) string {
	var b strings.Builder
	b.WriteString("[Unit]\n")
	b.WriteString(fmt.Sprintf("Description=ZhiOps Java Application (%s)\n", app.Name))
	b.WriteString("After=network-online.target\n")
	b.WriteString("Wants=network-online.target\n\n")
	b.WriteString("[Service]\n")
	b.WriteString("Type=simple\n")
	if strings.TrimSpace(app.RunUser) != "" {
		b.WriteString(fmt.Sprintf("User=%s\n", strings.TrimSpace(app.RunUser)))
	}
	b.WriteString(fmt.Sprintf("WorkingDirectory=%s\n", app.WorkDir))
	b.WriteString(fmt.Sprintf("ExecStart=/bin/sh %s\n", filepath.Join(app.WorkDir, "bin", "run.sh")))
	b.WriteString("SuccessExitStatus=143\n")
	b.WriteString("Restart=on-failure\n")
	b.WriteString("RestartSec=5\n")
	b.WriteString("LimitNOFILE=65535\n\n")
	b.WriteString("[Install]\n")
	b.WriteString("WantedBy=multi-user.target\n")
	return b.String()
}

func javaAppPidFile(app *model.JavaApp) string {
	return filepath.Join(app.WorkDir, "run", app.Name+".pid")
}

func renderJavaTraditionalStartScript(app *model.JavaApp) string {
	pidFile := shellSingleQuote(javaAppPidFile(app))
	runScript := shellSingleQuote(filepath.Join(app.WorkDir, "bin", "run.sh"))
	return fmt.Sprintf(`#!/bin/sh
set -e
PID_FILE=%s
mkdir -p "$(dirname "$PID_FILE")"
if [ -f "$PID_FILE" ]; then
    OLD_PID=$(cat "$PID_FILE" 2>/dev/null || true)
    if [ -n "$OLD_PID" ] && kill -0 "$OLD_PID" 2>/dev/null; then
        echo "Already running (PID=$OLD_PID)"
        exit 0
    fi
    rm -f "$PID_FILE"
fi
nohup /bin/sh %s >/dev/null 2>&1 &
NEW_PID=$!
echo "$NEW_PID" > "$PID_FILE"
sleep 1
if ! kill -0 "$NEW_PID" 2>/dev/null; then
    rm -f "$PID_FILE"
    echo "Process exited immediately; check log: %s" >&2
    exit 1
fi
echo "Started (PID=$NEW_PID)"
`, pidFile, runScript, app.LogPath)
}

func renderJavaTraditionalStopScript(app *model.JavaApp) string {
	pidFile := shellSingleQuote(javaAppPidFile(app))
	return fmt.Sprintf(`#!/bin/sh
PID_FILE=%s
if [ ! -f "$PID_FILE" ]; then
    exit 0
fi
PID=$(cat "$PID_FILE" 2>/dev/null || true)
if [ -z "$PID" ] || ! kill -0 "$PID" 2>/dev/null; then
    rm -f "$PID_FILE"
    exit 0
fi
kill -TERM "$PID" 2>/dev/null || true
i=0
while [ "$i" -lt 20 ]; do
    if ! kill -0 "$PID" 2>/dev/null; then
        rm -f "$PID_FILE"
        exit 0
    fi
    sleep 1
    i=$((i + 1))
done
kill -KILL "$PID" 2>/dev/null || true
rm -f "$PID_FILE"
`, pidFile)
}

func renderJavaTraditionalStatusScript(app *model.JavaApp) string {
	pidFile := shellSingleQuote(javaAppPidFile(app))
	return fmt.Sprintf(`#!/bin/sh
PID_FILE=%s
if [ ! -f "$PID_FILE" ]; then
    echo "stopped"
    exit 3
fi
PID=$(cat "$PID_FILE" 2>/dev/null || true)
if [ -n "$PID" ] && kill -0 "$PID" 2>/dev/null; then
    echo "running ($PID)"
    exit 0
fi
echo "stopped (stale pid)"
exit 3
`, pidFile)
}

func isExternalJavaUnit(serviceName, unitPath string) bool {
	if strings.TrimSpace(unitPath) != "" && !strings.HasPrefix(filepath.Base(unitPath), "zhiops-java-") {
		return true
	}
	if strings.TrimSpace(serviceName) != "" && !strings.HasPrefix(serviceName, "zhiops-java-") {
		return true
	}
	return false
}

func readLivePIDFile(pidPath string) (int, bool) {
	if strings.TrimSpace(pidPath) == "" {
		return 0, false
	}
	pidRaw, err := os.ReadFile(pidPath)
	if err != nil {
		return 0, false
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(pidRaw)))
	if err != nil || pid <= 0 {
		return 0, false
	}
	if _, err := os.Stat(fmt.Sprintf("/proc/%d", pid)); err != nil {
		return 0, false
	}
	return pid, true
}

func stopProcessGracefully(pid int) error {
	if pid <= 0 {
		return nil
	}
	proc, err := os.FindProcess(pid)
	if err != nil {
		return nil
	}
	_ = proc.Signal(syscall.SIGTERM)
	for i := 0; i < 15; i++ {
		if _, statErr := os.Stat(fmt.Sprintf("/proc/%d", pid)); statErr != nil {
			return nil
		}
		time.Sleep(1 * time.Second)
	}
	_ = proc.Kill()
	return nil
}

func detectJavaAppProcess(app *model.JavaApp) (int, bool) {
	if app.DeployMode == constant.JavaDeployModeService && app.ServiceName != "" {
		active, _ := controller.CheckActive(app.ServiceName)
		out, err := exec.Command("systemctl", "show", "-p", "MainPID", "--value", app.ServiceName).Output()
		if err == nil {
			if pid, convErr := strconv.Atoi(strings.TrimSpace(string(out))); convErr == nil && pid > 0 {
				return pid, active
			}
		}
		if active {
			if pid, ok := readLivePIDFile(app.PidFile); ok {
				return pid, true
			}
			if pid := findRunningJavaPIDBySignature("/proc", app.PackagePath, app.WorkDir, app.CustomCmd); pid > 0 {
				return pid, true
			}
			return 0, true
		}
		return 0, false
	}

	if pid, ok := readLivePIDFile(app.PidFile); ok {
		return pid, true
	}
	if pid, ok := readLivePIDFile(javaAppPidFile(app)); ok {
		return pid, true
	}
	if app.Adopted || app.PreserveScripts {
		if pid := findRunningJavaPIDBySignature("/proc", app.PackagePath, app.WorkDir, app.CustomCmd); pid > 0 {
			return pid, true
		}
	}
	return 0, false
}

func isJavaAppRunning(app *model.JavaApp) bool {
	_, running := detectJavaAppProcess(app)
	return running
}

func readProcMemoryMB(pid int) float64 {
	if pid <= 0 {
		return 0
	}
	raw, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(line, "VmRSS:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				if kb, err := strconv.ParseFloat(fields[1], 64); err == nil {
					return float64(int((kb/1024.0)*10)) / 10.0
				}
			}
		}
	}
	return 0
}

func isLocalPortOpen(port int) bool {
	if port <= 0 || port > 65535 {
		return false
	}
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 350*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func waitForJavaAppHealth(app *model.JavaApp, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	client := &http.Client{Timeout: 2 * time.Second}
	for time.Now().Before(deadline) {
		if !isJavaAppRunning(app) {
			return fmt.Errorf("process exited during startup health check")
		}
		if app.HealthCheckURL != "" {
			resp, err := client.Get(app.HealthCheckURL)
			if err == nil {
				resp.Body.Close()
				if resp.StatusCode >= 200 && resp.StatusCode < 400 {
					return nil
				}
			}
		} else if app.Port > 0 {
			if isLocalPortOpen(app.Port) {
				return nil
			}
		} else {
			return nil
		}
		time.Sleep(1 * time.Second)
	}
	return fmt.Errorf("timed out waiting for Java application health check after %s", timeout)
}

func javaAppBackupsDir(app *model.JavaApp) string {
	return filepath.Join(app.WorkDir, ".backups")
}

func createJavaAppBackup(app *model.JavaApp, note string) (*response.JavaAppBackupInfo, error) {
	if !fileExistsNonDir(app.PackagePath) {
		return nil, nil
	}
	backupID := time.Now().Format("20060102-150405.000")
	backupDir := filepath.Join(javaAppBackupsDir(app), backupID)
	if err := os.MkdirAll(backupDir, constant.DirPerm); err != nil {
		return nil, err
	}
	pkgName := filepath.Base(app.PackagePath)
	dstPkg := filepath.Join(backupDir, pkgName)
	if err := copyFileAtomic(app.PackagePath, dstPkg); err != nil {
		return nil, err
	}
	stat, _ := os.Stat(dstPkg)
	size := int64(0)
	if stat != nil {
		size = stat.Size()
	}
	sum, _ := fileSHA256(dstPkg)
	info := &response.JavaAppBackupInfo{
		BackupID:       backupID,
		Version:        app.Version,
		PackageName:    pkgName,
		Size:           size,
		SHA256:         sum,
		Note:           strings.TrimSpace(note),
		CreatedAt:      time.Now().Format(constant.DateTimeLayout),
		JdkID:          app.JdkID,
		CustomJavaHome: app.CustomJavaHome,
		JvmOpts:        app.JvmOpts,
		ProgramArgs:    app.ProgramArgs,
		EnvVars:        unmarshalEnvList(app.EnvVars),
	}
	metaBytes, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(backupDir, "meta.json"), metaBytes, 0644); err != nil {
		return nil, err
	}
	return info, nil
}

func listJavaAppBackupsDir(backupsDir string) []response.JavaAppBackupInfo {
	entries, err := os.ReadDir(backupsDir)
	if err != nil {
		return []response.JavaAppBackupInfo{}
	}
	list := make([]response.JavaAppBackupInfo, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		metaBytes, err := os.ReadFile(filepath.Join(backupsDir, entry.Name(), "meta.json"))
		if err != nil {
			continue
		}
		var info response.JavaAppBackupInfo
		if err := json.Unmarshal(metaBytes, &info); err != nil {
			continue
		}
		if info.BackupID == "" {
			info.BackupID = entry.Name()
		}
		list = append(list, info)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].BackupID > list[j].BackupID
	})
	return list
}

func pruneJavaAppBackups(app *model.JavaApp) {
	keep := app.MaxBackups
	if keep <= 0 {
		keep = 5
	}
	dir := javaAppBackupsDir(app)
	list := listJavaAppBackupsDir(dir)
	for i := keep; i < len(list); i++ {
		_ = os.RemoveAll(filepath.Join(dir, list[i].BackupID))
	}
}

func copyFileAtomic(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), constant.DirPerm); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".tmp-" + strconv.FormatInt(time.Now().UnixNano(), 10)
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}

func fileSHA256(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func tailFileLines(filePath string, lines int) (string, error) {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	normalized := strings.ReplaceAll(string(raw), "\r\n", "\n")
	all := strings.Split(normalized, "\n")
	if len(all) > 0 && all[len(all)-1] == "" {
		all = all[:len(all)-1]
	}
	if len(all) > lines {
		all = all[len(all)-lines:]
	}
	return strings.Join(all, "\n"), nil
}
