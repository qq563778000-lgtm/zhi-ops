package service

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/qq563778000-lgtm/zhi-ops/agent/app/dto/request"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/dto/response"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/model"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/repo"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/task"
	"github.com/qq563778000-lgtm/zhi-ops/agent/constant"
	"github.com/qq563778000-lgtm/zhi-ops/agent/global"
	"github.com/qq563778000-lgtm/zhi-ops/agent/utils/controller"
	"github.com/qq563778000-lgtm/zhi-ops/agent/utils/nginx"
	"github.com/qq563778000-lgtm/zhi-ops/agent/utils/nginx/components"
)

type HostNginxService struct{}

type IHostNginxService interface {
	GetOverview() (*response.HostNginxOverview, error)
	SaveProfile(req request.HostNginxProfileReq) (*response.HostNginxOverview, error)
	Install(req request.HostNginxInstallReq) error
	Operate(req request.HostNginxOperateReq) (*response.HostNginxOperateRes, error)
	GetMainConfig() (string, error)
	SaveMainConfig(req request.HostNginxConfUpdateReq) error
	GetPerfConfig() (*response.HostNginxPerfConfig, error)
	SavePerfConfig(req request.HostNginxPerfUpdateReq) error
	ListSites() ([]response.HostNginxSiteItem, error)
	PreviewSite(req request.HostNginxSiteSaveReq) (string, error)
	SaveSite(req request.HostNginxSiteSaveReq) error
	EnableStubStatus() (*response.HostNginxOverview, error)
	ToggleSite(req request.HostNginxSiteToggleReq) error
	DeleteSite(req request.HostNginxSiteDeleteReq) error
	ListSnapshots() ([]response.HostNginxSnapshotItem, error)
	CreateSnapshot(req request.HostNginxSnapshotCreateReq) (*response.HostNginxSnapshotItem, error)
	RestoreSnapshot(req request.HostNginxSnapshotReq) error
	DeleteSnapshot(req request.HostNginxSnapshotReq) error
	TailLogs(req request.HostNginxLogReq) (*response.HostNginxLogRes, error)
}

func NewIHostNginxService() IHostNginxService {
	return &HostNginxService{}
}

type hostNginxProfile struct {
	BinaryPath   string
	ConfPath     string
	ConfDDir     string
	LogDir       string
	ServiceName  string
	PidPath      string
	StatusURL    string
	Version      string
	CompiledArgs string
	Candidates   []string
}

type hostNginxSnapshotMeta struct {
	SnapshotID string `json:"snapshotID"`
	CreatedAt  string `json:"createdAt"`
	Note       string `json:"note"`
	FileCount  int    `json:"fileCount"`
	Size       int64  `json:"size"`
}

var (
	nginxSiteFileNameRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,120}$`)
	nginxStatusActiveRe = regexp.MustCompile(`Active connections:\s*(\d+)`)
)

func (s *HostNginxService) GetOverview() (*response.HostNginxOverview, error) {
	prof := resolveHostNginxProfile()
	res := &response.HostNginxOverview{
		Installed:          prof.BinaryPath != "",
		ServiceName:        prof.ServiceName,
		Version:            prof.Version,
		BinaryPath:         prof.BinaryPath,
		ConfPath:           prof.ConfPath,
		ConfDDir:           prof.ConfDDir,
		LogDir:             prof.LogDir,
		PidPath:            prof.PidPath,
		StatusURL:          prof.StatusURL,
		CompiledArgs:       prof.CompiledArgs,
		DetectedCandidates: prof.Candidates,
	}

	if openrestyInstall, err := getAppInstallByKey(constant.AppOpenresty); err == nil && openrestyInstall.ID > 0 {
		res.OpenRestyDetected = true
		res.OpenRestyStatus = openrestyInstall.Status
	}

	if prof.ServiceName != "" {
		if exist, _ := controller.CheckExist(prof.ServiceName); exist {
			res.ServiceExist = true
			res.AutoStart, _ = controller.CheckEnable(prof.ServiceName)
			res.Running, _ = controller.CheckActive(prof.ServiceName)
		}
	}

	res.MasterPID = readNginxMasterPID(prof.PidPath)
	if !res.Running && res.MasterPID > 0 {
		res.Running = true
	}

	activeDirs, availableDir := collectHostNginxSiteDirs(prof)
	siteDirs := make([]string, 0, len(activeDirs)+1)
	siteDirs = append(siteDirs, activeDirs...)
	if availableDir != "" {
		found := false
		for _, d := range activeDirs {
			if filepath.Clean(d) == filepath.Clean(availableDir) {
				found = true
				break
			}
		}
		if !found {
			siteDirs = append(siteDirs, availableDir)
		}
	}
	res.SiteDirs = siteDirs

	if prof.ConfPath != "" && fileExistsNonDir(prof.ConfPath) {
		res.InlineServerCount = countInlineNginxServers(prof.ConfPath)
	}

	if prof.BinaryPath != "" && prof.ConfPath != "" && fileExistsNonDir(prof.ConfPath) {
		ok, out := testHostNginxConfig(prof.BinaryPath, prof.ConfPath)
		res.ConfigTestOK = ok
		res.ConfigTestOutput = out
	}

	if res.Running {
		res.ListenPorts = detectNginxListenPorts(prof.ConfPath, activeDirs...)
		if prof.StatusURL != "" {
			if active, total, raw, err := fetchNginxStubStatus(prof.StatusURL); err == nil {
				res.ActiveConnections = &active
				res.RequestsTotal = &total
				res.StubStatusRaw = raw
			}
		}
	}

	return res, nil
}

func (s *HostNginxService) SaveProfile(req request.HostNginxProfileReq) (*response.HostNginxOverview, error) {
	if strings.TrimSpace(req.BinaryPath) != "" && !fileExistsNonDir(strings.TrimSpace(req.BinaryPath)) {
		return nil, fmt.Errorf("nginx binary %q does not exist", req.BinaryPath)
	}
	if strings.TrimSpace(req.ConfPath) != "" && !fileExistsNonDir(strings.TrimSpace(req.ConfPath)) {
		return nil, fmt.Errorf("nginx config %q does not exist", req.ConfPath)
	}
	updates := map[string]string{
		constant.HostNginxBinaryPathKey:  strings.TrimSpace(req.BinaryPath),
		constant.HostNginxConfPathKey:    strings.TrimSpace(req.ConfPath),
		constant.HostNginxConfDDirKey:    strings.TrimSpace(req.ConfDDir),
		constant.HostNginxLogDirKey:      strings.TrimSpace(req.LogDir),
		constant.HostNginxServiceNameKey: strings.TrimSpace(req.ServiceName),
		constant.HostNginxPidPathKey:     strings.TrimSpace(req.PidPath),
		constant.HostNginxStatusURLKey:   strings.TrimSpace(req.StatusURL),
	}
	if err := settingRepo.UpdateValues(updates); err != nil {
		return nil, err
	}
	return s.GetOverview()
}

func (s *HostNginxService) Install(req request.HostNginxInstallReq) error {
	if req.Method == "adopt" {
		bin := strings.TrimSpace(req.BinaryPath)
		if bin == "" {
			prof := resolveHostNginxProfile()
			bin = prof.BinaryPath
		}
		if bin == "" || !fileExistsNonDir(bin) {
			return fmt.Errorf("valid nginx binary path is required to adopt custom installation")
		}
		serviceName := strings.TrimSpace(req.ServiceName)
		if serviceName == "" {
			serviceName = "nginx"
		}
		if _, err := s.SaveProfile(request.HostNginxProfileReq{
			BinaryPath:  bin,
			ConfPath:    req.ConfPath,
			ConfDDir:    req.ConfDDir,
			LogDir:      req.LogDir,
			ServiceName: serviceName,
		}); err != nil {
			return err
		}
		prof := resolveHostNginxProfile()
		if prof.ConfDDir != "" {
			_ = os.MkdirAll(prof.ConfDDir, constant.DirPerm)
		}
		if prof.LogDir != "" {
			_ = os.MkdirAll(prof.LogDir, constant.DirPerm)
		}
		if req.CreateUnit {
			exist, _ := controller.CheckExist(serviceName)
			if !exist {
				unitName := strings.TrimSuffix(serviceName, ".service") + ".service"
				unitPath := filepath.Join("/etc/systemd/system", unitName)
				unitContent := renderHostNginxSystemdUnit(prof.BinaryPath, prof.ConfPath, prof.PidPath)
				if err := os.WriteFile(unitPath, []byte(unitContent), 0644); err != nil {
					return err
				}
				_ = controller.Reload()
			}
		}
		if req.AutoStart {
			_ = controller.Handle("enable", serviceName)
			_, _ = s.Operate(request.HostNginxOperateReq{Operate: "start"})
		}
		return nil
	}

	installTask, err := task.NewTaskWithOps("nginx", task.TaskInstall, task.TaskScopeApp, req.TaskID, 0)
	if err != nil {
		return err
	}
	installTask.AddSubTaskWithOps("Install Host Nginx", func(t *task.Task) error {
		pkgCmd, args, err := detectNginxPackageInstallCommand()
		if err != nil {
			return err
		}
		t.Logf("Running package installation: %s %s", pkgCmd, strings.Join(args, " "))
		cmd := exec.CommandContext(t.TaskCtx, pkgCmd, args...)
		out, err := cmd.CombinedOutput()
		if len(out) > 0 {
			t.Log(string(out))
		}
		if err != nil {
			return fmt.Errorf("install nginx failed: %w", err)
		}

		prof := resolveHostNginxProfile()
		if prof.ConfDDir != "" {
			_ = os.MkdirAll(prof.ConfDDir, constant.DirPerm)
		}
		if prof.LogDir != "" {
			_ = os.MkdirAll(prof.LogDir, constant.DirPerm)
		}
		if prof.ConfPath != "" && prof.ConfDDir != "" {
			_ = ensureNginxConfDInclude(prof.ConfPath, prof.ConfDDir)
		}
		svc := prof.ServiceName
		if svc == "" {
			svc = "nginx"
		}
		if req.AutoStart {
			_ = controller.Handle("enable", svc)
		}
		if err := controller.HandleStart(svc); err != nil {
			t.Logf("start %s warning: %v", svc, err)
		}
		t.Logf("Host Nginx installed successfully (%s)", prof.BinaryPath)
		return nil
	}, nil, 0, 15*time.Minute)

	go func() {
		_ = installTask.Execute()
	}()
	return nil
}

func (s *HostNginxService) Operate(req request.HostNginxOperateReq) (*response.HostNginxOperateRes, error) {
	prof := resolveHostNginxProfile()
	if prof.BinaryPath == "" {
		return nil, fmt.Errorf("host nginx binary not found")
	}

	switch req.Operate {
	case "test":
		ok, out := testHostNginxConfig(prof.BinaryPath, prof.ConfPath)
		return &response.HostNginxOperateRes{Success: ok, Output: out}, nil
	case "reload":
		if ok, out := testHostNginxConfig(prof.BinaryPath, prof.ConfPath); !ok {
			return &response.HostNginxOperateRes{Success: false, Output: out}, fmt.Errorf("nginx config test failed: %s", out)
		}
		if exist, _ := controller.CheckExist(prof.ServiceName); exist {
			if err := controller.Handle("reload", prof.ServiceName); err != nil {
				return nil, err
			}
			return &response.HostNginxOperateRes{Success: true, Output: "reloaded via service manager"}, nil
		}
		out, err := exec.Command(prof.BinaryPath, "-c", prof.ConfPath, "-s", "reload").CombinedOutput()
		if err != nil {
			return nil, fmt.Errorf("nginx reload failed: %v (%s)", err, strings.TrimSpace(string(out)))
		}
		return &response.HostNginxOperateRes{Success: true, Output: strings.TrimSpace(string(out))}, nil
	case "start":
		if ok, out := testHostNginxConfig(prof.BinaryPath, prof.ConfPath); !ok {
			return &response.HostNginxOperateRes{Success: false, Output: out}, fmt.Errorf("nginx config test failed: %s", out)
		}
		if exist, _ := controller.CheckExist(prof.ServiceName); exist {
			if err := controller.HandleStart(prof.ServiceName); err != nil {
				return nil, err
			}
			return &response.HostNginxOperateRes{Success: true, Output: "started via service manager"}, nil
		}
		out, err := exec.Command(prof.BinaryPath, "-c", prof.ConfPath).CombinedOutput()
		if err != nil {
			return nil, fmt.Errorf("nginx start failed: %v (%s)", err, strings.TrimSpace(string(out)))
		}
		return &response.HostNginxOperateRes{Success: true, Output: strings.TrimSpace(string(out))}, nil
	case "stop":
		if exist, _ := controller.CheckExist(prof.ServiceName); exist {
			if err := controller.HandleStop(prof.ServiceName); err != nil {
				return nil, err
			}
			return &response.HostNginxOperateRes{Success: true, Output: "stopped via service manager"}, nil
		}
		out, err := exec.Command(prof.BinaryPath, "-c", prof.ConfPath, "-s", "stop").CombinedOutput()
		if err != nil {
			return nil, fmt.Errorf("nginx stop failed: %v (%s)", err, strings.TrimSpace(string(out)))
		}
		return &response.HostNginxOperateRes{Success: true, Output: strings.TrimSpace(string(out))}, nil
	case "restart":
		if ok, out := testHostNginxConfig(prof.BinaryPath, prof.ConfPath); !ok {
			return &response.HostNginxOperateRes{Success: false, Output: out}, fmt.Errorf("nginx config test failed: %s", out)
		}
		if exist, _ := controller.CheckExist(prof.ServiceName); exist {
			if err := controller.HandleRestart(prof.ServiceName); err != nil {
				return nil, err
			}
			return &response.HostNginxOperateRes{Success: true, Output: "restarted via service manager"}, nil
		}
		_, _ = exec.Command(prof.BinaryPath, "-c", prof.ConfPath, "-s", "stop").CombinedOutput()
		time.Sleep(300 * time.Millisecond)
		out, err := exec.Command(prof.BinaryPath, "-c", prof.ConfPath).CombinedOutput()
		if err != nil {
			return nil, fmt.Errorf("nginx restart failed: %v (%s)", err, strings.TrimSpace(string(out)))
		}
		return &response.HostNginxOperateRes{Success: true, Output: strings.TrimSpace(string(out))}, nil
	case "enable", "disable":
		if err := controller.Handle(req.Operate, prof.ServiceName); err != nil {
			return nil, err
		}
		return &response.HostNginxOperateRes{Success: true, Output: req.Operate + " succeeded"}, nil
	default:
		return nil, fmt.Errorf("unsupported nginx operate %q", req.Operate)
	}
}

func (s *HostNginxService) GetMainConfig() (string, error) {
	prof := resolveHostNginxProfile()
	if prof.ConfPath == "" {
		return "", fmt.Errorf("nginx.conf path not configured or detected")
	}
	raw, err := os.ReadFile(prof.ConfPath)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func (s *HostNginxService) SaveMainConfig(req request.HostNginxConfUpdateReq) error {
	prof := resolveHostNginxProfile()
	if prof.ConfPath == "" {
		return fmt.Errorf("nginx.conf path not configured")
	}
	if req.Backup {
		_, _ = createHostNginxSnapshot(prof, "Auto backup before saving nginx.conf")
	}
	if err := writeHostNginxConfigSafely(prof, prof.ConfPath, req.Content, req.Reload); err != nil {
		return err
	}
	return nil
}

func (s *HostNginxService) GetPerfConfig() (*response.HostNginxPerfConfig, error) {
	content, err := s.GetMainConfig()
	if err != nil {
		return nil, err
	}
	return parseHostNginxPerfConfig(content)
}

func (s *HostNginxService) SavePerfConfig(req request.HostNginxPerfUpdateReq) error {
	prof := resolveHostNginxProfile()
	if prof.ConfPath == "" {
		return fmt.Errorf("nginx.conf path not configured")
	}
	raw, err := os.ReadFile(prof.ConfPath)
	if err != nil {
		return err
	}
	updated, err := applyHostNginxPerfConfig(string(raw), req)
	if err != nil {
		return err
	}
	_, _ = createHostNginxSnapshot(prof, "Auto backup before tuning performance parameters")
	return writeHostNginxConfigSafely(prof, prof.ConfPath, updated, true)
}

func (s *HostNginxService) ListSites() ([]response.HostNginxSiteItem, error) {
	prof := resolveHostNginxProfile()
	return listAllHostNginxSites(prof), nil
}

func hostNginxSSLPathsForRecord(prof hostNginxProfile, sslItem *model.WebsiteSSL) (string, string) {
	baseDir := "/etc/nginx"
	if prof.ConfPath != "" {
		baseDir = filepath.Dir(prof.ConfPath)
	} else if prof.ConfDDir != "" {
		baseDir = filepath.Dir(prof.ConfDDir)
	}
	sslDir := filepath.Join(baseDir, "ssl")
	safeDom := sanitizeSiteFileBase(sslItem.PrimaryDomain)
	if safeDom == "" {
		safeDom = fmt.Sprintf("cert-%d", sslItem.ID)
	}
	certPath := filepath.Join(sslDir, fmt.Sprintf("%s-%d.pem", safeDom, sslItem.ID))
	keyPath := filepath.Join(sslDir, fmt.Sprintf("%s-%d.key", safeDom, sslItem.ID))
	return certPath, keyPath
}

func materializeWebsiteSSLForHostNginx(prof hostNginxProfile, sslID uint) (string, string, error) {
	sslItem, err := websiteSSLRepo.GetFirst(repo.WithByID(sslID))
	if err != nil {
		return "", "", fmt.Errorf("selected SSL certificate (id=%d) not found", sslID)
	}
	if strings.TrimSpace(sslItem.Pem) == "" || strings.TrimSpace(sslItem.PrivateKey) == "" {
		if strings.TrimSpace(sslItem.CertPath) != "" && strings.TrimSpace(sslItem.PrivateKeyPath) != "" &&
			fileExistsNonDir(sslItem.CertPath) && fileExistsNonDir(sslItem.PrivateKeyPath) {
			return sslItem.CertPath, sslItem.PrivateKeyPath, nil
		}
		return "", "", fmt.Errorf("selected SSL certificate %q has empty PEM or private key content", sslItem.PrimaryDomain)
	}
	certPath, keyPath := hostNginxSSLPathsForRecord(prof, sslItem)
	if err := os.MkdirAll(filepath.Dir(certPath), constant.DirPerm); err != nil {
		return "", "", err
	}
	if err := os.WriteFile(certPath, []byte(sslItem.Pem), 0644); err != nil {
		return "", "", err
	}
	if err := os.WriteFile(keyPath, []byte(sslItem.PrivateKey), 0600); err != nil {
		return "", "", err
	}
	return certPath, keyPath, nil
}

func SyncWebsiteSSLToHostNginx(sslItem *model.WebsiteSSL) error {
	if sslItem == nil || sslItem.ID == 0 {
		return nil
	}
	prof := resolveHostNginxProfile()
	return syncWebsiteSSLToHostNginxProfile(prof, sslItem)
}

func syncWebsiteSSLToHostNginxProfile(prof hostNginxProfile, sslItem *model.WebsiteSSL) error {
	if sslItem == nil || sslItem.ID == 0 {
		return nil
	}
	if strings.TrimSpace(sslItem.Pem) == "" || strings.TrimSpace(sslItem.PrivateKey) == "" {
		return nil
	}
	if prof.BinaryPath == "" && prof.ConfPath == "" && prof.ConfDDir == "" {
		return nil
	}
	certPath, keyPath := hostNginxSSLPathsForRecord(prof, sslItem)
	if !fileExistsNonDir(certPath) && !fileExistsNonDir(keyPath) && !hostNginxSitesReferencePath(prof, certPath) {
		return nil
	}
	oldCert, errCert := os.ReadFile(certPath)
	oldKey, errKey := os.ReadFile(keyPath)
	if errCert == nil && errKey == nil && string(oldCert) == sslItem.Pem && string(oldKey) == sslItem.PrivateKey {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(certPath), constant.DirPerm); err != nil {
		return err
	}
	if err := os.WriteFile(certPath, []byte(sslItem.Pem), 0644); err != nil {
		return err
	}
	if err := os.WriteFile(keyPath, []byte(sslItem.PrivateKey), 0600); err != nil {
		if errCert == nil {
			_ = os.WriteFile(certPath, oldCert, 0644)
		}
		return err
	}
	if prof.BinaryPath != "" && prof.ConfPath != "" && fileExistsNonDir(prof.ConfPath) {
		if ok, out := testHostNginxConfig(prof.BinaryPath, prof.ConfPath); !ok {
			if errCert == nil {
				_ = os.WriteFile(certPath, oldCert, 0644)
			}
			if errKey == nil {
				_ = os.WriteFile(keyPath, oldKey, 0600)
			}
			return fmt.Errorf("nginx -t failed after SSL sync (reverted): %s", out)
		}
		running := false
		if prof.ServiceName != "" {
			if active, _ := controller.CheckActive(prof.ServiceName); active {
				running = true
			}
		}
		if !running && readNginxMasterPID(prof.PidPath) > 0 {
			running = true
		}
		if running {
			if exist, _ := controller.CheckExist(prof.ServiceName); exist {
				return controller.Handle("reload", prof.ServiceName)
			}
			out, err := exec.Command(prof.BinaryPath, "-c", prof.ConfPath, "-s", "reload").CombinedOutput()
			if err != nil {
				return fmt.Errorf("nginx reload failed after SSL sync: %v (%s)", err, strings.TrimSpace(string(out)))
			}
		}
	}
	return nil
}

func (s *HostNginxService) PreviewSite(req request.HostNginxSiteSaveReq) (string, error) {
	if req.Mode == "raw" {
		return req.RawContent, nil
	}
	prof := resolveHostNginxProfile()
	if req.JavaAppID > 0 && strings.TrimSpace(req.ProxyTarget) == "" && len(req.UpstreamServers) == 0 {
		if javaApp, err := javaAppRepo.GetFirst(repo.WithByID(req.JavaAppID)); err == nil && javaApp != nil && javaApp.Port > 0 {
			req.ProxyTarget = fmt.Sprintf("http://127.0.0.1:%d", javaApp.Port)
			if strings.TrimSpace(req.UpstreamName) == "" {
				req.UpstreamName = "java_" + sanitizeUpstreamName(javaApp.Name)
			}
		}
	}
	if req.EnableSSL && req.WebsiteSSLID > 0 {
		if sslItem, err := websiteSSLRepo.GetFirst(repo.WithByID(req.WebsiteSSLID)); err == nil && sslItem != nil {
			certPath, keyPath := hostNginxSSLPathsForRecord(prof, sslItem)
			req.SSLCertPath = certPath
			req.SSLKeyPath = keyPath
		}
	}
	return renderHostNginxSiteConfig(req)
}

func (s *HostNginxService) EnableStubStatus() (*response.HostNginxOverview, error) {
	prof := resolveHostNginxProfile()
	if prof.ConfDDir == "" {
		return nil, fmt.Errorf("nginx conf.d directory is not configured")
	}
	if err := os.MkdirAll(prof.ConfDDir, constant.DirPerm); err != nil {
		return nil, err
	}
	if prof.ConfPath != "" {
		_ = ensureNginxConfDInclude(prof.ConfPath, prof.ConfDDir)
	}
	stubConf := `# Managed by ZhiOps Host Nginx Monitor
server {
    listen 127.0.0.1:18080;
    server_name 127.0.0.1 localhost;

    location = /nginx_status {
        stub_status on;
        access_log off;
        allow 127.0.0.1;
        allow ::1;
        deny all;
    }
}
`
	stubPath := filepath.Join(prof.ConfDDir, "00-zhiops-stub-status.conf")
	if err := writeHostNginxConfigSafely(prof, stubPath, stubConf, true); err != nil {
		return nil, err
	}
	_ = settingRepo.UpdateValues(map[string]string{
		constant.HostNginxStatusURLKey: "http://127.0.0.1:18080/nginx_status",
	})
	return s.GetOverview()
}

func (s *HostNginxService) SaveSite(req request.HostNginxSiteSaveReq) error {
	prof := resolveHostNginxProfile()
	allowedDirs, activeDirs, availableDir := collectHostNginxAllAllowedSiteDirs(prof)

	cleanFilePath := strings.TrimSpace(req.FilePath)
	if cleanFilePath != "" {
		cleanFilePath = filepath.Clean(cleanFilePath)
		if !isWithinAnyStrict(allowedDirs, cleanFilePath) || dirExists(cleanFilePath) {
			return fmt.Errorf("site config file path %q is outside managed nginx site directories", req.FilePath)
		}
		baseName := filepath.Base(cleanFilePath)
		stem := strings.TrimSuffix(strings.TrimSuffix(baseName, ".disabled"), ".conf")
		if !nginxSiteFileNameRe.MatchString(stem) {
			return fmt.Errorf("invalid site config file name %q", baseName)
		}
	} else {
		if prof.ConfDDir == "" {
			return fmt.Errorf("nginx conf.d directory is not configured")
		}
		if err := os.MkdirAll(prof.ConfDDir, constant.DirPerm); err != nil {
			return err
		}
		if prof.ConfPath != "" {
			_ = ensureNginxConfDInclude(prof.ConfPath, prof.ConfDDir)
		}
	}

	content := req.RawContent
	if req.Mode != "raw" {
		if req.JavaAppID > 0 && strings.TrimSpace(req.ProxyTarget) == "" && len(req.UpstreamServers) == 0 {
			javaApp, err := javaAppRepo.GetFirst(repo.WithByID(req.JavaAppID))
			if err != nil {
				return fmt.Errorf("selected Java application not found")
			}
			if javaApp.Port <= 0 {
				return fmt.Errorf("selected Java application %q does not have a listening port configured", javaApp.Name)
			}
			req.ProxyTarget = fmt.Sprintf("http://127.0.0.1:%d", javaApp.Port)
			if strings.TrimSpace(req.UpstreamName) == "" {
				req.UpstreamName = "java_" + sanitizeUpstreamName(javaApp.Name)
			}
		}
		if req.EnableSSL && req.WebsiteSSLID > 0 {
			certPath, keyPath, sslErr := materializeWebsiteSSLForHostNginx(prof, req.WebsiteSSLID)
			if sslErr != nil {
				return sslErr
			}
			req.SSLCertPath = certPath
			req.SSLKeyPath = keyPath
		}
		var genErr error
		content, genErr = renderHostNginxSiteConfig(req)
		if genErr != nil {
			return genErr
		}
	}

	if cleanFilePath != "" {
		return s.saveExistingHostNginxSiteFile(prof, cleanFilePath, content, req.Enable, req.Reload, activeDirs, availableDir)
	}

	fileName := strings.TrimSpace(req.FileName)
	if fileName == "" {
		base := strings.TrimSpace(req.ServerName)
		if base == "" {
			base = fmt.Sprintf("site-%d", time.Now().Unix())
		}
		base = strings.Fields(base)[0]
		fileName = sanitizeSiteFileBase(base) + ".conf"
	}
	fileName = strings.TrimSuffix(filepath.Base(fileName), ".disabled")
	if !strings.HasSuffix(fileName, ".conf") {
		fileName += ".conf"
	}
	stem := strings.TrimSuffix(fileName, ".conf")
	if !nginxSiteFileNameRe.MatchString(stem) {
		return fmt.Errorf("invalid site config file name %q", fileName)
	}

	enabledPath := filepath.Join(prof.ConfDDir, fileName)
	disabledPath := enabledPath + ".disabled"

	if !req.Enable {
		if err := os.WriteFile(disabledPath, []byte(content), 0644); err != nil {
			return err
		}
		_ = os.Remove(enabledPath)
		return nil
	}

	wasDisabled := fileExistsNonDir(disabledPath) && !fileExistsNonDir(enabledPath)
	oldEnabledBytes, _ := os.ReadFile(enabledPath)
	hadEnabled := fileExistsNonDir(enabledPath)

	if err := os.WriteFile(enabledPath, []byte(content), 0644); err != nil {
		return err
	}
	if wasDisabled {
		_ = os.Remove(disabledPath)
	}

	if prof.BinaryPath != "" && prof.ConfPath != "" {
		if ok, out := testHostNginxConfig(prof.BinaryPath, prof.ConfPath); !ok {
			if hadEnabled {
				_ = os.WriteFile(enabledPath, oldEnabledBytes, 0644)
			} else {
				_ = os.Remove(enabledPath)
			}
			if wasDisabled {
				_ = os.WriteFile(disabledPath, []byte(content), 0644)
			}
			return fmt.Errorf("nginx -t failed (reverted): %s", out)
		}
		if req.Reload {
			_, _ = s.Operate(request.HostNginxOperateReq{Operate: "reload"})
		}
	}
	return nil
}

func (s *HostNginxService) saveExistingHostNginxSiteFile(prof hostNginxProfile, targetPath, content string, enable, reload bool, activeDirs []string, availableDir string) error {
	parentDir := filepath.Dir(targetPath)
	if err := os.MkdirAll(parentDir, constant.DirPerm); err != nil {
		return err
	}
	sitesEnabledDir := findHostNginxDirByName(activeDirs, "sites-enabled")
	inSitesAvailable := (availableDir != "" && isWithinDir(availableDir, targetPath)) || filepath.Base(parentDir) == "sites-available"

	linfo, lerr := os.Lstat(targetPath)
	isSymlink := lerr == nil && linfo.Mode()&os.ModeSymlink != 0

	if inSitesAvailable {
		oldBytes, _ := os.ReadFile(targetPath)
		hadOld := fileExistsNonDir(targetPath)
		if err := os.WriteFile(targetPath, []byte(content), 0644); err != nil {
			return err
		}
		baseName := strings.TrimSuffix(filepath.Base(targetPath), ".disabled")
		if sitesEnabledDir != "" {
			linkPath := filepath.Join(sitesEnabledDir, baseName)
			if enable {
				_, linkErr := os.Lstat(linkPath)
				createdLink := false
				if linkErr != nil {
					if err := os.Symlink(targetPath, linkPath); err != nil {
						if hadOld {
							_ = os.WriteFile(targetPath, oldBytes, 0644)
						}
						return err
					}
					createdLink = true
				}
				if prof.BinaryPath != "" && prof.ConfPath != "" {
					if ok, out := testHostNginxConfig(prof.BinaryPath, prof.ConfPath); !ok {
						if createdLink {
							_ = os.Remove(linkPath)
						}
						if hadOld {
							_ = os.WriteFile(targetPath, oldBytes, 0644)
						}
						return fmt.Errorf("nginx -t failed (reverted): %s", out)
					}
					if reload {
						_, _ = s.Operate(request.HostNginxOperateReq{Operate: "reload"})
					}
				}
			} else {
				if lstat, err := os.Lstat(linkPath); err == nil && lstat.Mode()&os.ModeSymlink != 0 {
					_ = os.Remove(linkPath)
					if reload && prof.BinaryPath != "" && prof.ConfPath != "" {
						_, _ = s.Operate(request.HostNginxOperateReq{Operate: "reload"})
					}
				}
			}
		}
		return nil
	}

	if isSymlink {
		oldBytes, _ := os.ReadFile(targetPath)
		linkTarget, _ := os.Readlink(targetPath)
		if err := os.WriteFile(targetPath, []byte(content), 0644); err != nil {
			return err
		}
		if !enable {
			_ = os.Remove(targetPath)
			if prof.BinaryPath != "" && prof.ConfPath != "" {
				if ok, out := testHostNginxConfig(prof.BinaryPath, prof.ConfPath); !ok {
					if linkTarget != "" {
						_ = os.Symlink(linkTarget, targetPath)
					}
					_ = os.WriteFile(targetPath, oldBytes, 0644)
					return fmt.Errorf("nginx -t failed (reverted): %s", out)
				}
				if reload {
					_, _ = s.Operate(request.HostNginxOperateReq{Operate: "reload"})
				}
			}
			return nil
		}
		if prof.BinaryPath != "" && prof.ConfPath != "" {
			if ok, out := testHostNginxConfig(prof.BinaryPath, prof.ConfPath); !ok {
				_ = os.WriteFile(targetPath, oldBytes, 0644)
				return fmt.Errorf("nginx -t failed (reverted): %s", out)
			}
			if reload {
				_, _ = s.Operate(request.HostNginxOperateReq{Operate: "reload"})
			}
		}
		return nil
	}

	// Regular file in conf.d / sites-enabled / vhost (preserve original filename / extensionless name)
	enabledPath := strings.TrimSuffix(targetPath, ".disabled")
	disabledPath := enabledPath + ".disabled"

	if !enable {
		if err := os.WriteFile(disabledPath, []byte(content), 0644); err != nil {
			return err
		}
		_ = os.Remove(enabledPath)
		if reload && prof.BinaryPath != "" && prof.ConfPath != "" {
			_, _ = s.Operate(request.HostNginxOperateReq{Operate: "reload"})
		}
		return nil
	}

	wasDisabled := fileExistsNonDir(disabledPath) && !fileExistsNonDir(enabledPath)
	oldEnabledBytes, _ := os.ReadFile(enabledPath)
	hadEnabled := fileExistsNonDir(enabledPath)

	if err := os.WriteFile(enabledPath, []byte(content), 0644); err != nil {
		return err
	}
	if wasDisabled {
		_ = os.Remove(disabledPath)
	}
	if prof.BinaryPath != "" && prof.ConfPath != "" {
		if ok, out := testHostNginxConfig(prof.BinaryPath, prof.ConfPath); !ok {
			if hadEnabled {
				_ = os.WriteFile(enabledPath, oldEnabledBytes, 0644)
			} else {
				_ = os.Remove(enabledPath)
			}
			if wasDisabled {
				_ = os.WriteFile(disabledPath, []byte(content), 0644)
			}
			return fmt.Errorf("nginx -t failed (reverted): %s", out)
		}
		if reload {
			_, _ = s.Operate(request.HostNginxOperateReq{Operate: "reload"})
		}
	}
	return nil
}

func (s *HostNginxService) ToggleSite(req request.HostNginxSiteToggleReq) error {
	prof := resolveHostNginxProfile()
	targetPath, activeDirs, availableDir, err := resolveExistingHostNginxSiteTarget(prof, req.FileName, req.FilePath)
	if err != nil {
		return err
	}
	sitesEnabledDir := findHostNginxDirByName(activeDirs, "sites-enabled")
	inSitesAvailable := (availableDir != "" && isWithinDir(availableDir, targetPath)) || filepath.Base(filepath.Dir(targetPath)) == "sites-available"

	linfo, lerr := os.Lstat(targetPath)
	isSymlink := lerr == nil && linfo.Mode()&os.ModeSymlink != 0

	if req.Enable {
		if inSitesAvailable && sitesEnabledDir != "" {
			if lerr != nil {
				return fmt.Errorf("site config %q not found", req.FileName)
			}
			baseName := strings.TrimSuffix(filepath.Base(targetPath), ".disabled")
			linkPath := filepath.Join(sitesEnabledDir, baseName)
			if _, err := os.Lstat(linkPath); err == nil {
				return nil
			}
			if err := os.Symlink(targetPath, linkPath); err != nil {
				return err
			}
			if prof.BinaryPath != "" && prof.ConfPath != "" {
				if ok, out := testHostNginxConfig(prof.BinaryPath, prof.ConfPath); !ok {
					_ = os.Remove(linkPath)
					return fmt.Errorf("nginx -t failed (reverted): %s", out)
				}
				_, _ = s.Operate(request.HostNginxOperateReq{Operate: "reload"})
			}
			return nil
		}

		enabledPath := strings.TrimSuffix(targetPath, ".disabled")
		disabledPath := enabledPath + ".disabled"
		if fileExistsNonDir(enabledPath) {
			return nil
		}
		if !fileExistsNonDir(disabledPath) {
			return fmt.Errorf("site config %q not found", req.FileName)
		}
		if err := os.Rename(disabledPath, enabledPath); err != nil {
			return err
		}
		if prof.BinaryPath != "" && prof.ConfPath != "" {
			if ok, out := testHostNginxConfig(prof.BinaryPath, prof.ConfPath); !ok {
				_ = os.Rename(enabledPath, disabledPath)
				return fmt.Errorf("nginx -t failed (reverted): %s", out)
			}
			_, _ = s.Operate(request.HostNginxOperateReq{Operate: "reload"})
		}
		return nil
	}

	// Disable
	if inSitesAvailable {
		return nil
	}
	if isSymlink {
		resolved, resErr := filepath.EvalSymlinks(targetPath)
		if resErr == nil && fileExistsNonDir(resolved) && (availableDir == "" || isWithinDir(availableDir, resolved) || filepath.Dir(resolved) != filepath.Dir(targetPath)) {
			linkTarget, _ := os.Readlink(targetPath)
			if err := os.Remove(targetPath); err != nil {
				return err
			}
			if prof.BinaryPath != "" && prof.ConfPath != "" {
				if ok, out := testHostNginxConfig(prof.BinaryPath, prof.ConfPath); !ok {
					if linkTarget != "" {
						_ = os.Symlink(linkTarget, targetPath)
					}
					return fmt.Errorf("nginx -t failed (reverted): %s", out)
				}
				_, _ = s.Operate(request.HostNginxOperateReq{Operate: "reload"})
			}
			return nil
		}
	}

	enabledPath := strings.TrimSuffix(targetPath, ".disabled")
	disabledPath := enabledPath + ".disabled"
	if fileExistsNonDir(disabledPath) {
		return nil
	}
	if !fileExistsNonDir(enabledPath) {
		return fmt.Errorf("site config %q not found", req.FileName)
	}
	if err := os.Rename(enabledPath, disabledPath); err != nil {
		return err
	}
	if prof.BinaryPath != "" && prof.ConfPath != "" {
		if ok, out := testHostNginxConfig(prof.BinaryPath, prof.ConfPath); !ok {
			_ = os.Rename(disabledPath, enabledPath)
			return fmt.Errorf("nginx -t failed (reverted): %s", out)
		}
		_, _ = s.Operate(request.HostNginxOperateReq{Operate: "reload"})
	}
	return nil
}

func (s *HostNginxService) DeleteSite(req request.HostNginxSiteDeleteReq) error {
	prof := resolveHostNginxProfile()
	target, _, availableDir, err := resolveExistingHostNginxSiteTarget(prof, req.FileName, req.FilePath)
	if err != nil {
		return err
	}
	_, _ = createHostNginxSnapshot(prof, "Auto backup before deleting site "+filepath.Base(target))

	linfo, lerr := os.Lstat(target)
	if lerr != nil {
		return lerr
	}
	isSymlink := linfo.Mode()&os.ModeSymlink != 0
	var linkTarget string
	var oldContent []byte
	if isSymlink {
		linkTarget, _ = os.Readlink(target)
	} else {
		oldContent, err = os.ReadFile(target)
		if err != nil {
			return err
		}
	}

	if err := os.Remove(target); err != nil {
		return err
	}

	inSitesAvailable := (availableDir != "" && isWithinDir(availableDir, target)) || filepath.Base(filepath.Dir(target)) == "sites-available"
	isDisabledFile := strings.HasSuffix(filepath.Base(target), ".disabled")
	if !inSitesAvailable && !isDisabledFile && prof.BinaryPath != "" && prof.ConfPath != "" {
		if ok, out := testHostNginxConfig(prof.BinaryPath, prof.ConfPath); !ok {
			if isSymlink && linkTarget != "" {
				_ = os.Symlink(linkTarget, target)
			} else if !isSymlink {
				_ = os.WriteFile(target, oldContent, 0644)
			}
			return fmt.Errorf("nginx -t failed after delete (restored): %s", out)
		}
		_, _ = s.Operate(request.HostNginxOperateReq{Operate: "reload"})
	}
	return nil
}

func (s *HostNginxService) ListSnapshots() ([]response.HostNginxSnapshotItem, error) {
	return listHostNginxSnapshotsDir(hostNginxSnapshotsDir()), nil
}

func (s *HostNginxService) CreateSnapshot(req request.HostNginxSnapshotCreateReq) (*response.HostNginxSnapshotItem, error) {
	prof := resolveHostNginxProfile()
	return createHostNginxSnapshot(prof, req.Note)
}

func (s *HostNginxService) RestoreSnapshot(req request.HostNginxSnapshotReq) error {
	prof := resolveHostNginxProfile()
	snapDir := filepath.Join(hostNginxSnapshotsDir(), filepath.Base(req.SnapshotID))
	if !fileExistsNonDir(filepath.Join(snapDir, "meta.json")) {
		return fmt.Errorf("snapshot %q not found", req.SnapshotID)
	}
	// Safety backup of current config before restoring
	safety, _ := createHostNginxSnapshot(prof, "Pre-restore safety backup")

	if err := restoreHostNginxSnapshotFromDir(prof, snapDir); err != nil {
		return err
	}
	if prof.BinaryPath != "" && prof.ConfPath != "" {
		if ok, out := testHostNginxConfig(prof.BinaryPath, prof.ConfPath); !ok {
			if safety != nil {
				_ = restoreHostNginxSnapshotFromDir(prof, filepath.Join(hostNginxSnapshotsDir(), safety.SnapshotID))
			}
			return fmt.Errorf("restored config failed nginx -t (reverted): %s", out)
		}
		_, _ = s.Operate(request.HostNginxOperateReq{Operate: "reload"})
	}
	return nil
}

func (s *HostNginxService) DeleteSnapshot(req request.HostNginxSnapshotReq) error {
	base := hostNginxSnapshotsDir()
	target := filepath.Join(base, filepath.Base(req.SnapshotID))
	if !isWithinDir(base, target) {
		return fmt.Errorf("invalid snapshot ID")
	}
	return os.RemoveAll(target)
}

func (s *HostNginxService) TailLogs(req request.HostNginxLogReq) (*response.HostNginxLogRes, error) {
	prof := resolveHostNginxProfile()
	lines := req.Lines
	if lines <= 0 || lines > 2000 {
		lines = 200
	}
	logPath := strings.TrimSpace(req.Path)
	if logPath == "" {
		logDir := prof.LogDir
		if logDir == "" {
			logDir = "/var/log/nginx"
		}
		if req.Type == "error" {
			logPath = filepath.Join(logDir, "error.log")
		} else {
			logPath = filepath.Join(logDir, "access.log")
		}
	}
	content, err := tailFileLines(logPath, lines)
	if err != nil {
		if os.IsNotExist(err) {
			return &response.HostNginxLogRes{Path: logPath, Content: ""}, nil
		}
		return nil, err
	}
	if filter := strings.TrimSpace(req.Filter); filter != "" {
		lowFilter := strings.ToLower(filter)
		var matched []string
		for _, line := range strings.Split(content, "\n") {
			if strings.Contains(strings.ToLower(line), lowFilter) {
				matched = append(matched, line)
			}
		}
		content = strings.Join(matched, "\n")
	}
	return &response.HostNginxLogRes{
		Path:    logPath,
		Content: content,
	}, nil
}

func getHostNginxSettingValue(key string) string {
	item, err := settingRepo.Get(settingRepo.WithByKey(key))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(item.Value)
}

func resolveHostNginxProfile() hostNginxProfile {
	prof := hostNginxProfile{
		BinaryPath:  getHostNginxSettingValue(constant.HostNginxBinaryPathKey),
		ConfPath:    getHostNginxSettingValue(constant.HostNginxConfPathKey),
		ConfDDir:    getHostNginxSettingValue(constant.HostNginxConfDDirKey),
		LogDir:      getHostNginxSettingValue(constant.HostNginxLogDirKey),
		ServiceName: getHostNginxSettingValue(constant.HostNginxServiceNameKey),
		PidPath:     getHostNginxSettingValue(constant.HostNginxPidPathKey),
		StatusURL:   getHostNginxSettingValue(constant.HostNginxStatusURLKey),
	}
	if prof.ServiceName == "" {
		prof.ServiceName = "nginx"
	}

	candidates := collectNginxBinaryCandidates()
	prof.Candidates = candidates
	if prof.BinaryPath == "" && len(candidates) > 0 {
		prof.BinaryPath = candidates[0]
	}

	if prof.BinaryPath != "" {
		ver, args, confPath, pidPath, errLogPath, httpLogPath := inspectNginxBinary(prof.BinaryPath)
		prof.Version = ver
		prof.CompiledArgs = args
		if prof.ConfPath == "" {
			if confPath != "" && fileExistsNonDir(confPath) {
				prof.ConfPath = confPath
			} else {
				for _, fallback := range []string{"/etc/nginx/nginx.conf", "/usr/local/nginx/conf/nginx.conf", "/opt/nginx/conf/nginx.conf"} {
					if fileExistsNonDir(fallback) {
						prof.ConfPath = fallback
						break
					}
				}
			}
		}
		if prof.PidPath == "" {
			if pidPath != "" {
				prof.PidPath = pidPath
			} else {
				for _, p := range []string{"/run/nginx.pid", "/var/run/nginx.pid", "/usr/local/nginx/logs/nginx.pid"} {
					if fileExistsNonDir(p) {
						prof.PidPath = p
						break
					}
				}
				if prof.PidPath == "" {
					prof.PidPath = "/run/nginx.pid"
				}
			}
		}
		if prof.LogDir == "" {
			if httpLogPath != "" {
				prof.LogDir = filepath.Dir(httpLogPath)
			} else if errLogPath != "" {
				prof.LogDir = filepath.Dir(errLogPath)
			} else if dirExists("/var/log/nginx") {
				prof.LogDir = "/var/log/nginx"
			} else if prof.ConfPath != "" {
				prof.LogDir = filepath.Join(filepath.Dir(filepath.Dir(prof.ConfPath)), "logs")
			}
		}
	}

	if prof.ConfDDir == "" && prof.ConfPath != "" {
		confBase := filepath.Dir(prof.ConfPath)
		for _, candidate := range []string{
			filepath.Join(confBase, "conf.d"),
			filepath.Join(confBase, "sites-enabled"),
			filepath.Join(confBase, "vhost"),
		} {
			if dirExists(candidate) {
				prof.ConfDDir = candidate
				break
			}
		}
		if prof.ConfDDir == "" {
			prof.ConfDDir = filepath.Join(confBase, "conf.d")
		}
	}

	return prof
}

func collectNginxBinaryCandidates() []string {
	var raw []string
	if p, err := exec.LookPath("nginx"); err == nil {
		raw = append(raw, p)
	}
	raw = append(raw,
		"/usr/sbin/nginx",
		"/usr/bin/nginx",
		"/usr/local/nginx/sbin/nginx",
		"/usr/local/sbin/nginx",
		"/opt/nginx/sbin/nginx",
	)
	seen := make(map[string]struct{})
	var out []string
	for _, item := range raw {
		clean := filepath.Clean(item)
		if !fileExistsNonDir(clean) {
			continue
		}
		if _, ok := seen[clean]; ok {
			continue
		}
		seen[clean] = struct{}{}
		out = append(out, clean)
	}
	return out
}

func inspectNginxBinary(binPath string) (version, compiledArgs, confPath, pidPath, errorLogPath, httpLogPath string) {
	out, err := exec.Command(binPath, "-V").CombinedOutput()
	if err != nil && len(out) == 0 {
		return "", "", "", "", "", ""
	}
	return parseNginxVOutput(string(out))
}

func parseNginxVOutput(raw string) (version, compiledArgs, confPath, pidPath, errorLogPath, httpLogPath string) {
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "nginx version:") {
			version = strings.TrimSpace(strings.TrimPrefix(trim, "nginx version:"))
		} else if strings.HasPrefix(trim, "configure arguments:") {
			compiledArgs = strings.TrimSpace(strings.TrimPrefix(trim, "configure arguments:"))
		}
	}
	for _, token := range strings.Fields(compiledArgs) {
		switch {
		case strings.HasPrefix(token, "--conf-path="):
			confPath = strings.TrimPrefix(token, "--conf-path=")
		case strings.HasPrefix(token, "--pid-path="):
			pidPath = strings.TrimPrefix(token, "--pid-path=")
		case strings.HasPrefix(token, "--error-log-path="):
			errorLogPath = strings.TrimPrefix(token, "--error-log-path=")
		case strings.HasPrefix(token, "--http-log-path="):
			httpLogPath = strings.TrimPrefix(token, "--http-log-path=")
		}
	}
	return version, compiledArgs, confPath, pidPath, errorLogPath, httpLogPath
}

func testHostNginxConfig(binPath, confPath string) (bool, string) {
	args := []string{"-t"}
	if confPath != "" {
		args = append(args, "-c", confPath)
	}
	out, err := exec.Command(binPath, args...).CombinedOutput()
	return err == nil, strings.TrimSpace(string(out))
}

func writeHostNginxConfigSafely(prof hostNginxProfile, filePath, newContent string, reload bool) error {
	oldBytes, _ := os.ReadFile(filePath)
	hadOld := fileExistsNonDir(filePath)
	if err := os.MkdirAll(filepath.Dir(filePath), constant.DirPerm); err != nil {
		return err
	}
	if err := os.WriteFile(filePath, []byte(newContent), 0644); err != nil {
		return err
	}
	if prof.BinaryPath != "" && prof.ConfPath != "" {
		if ok, out := testHostNginxConfig(prof.BinaryPath, prof.ConfPath); !ok {
			if hadOld {
				_ = os.WriteFile(filePath, oldBytes, 0644)
			} else {
				_ = os.Remove(filePath)
			}
			return fmt.Errorf("nginx -t validation failed (reverted): %s", out)
		}
		if reload {
			if exist, _ := controller.CheckExist(prof.ServiceName); exist {
				return controller.Handle("reload", prof.ServiceName)
			}
			if readNginxMasterPID(prof.PidPath) > 0 {
				out, err := exec.Command(prof.BinaryPath, "-c", prof.ConfPath, "-s", "reload").CombinedOutput()
				if err != nil {
					return fmt.Errorf("nginx reload failed: %v (%s)", err, strings.TrimSpace(string(out)))
				}
			}
		}
	}
	return nil
}

func parseHostNginxPerfConfig(content string) (*response.HostNginxPerfConfig, error) {
	cfg, err := parseUserNginxConfig(content)
	if err != nil {
		return nil, err
	}
	res := &response.HostNginxPerfConfig{
		WorkerProcesses:     "auto",
		WorkerConnections:   1024,
		KeepaliveTimeout:    "65s",
		ClientMaxBodySize:   "1m",
		ServerTokens:        "on",
		Gzip:                "off",
		GzipCompLevel:       1,
		GzipMinLength:       "20",
		ProxyConnectTimeout: "60s",
		ProxySendTimeout:    "60s",
		ProxyReadTimeout:    "60s",
	}

	for _, dir := range cfg.GetDirectives() {
		if dir.GetName() == "worker_processes" && len(dir.GetParameters()) > 0 {
			res.WorkerProcesses = dir.GetParameters()[0]
		}
		if dir.GetName() == "events" && dir.GetBlock() != nil {
			for _, sub := range dir.GetBlock().GetDirectives() {
				if sub.GetName() == "worker_connections" && len(sub.GetParameters()) > 0 {
					if v, convErr := strconv.Atoi(sub.GetParameters()[0]); convErr == nil {
						res.WorkerConnections = v
					}
				}
			}
		}
	}
	if httpBlock := cfg.FindHttp(); httpBlock != nil {
		for _, dir := range httpBlock.GetDirectives() {
			params := dir.GetParameters()
			if len(params) == 0 {
				continue
			}
			switch dir.GetName() {
			case "keepalive_timeout":
				res.KeepaliveTimeout = strings.Join(params, " ")
			case "client_max_body_size":
				res.ClientMaxBodySize = params[0]
			case "server_tokens":
				res.ServerTokens = params[0]
			case "gzip":
				res.Gzip = params[0]
			case "gzip_comp_level":
				if v, convErr := strconv.Atoi(params[0]); convErr == nil {
					res.GzipCompLevel = v
				}
			case "gzip_min_length":
				res.GzipMinLength = params[0]
			case "proxy_connect_timeout":
				res.ProxyConnectTimeout = params[0]
			case "proxy_send_timeout":
				res.ProxySendTimeout = params[0]
			case "proxy_read_timeout":
				res.ProxyReadTimeout = params[0]
			}
		}
	}
	return res, nil
}

func applyHostNginxPerfConfig(content string, req request.HostNginxPerfUpdateReq) (string, error) {
	cfg, err := parseUserNginxConfig(content)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(req.WorkerProcesses) != "" {
		cfg.UpdateDirective("worker_processes", []string{strings.TrimSpace(req.WorkerProcesses)})
	}
	if req.WorkerConnections > 0 {
		for _, dir := range cfg.GetDirectives() {
			if dir.GetName() == "events" && dir.GetBlock() != nil {
				if eventsBlk, ok := dir.GetBlock().(components.IBlock); ok {
					eventsBlk.UpdateDirective("worker_connections", []string{strconv.Itoa(req.WorkerConnections)})
				}
			}
		}
	}
	httpBlock := cfg.FindHttp()
	if httpBlock == nil {
		return "", fmt.Errorf("http block not found in nginx.conf")
	}
	if strings.TrimSpace(req.KeepaliveTimeout) != "" {
		httpBlock.UpdateDirective("keepalive_timeout", strings.Fields(req.KeepaliveTimeout))
	}
	if strings.TrimSpace(req.ClientMaxBodySize) != "" {
		httpBlock.UpdateDirective("client_max_body_size", []string{strings.TrimSpace(req.ClientMaxBodySize)})
	}
	if req.ServerTokens == "on" || req.ServerTokens == "off" {
		httpBlock.UpdateDirective("server_tokens", []string{req.ServerTokens})
	}
	if req.Gzip == "on" || req.Gzip == "off" {
		httpBlock.UpdateDirective("gzip", []string{req.Gzip})
	}
	if req.GzipCompLevel >= 1 && req.GzipCompLevel <= 9 {
		httpBlock.UpdateDirective("gzip_comp_level", []string{strconv.Itoa(req.GzipCompLevel)})
	}
	if strings.TrimSpace(req.GzipMinLength) != "" {
		httpBlock.UpdateDirective("gzip_min_length", []string{strings.TrimSpace(req.GzipMinLength)})
	}
	if strings.TrimSpace(req.ProxyConnectTimeout) != "" {
		httpBlock.UpdateDirective("proxy_connect_timeout", []string{strings.TrimSpace(req.ProxyConnectTimeout)})
	}
	if strings.TrimSpace(req.ProxySendTimeout) != "" {
		httpBlock.UpdateDirective("proxy_send_timeout", []string{strings.TrimSpace(req.ProxySendTimeout)})
	}
	if strings.TrimSpace(req.ProxyReadTimeout) != "" {
		httpBlock.UpdateDirective("proxy_read_timeout", []string{strings.TrimSpace(req.ProxyReadTimeout)})
	}
	return nginx.DumpConfig(cfg, nginx.IndentedStyle), nil
}

func renderHostNginxSiteConfig(req request.HostNginxSiteSaveReq) (string, error) {
	serverName := strings.TrimSpace(req.ServerName)
	if serverName == "" {
		serverName = "_"
	}
	listenPort := req.ListenPort
	if listenPort <= 0 {
		listenPort = 80
	}
	sslPort := req.SSLPort
	if sslPort <= 0 {
		sslPort = 443
	}

	var b strings.Builder
	b.WriteString("# Managed by ZhiOps Host Nginx Manager\n")

	upstreamName := sanitizeUpstreamName(req.UpstreamName)
	useUpstream := req.Mode == "proxy" && len(req.UpstreamServers) > 0
	if useUpstream {
		if upstreamName == "" {
			upstreamName = "backend_" + sanitizeUpstreamName(strings.Fields(serverName)[0])
		}
		b.WriteString(fmt.Sprintf("upstream %s {\n", upstreamName))
		if req.LoadBalance == "least_conn" || req.LoadBalance == "ip_hash" {
			b.WriteString(fmt.Sprintf("    %s;\n", req.LoadBalance))
		}
		for _, srv := range req.UpstreamServers {
			addr := strings.TrimSpace(srv.Address)
			if addr == "" {
				continue
			}
			line := fmt.Sprintf("    server %s", addr)
			if srv.Weight > 0 {
				line += fmt.Sprintf(" weight=%d", srv.Weight)
			}
			if srv.Backup {
				line += " backup"
			}
			b.WriteString(line + ";\n")
		}
		b.WriteString("    keepalive 32;\n")
		b.WriteString("}\n\n")
	}

	if req.EnableSSL && req.ForceHTTPS {
		b.WriteString(fmt.Sprintf(`server {
    listen %d;
    listen [::]:%d;
    server_name %s;
    return 301 https://$host$request_uri;
}

`, listenPort, listenPort, serverName))
	}

	b.WriteString("server {\n")
	if req.EnableSSL {
		b.WriteString(fmt.Sprintf("    listen %d ssl;\n", sslPort))
		b.WriteString(fmt.Sprintf("    listen [::]:%d ssl;\n", sslPort))
		if !req.ForceHTTPS {
			b.WriteString(fmt.Sprintf("    listen %d;\n", listenPort))
			b.WriteString(fmt.Sprintf("    listen [::]:%d;\n", listenPort))
		}
	} else {
		b.WriteString(fmt.Sprintf("    listen %d;\n", listenPort))
		b.WriteString(fmt.Sprintf("    listen [::]:%d;\n", listenPort))
	}
	b.WriteString(fmt.Sprintf("    server_name %s;\n", serverName))

	if req.EnableSSL {
		if strings.TrimSpace(req.SSLCertPath) == "" || strings.TrimSpace(req.SSLKeyPath) == "" {
			return "", fmt.Errorf("sslCertPath and sslKeyPath are required when SSL is enabled")
		}
		b.WriteString(fmt.Sprintf("    ssl_certificate %s;\n", strings.TrimSpace(req.SSLCertPath)))
		b.WriteString(fmt.Sprintf("    ssl_certificate_key %s;\n", strings.TrimSpace(req.SSLKeyPath)))
		b.WriteString("    ssl_protocols TLSv1.2 TLSv1.3;\n")
		b.WriteString("    ssl_prefer_server_ciphers on;\n")
	}
	if strings.TrimSpace(req.ClientMaxBodySize) != "" {
		b.WriteString(fmt.Sprintf("    client_max_body_size %s;\n", strings.TrimSpace(req.ClientMaxBodySize)))
	}
	if req.Gzip {
		b.WriteString("    gzip on;\n")
		b.WriteString("    gzip_min_length 1k;\n")
		b.WriteString("    gzip_types text/plain text/css application/json application/javascript text/xml application/xml;\n")
	}
	if strings.TrimSpace(req.AccessLog) != "" {
		b.WriteString(fmt.Sprintf("    access_log %s;\n", strings.TrimSpace(req.AccessLog)))
	}
	if strings.TrimSpace(req.ErrorLog) != "" {
		b.WriteString(fmt.Sprintf("    error_log %s;\n", strings.TrimSpace(req.ErrorLog)))
	}

	if req.Mode == "static" {
		rootDir := strings.TrimSpace(req.RootDir)
		if rootDir == "" {
			return "", fmt.Errorf("rootDir is required for static sites")
		}
		indexFiles := strings.TrimSpace(req.IndexFiles)
		if indexFiles == "" {
			indexFiles = "index.html index.htm"
		}
		b.WriteString(fmt.Sprintf("    root %s;\n", rootDir))
		b.WriteString(fmt.Sprintf("    index %s;\n", indexFiles))
		b.WriteString("\n    location / {\n")
		if req.TryFilesSPA {
			b.WriteString("        try_files $uri $uri/ /index.html;\n")
		} else {
			b.WriteString("        try_files $uri $uri/ =404;\n")
		}
		b.WriteString("    }\n")
	} else {
		proxyPass := strings.TrimSpace(req.ProxyTarget)
		if useUpstream {
			proxyPass = "http://" + upstreamName
		}
		if proxyPass == "" {
			return "", fmt.Errorf("proxyTarget or upstreamServers is required for reverse proxy")
		}
		if !strings.HasPrefix(proxyPass, "http://") && !strings.HasPrefix(proxyPass, "https://") {
			proxyPass = "http://" + proxyPass
		}
		b.WriteString("\n    location / {\n")
		b.WriteString(fmt.Sprintf("        proxy_pass %s;\n", proxyPass))
		b.WriteString("        proxy_http_version 1.1;\n")
		b.WriteString("        proxy_set_header Host $http_host;\n")
		b.WriteString("        proxy_set_header X-Real-IP $remote_addr;\n")
		b.WriteString("        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;\n")
		b.WriteString("        proxy_set_header X-Forwarded-Proto $scheme;\n")
		if req.EnableWebSocket {
			b.WriteString("        proxy_set_header Upgrade $http_upgrade;\n")
			b.WriteString("        proxy_set_header Connection \"upgrade\";\n")
		} else {
			b.WriteString("        proxy_set_header Connection \"\";\n")
		}
		b.WriteString("    }\n")
	}

	if strings.TrimSpace(req.CustomDirectives) != "" {
		b.WriteString("\n")
		for _, line := range strings.Split(strings.ReplaceAll(req.CustomDirectives, "\r\n", "\n"), "\n") {
			if strings.TrimSpace(line) != "" {
				b.WriteString("    " + line + "\n")
			}
		}
	}
	b.WriteString("}\n")
	return b.String(), nil
}

func isIgnoredNginxIncludeTarget(rawPattern string) bool {
	low := strings.ToLower(strings.TrimSpace(rawPattern))
	if low == "" {
		return true
	}
	for _, skip := range []string{
		"mime.types",
		"fastcgi_params",
		"fastcgi.conf",
		"uwsgi_params",
		"scgi_params",
		"proxy_params",
		"koi-utf",
		"koi-win",
		"win-utf",
		"snippets/",
		"modules-enabled/",
		"modules-available/",
		"conf-enabled/",
		"conf-available/",
		"naxsi",
	} {
		if strings.Contains(low, skip) {
			return true
		}
	}
	return false
}

func isHostNginxNonSiteFileName(name string) bool {
	if name == "" || strings.HasPrefix(name, ".") {
		return true
	}
	low := strings.ToLower(name)
	for _, exact := range []string{
		"mime.types", "fastcgi_params", "fastcgi.conf", "uwsgi_params",
		"scgi_params", "proxy_params", "koi-utf", "koi-win", "win-utf",
		"nginx.conf", "nginx.conf.default",
	} {
		if low == exact {
			return true
		}
	}
	for _, suf := range []string{
		".bak", ".orig", ".swp", ".swo", "~", ".rpmnew", ".rpmsave",
		".dpkg-dist", ".dpkg-old", ".dpkg-new", ".tmp", ".backup",
		".md", ".txt", ".log", ".pid", ".pem", ".key", ".crt", ".default",
	} {
		if strings.HasSuffix(low, suf) {
			return true
		}
	}
	return false
}

func classifyHostNginxSiteFile(dirPath, name string, allowExtensionless bool) (isSite bool, enabled bool) {
	if isHostNginxNonSiteFileName(name) {
		return false, false
	}
	if strings.HasSuffix(name, ".conf.disabled") {
		return true, false
	}
	if strings.HasSuffix(name, ".conf") {
		return true, true
	}
	if strings.HasSuffix(name, ".disabled") {
		return allowExtensionless, false
	}
	if allowExtensionless {
		return true, true
	}
	_ = dirPath
	return false, false
}

func collectHostNginxSiteDirs(prof hostNginxProfile) (activeDirs []string, availableDir string) {
	seenActive := make(map[string]struct{})
	addActive := func(dir string) {
		clean := filepath.Clean(strings.TrimSpace(dir))
		if clean == "" || clean == "." || !dirExists(clean) {
			return
		}
		if filepath.Base(clean) == "sites-available" {
			if availableDir == "" {
				availableDir = clean
			}
			return
		}
		if _, ok := seenActive[clean]; ok {
			return
		}
		seenActive[clean] = struct{}{}
		activeDirs = append(activeDirs, clean)
	}

	if prof.ConfDDir != "" {
		addActive(prof.ConfDDir)
	}

	var confBase string
	if prof.ConfPath != "" {
		confBase = filepath.Dir(prof.ConfPath)
		if raw, err := os.ReadFile(prof.ConfPath); err == nil {
			if cfg, parseErr := parseUserNginxConfig(string(raw)); parseErr == nil {
				for _, inc := range cfg.FindDirectives("include") {
					for _, param := range inc.GetParameters() {
						if isIgnoredNginxIncludeTarget(param) {
							continue
						}
						target := param
						if !filepath.IsAbs(target) {
							target = filepath.Join(confBase, target)
						}
						var dir string
						if strings.ContainsAny(target, "*?[") {
							dir = filepath.Dir(target)
						} else if dirExists(target) {
							dir = target
						} else {
							dir = filepath.Dir(target)
						}
						addActive(dir)
					}
				}
			}
		}
	} else if prof.ConfDDir != "" {
		confBase = filepath.Dir(prof.ConfDDir)
	}

	if confBase != "" {
		for _, sub := range []string{"conf.d", "sites-enabled", "vhost", "vhosts"} {
			addActive(filepath.Join(confBase, sub))
		}
		availCandidate := filepath.Join(confBase, "sites-available")
		if availableDir == "" && dirExists(availCandidate) {
			availableDir = availCandidate
		}
	}
	return activeDirs, availableDir
}

func collectHostNginxAllAllowedSiteDirs(prof hostNginxProfile) (allDirs []string, activeDirs []string, availableDir string) {
	activeDirs, availableDir = collectHostNginxSiteDirs(prof)
	seen := make(map[string]struct{})
	addDir := func(d string) {
		clean := filepath.Clean(strings.TrimSpace(d))
		if clean == "" || clean == "." {
			return
		}
		if _, ok := seen[clean]; ok {
			return
		}
		seen[clean] = struct{}{}
		allDirs = append(allDirs, clean)
	}
	for _, d := range activeDirs {
		addDir(d)
	}
	if availableDir != "" {
		addDir(availableDir)
	}
	if prof.ConfDDir != "" {
		addDir(prof.ConfDDir)
	}
	return allDirs, activeDirs, availableDir
}

func findHostNginxDirByName(dirs []string, baseName string) string {
	for _, d := range dirs {
		if filepath.Base(filepath.Clean(d)) == baseName && dirExists(d) {
			return d
		}
	}
	return ""
}

func isWithinAnyStrict(dirs []string, target string) bool {
	cleanTarget := filepath.Clean(target)
	for _, d := range dirs {
		cleanBase := filepath.Clean(d)
		if cleanTarget == cleanBase {
			continue
		}
		if isWithinDir(cleanBase, cleanTarget) {
			return true
		}
	}
	return false
}

func resolveExistingHostNginxSiteTarget(prof hostNginxProfile, fileName, filePath string) (string, []string, string, error) {
	allowedDirs, activeDirs, availableDir := collectHostNginxAllAllowedSiteDirs(prof)
	if len(allowedDirs) == 0 {
		return "", nil, "", fmt.Errorf("nginx site directory is not configured")
	}

	cleanFilePath := strings.TrimSpace(filePath)
	if cleanFilePath != "" {
		cleanFilePath = filepath.Clean(cleanFilePath)
		if !isWithinAnyStrict(allowedDirs, cleanFilePath) || dirExists(cleanFilePath) {
			return "", nil, "", fmt.Errorf("invalid site file path")
		}
		return cleanFilePath, activeDirs, availableDir, nil
	}

	cleanName := filepath.Base(strings.TrimSpace(fileName))
	if cleanName == "" || cleanName == "." || cleanName == ".." {
		return "", nil, "", fmt.Errorf("invalid site file name")
	}
	noDisabled := strings.TrimSuffix(cleanName, ".disabled")
	candidates := []string{cleanName, noDisabled, noDisabled + ".disabled"}

	searchDirs := make([]string, 0, len(allowedDirs))
	if prof.ConfDDir != "" {
		searchDirs = append(searchDirs, prof.ConfDDir)
	}
	for _, d := range allowedDirs {
		if filepath.Clean(d) != filepath.Clean(prof.ConfDDir) {
			searchDirs = append(searchDirs, d)
		}
	}

	for _, dir := range searchDirs {
		for _, cand := range candidates {
			p := filepath.Join(dir, cand)
			if _, err := os.Lstat(p); err == nil {
				return p, activeDirs, availableDir, nil
			}
		}
	}

	fallbackDir := prof.ConfDDir
	if fallbackDir == "" {
		fallbackDir = allowedDirs[0]
	}
	return filepath.Join(fallbackDir, cleanName), activeDirs, availableDir, nil
}

func countInlineNginxServers(confPath string) int {
	if confPath == "" {
		return 0
	}
	raw, err := os.ReadFile(confPath)
	if err != nil {
		return 0
	}
	cfg, err := parseUserNginxConfig(string(raw))
	if err != nil {
		return 0
	}
	return len(cfg.FindServers())
}

func hostNginxSitesReferencePath(prof hostNginxProfile, targetPath string) bool {
	if targetPath == "" {
		return false
	}
	cleanTarget := filepath.ToSlash(filepath.Clean(targetPath))
	if prof.ConfPath != "" {
		if raw, err := os.ReadFile(prof.ConfPath); err == nil && strings.Contains(filepath.ToSlash(string(raw)), cleanTarget) {
			return true
		}
	}
	activeDirs, _ := collectHostNginxSiteDirs(prof)
	for _, dir := range activeDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		allowExtless := filepath.Base(dir) != "conf.d"
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			isSite, enabled := classifyHostNginxSiteFile(dir, e.Name(), allowExtless)
			if !isSite || !enabled {
				continue
			}
			if raw, err := os.ReadFile(filepath.Join(dir, e.Name())); err == nil {
				if strings.Contains(filepath.ToSlash(string(raw)), cleanTarget) {
					return true
				}
			}
		}
	}
	return false
}

func parseHostNginxSiteItem(dirPath string, entry os.DirEntry, allowExtensionless bool, forceDisabled bool) (response.HostNginxSiteItem, string, bool) {
	name := entry.Name()
	isSite, enabled := classifyHostNginxSiteFile(dirPath, name, allowExtensionless)
	if !isSite {
		return response.HostNginxSiteItem{}, "", false
	}
	if forceDisabled {
		enabled = false
	}

	fullPath := filepath.Join(dirPath, name)
	linfo, lerr := os.Lstat(fullPath)
	isSymlink := lerr == nil && linfo.Mode()&os.ModeSymlink != 0
	var linkTarget string
	var resolvedTarget string
	if isSymlink {
		if lt, err := os.Readlink(fullPath); err == nil {
			linkTarget = lt
			if filepath.IsAbs(lt) {
				resolvedTarget = filepath.Clean(lt)
			} else {
				resolvedTarget = filepath.Clean(filepath.Join(dirPath, lt))
			}
		}
		if evalPath, err := filepath.EvalSymlinks(fullPath); err == nil {
			resolvedTarget = filepath.Clean(evalPath)
		}
	}

	raw, err := os.ReadFile(fullPath)
	if err != nil {
		return response.HostNginxSiteItem{}, resolvedTarget, false
	}
	info, statErr := os.Stat(fullPath)
	if statErr != nil && lerr == nil {
		info = linfo
	}
	updatedAt := ""
	if info != nil {
		updatedAt = info.ModTime().Format(constant.DateTimeLayout)
	}

	site := response.HostNginxSiteItem{
		FileName:   name,
		FilePath:   fullPath,
		SourceDir:  filepath.Base(dirPath),
		IsSymlink:  isSymlink,
		LinkTarget: linkTarget,
		Enabled:    enabled,
		Content:    string(raw),
		UpdatedAt:  updatedAt,
	}
	if cfg, parseErr := parseUserNginxConfig(string(raw)); parseErr == nil {
		for _, srv := range cfg.FindServers() {
			for _, dir := range srv.GetDirectives() {
				params := dir.GetParameters()
				switch dir.GetName() {
				case "server_name":
					site.ServerNames = append(site.ServerNames, params...)
				case "listen":
					listenStr := strings.Join(params, " ")
					site.Listen = append(site.Listen, listenStr)
					if strings.Contains(listenStr, "ssl") {
						site.SSLEnabled = true
					}
				case "root":
					if len(params) > 0 && site.Root == "" {
						site.Root = params[0]
					}
				case "ssl_certificate":
					site.SSLEnabled = true
				}
			}
			for _, dir := range srv.FindDirectives("proxy_pass") {
				if len(dir.GetParameters()) > 0 {
					site.ProxyPass = append(site.ProxyPass, dir.GetParameters()[0])
				}
			}
		}
	}
	return site, resolvedTarget, true
}

func listHostNginxSitesInDir(confDDir string) []response.HostNginxSiteItem {
	entries, err := os.ReadDir(confDDir)
	if err != nil {
		return []response.HostNginxSiteItem{}
	}
	var items []response.HostNginxSiteItem
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		site, _, ok := parseHostNginxSiteItem(confDDir, entry, false, false)
		if ok {
			items = append(items, site)
		}
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].FileName < items[j].FileName
	})
	return items
}

func listAllHostNginxSites(prof hostNginxProfile) []response.HostNginxSiteItem {
	activeDirs, availableDir := collectHostNginxSiteDirs(prof)
	if len(activeDirs) == 0 && availableDir == "" {
		return []response.HostNginxSiteItem{}
	}
	var items []response.HostNginxSiteItem
	linkedTargets := make(map[string]struct{})
	seenFiles := make(map[string]struct{})

	for _, dir := range activeDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		allowExtless := filepath.Base(dir) != "conf.d"
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			site, resolvedTarget, ok := parseHostNginxSiteItem(dir, entry, allowExtless, false)
			if !ok {
				continue
			}
			cleanFile := filepath.Clean(site.FilePath)
			if _, dup := seenFiles[cleanFile]; dup {
				continue
			}
			seenFiles[cleanFile] = struct{}{}
			if resolvedTarget != "" {
				linkedTargets[resolvedTarget] = struct{}{}
			}
			items = append(items, site)
		}
	}

	if availableDir != "" {
		if entries, err := os.ReadDir(availableDir); err == nil {
			for _, entry := range entries {
				if entry.IsDir() {
					continue
				}
				fullPath := filepath.Clean(filepath.Join(availableDir, entry.Name()))
				if _, linked := linkedTargets[fullPath]; linked {
					continue
				}
				if evalPath, evalErr := filepath.EvalSymlinks(fullPath); evalErr == nil {
					if _, linked := linkedTargets[filepath.Clean(evalPath)]; linked {
						continue
					}
				}
				site, _, ok := parseHostNginxSiteItem(availableDir, entry, true, true)
				if !ok {
					continue
				}
				if _, dup := seenFiles[fullPath]; dup {
					continue
				}
				seenFiles[fullPath] = struct{}{}
				items = append(items, site)
			}
		}
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].FileName != items[j].FileName {
			return items[i].FileName < items[j].FileName
		}
		return items[i].FilePath < items[j].FilePath
	})
	return items
}

func hostNginxSnapshotsDir() string {
	base := "/opt/zhiops/data"
	if strings.TrimSpace(global.Dir.DataDir) != "" {
		base = global.Dir.DataDir
	}
	return filepath.Join(base, "host-nginx-snapshots")
}

func createHostNginxSnapshot(prof hostNginxProfile, note string) (*response.HostNginxSnapshotItem, error) {
	snapID := time.Now().Format("20060102-150405.000")
	snapDir := filepath.Join(hostNginxSnapshotsDir(), snapID)
	confDSnapDir := filepath.Join(snapDir, "conf.d")
	if err := os.MkdirAll(confDSnapDir, constant.DirPerm); err != nil {
		return nil, err
	}

	fileCount := 0
	var totalSize int64
	if prof.ConfPath != "" && fileExistsNonDir(prof.ConfPath) {
		dst := filepath.Join(snapDir, "nginx.conf")
		if err := copyFileSimple(prof.ConfPath, dst); err == nil {
			fileCount++
			if st, statErr := os.Stat(dst); statErr == nil {
				totalSize += st.Size()
			}
		}
	}
	if prof.ConfDDir != "" && dirExists(prof.ConfDDir) {
		entries, err := os.ReadDir(prof.ConfDDir)
		if err == nil {
			for _, entry := range entries {
				if entry.IsDir() {
					continue
				}
				src := filepath.Join(prof.ConfDDir, entry.Name())
				dst := filepath.Join(confDSnapDir, entry.Name())
				if err := copyFileSimple(src, dst); err == nil {
					fileCount++
					if st, statErr := os.Stat(dst); statErr == nil {
						totalSize += st.Size()
					}
				}
			}
		}
	}

	meta := hostNginxSnapshotMeta{
		SnapshotID: snapID,
		CreatedAt:  time.Now().Format(constant.DateTimeLayout),
		Note:       strings.TrimSpace(note),
		FileCount:  fileCount,
		Size:       totalSize,
	}
	metaBytes, _ := json.MarshalIndent(meta, "", "  ")
	if err := os.WriteFile(filepath.Join(snapDir, "meta.json"), metaBytes, 0644); err != nil {
		return nil, err
	}
	return &response.HostNginxSnapshotItem{
		SnapshotID: meta.SnapshotID,
		CreatedAt:  meta.CreatedAt,
		Note:       meta.Note,
		FileCount:  meta.FileCount,
		Size:       meta.Size,
	}, nil
}

func listHostNginxSnapshotsDir(dir string) []response.HostNginxSnapshotItem {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return []response.HostNginxSnapshotItem{}
	}
	var list []response.HostNginxSnapshotItem
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		metaRaw, err := os.ReadFile(filepath.Join(dir, entry.Name(), "meta.json"))
		if err != nil {
			continue
		}
		var meta hostNginxSnapshotMeta
		if err := json.Unmarshal(metaRaw, &meta); err != nil {
			continue
		}
		list = append(list, response.HostNginxSnapshotItem{
			SnapshotID: meta.SnapshotID,
			CreatedAt:  meta.CreatedAt,
			Note:       meta.Note,
			FileCount:  meta.FileCount,
			Size:       meta.Size,
		})
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].SnapshotID > list[j].SnapshotID
	})
	return list
}

func restoreHostNginxSnapshotFromDir(prof hostNginxProfile, snapDir string) error {
	mainSnap := filepath.Join(snapDir, "nginx.conf")
	if fileExistsNonDir(mainSnap) && prof.ConfPath != "" {
		if err := copyFileSimple(mainSnap, prof.ConfPath); err != nil {
			return err
		}
	}
	confDSnap := filepath.Join(snapDir, "conf.d")
	if dirExists(confDSnap) && prof.ConfDDir != "" {
		if err := os.MkdirAll(prof.ConfDDir, constant.DirPerm); err != nil {
			return err
		}
		// Remove current .conf/.conf.disabled files before restoring snapshot
		if curEntries, err := os.ReadDir(prof.ConfDDir); err == nil {
			for _, cur := range curEntries {
				if !cur.IsDir() && (strings.HasSuffix(cur.Name(), ".conf") || strings.HasSuffix(cur.Name(), ".conf.disabled")) {
					_ = os.Remove(filepath.Join(prof.ConfDDir, cur.Name()))
				}
			}
		}
		snapEntries, err := os.ReadDir(confDSnap)
		if err == nil {
			for _, se := range snapEntries {
				if se.IsDir() {
					continue
				}
				if err := copyFileSimple(filepath.Join(confDSnap, se.Name()), filepath.Join(prof.ConfDDir, se.Name())); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func ensureNginxConfDInclude(confPath, confDDir string) error {
	raw, err := os.ReadFile(confPath)
	if err != nil {
		return err
	}
	content := string(raw)
	globPattern := filepath.ToSlash(filepath.Join(confDDir, "*.conf"))
	if strings.Contains(content, globPattern) || strings.Contains(content, "conf.d/*.conf") {
		return nil
	}
	cfg, err := parseUserNginxConfig(content)
	if err != nil {
		return err
	}
	httpBlock := cfg.FindHttp()
	if httpBlock == nil {
		return nil
	}
	httpBlock.UpdateDirective("include", []string{globPattern})
	return os.WriteFile(confPath, []byte(nginx.DumpConfig(cfg, nginx.IndentedStyle)), 0644)
}

func renderHostNginxSystemdUnit(binPath, confPath, pidPath string) string {
	var b strings.Builder
	b.WriteString("[Unit]\n")
	b.WriteString("Description=nginx - high performance web server (Managed by ZhiOps)\n")
	b.WriteString("After=network-online.target remote-fs.target nss-lookup.target\n")
	b.WriteString("Wants=network-online.target\n\n")
	b.WriteString("[Service]\n")
	b.WriteString("Type=forking\n")
	if pidPath != "" {
		b.WriteString(fmt.Sprintf("PIDFile=%s\n", pidPath))
	}
	b.WriteString(fmt.Sprintf("ExecStartPre=%s -t -c %s\n", binPath, confPath))
	b.WriteString(fmt.Sprintf("ExecStart=%s -c %s\n", binPath, confPath))
	b.WriteString(fmt.Sprintf("ExecReload=%s -c %s -s reload\n", binPath, confPath))
	b.WriteString(fmt.Sprintf("ExecStop=%s -c %s -s quit\n", binPath, confPath))
	b.WriteString("PrivateTmp=true\n\n")
	b.WriteString("[Install]\n")
	b.WriteString("WantedBy=multi-user.target\n")
	return b.String()
}

func detectNginxPackageInstallCommand() (string, []string, error) {
	if _, err := exec.LookPath("apt-get"); err == nil {
		return "sh", []string{"-c", "DEBIAN_FRONTEND=noninteractive apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y nginx"}, nil
	}
	if _, err := exec.LookPath("dnf"); err == nil {
		return "dnf", []string{"install", "-y", "nginx"}, nil
	}
	if _, err := exec.LookPath("yum"); err == nil {
		return "yum", []string{"install", "-y", "nginx"}, nil
	}
	if _, err := exec.LookPath("zypper"); err == nil {
		return "zypper", []string{"--non-interactive", "install", "nginx"}, nil
	}
	if _, err := exec.LookPath("apk"); err == nil {
		return "apk", []string{"add", "--no-cache", "nginx"}, nil
	}
	return "", nil, fmt.Errorf("no supported package manager (apt-get, dnf, yum, zypper, apk) found")
}

func readNginxMasterPID(pidPath string) int {
	if pidPath == "" {
		return 0
	}
	raw, err := os.ReadFile(pidPath)
	if err != nil {
		return 0
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil || pid <= 0 {
		return 0
	}
	if _, err := os.Stat(fmt.Sprintf("/proc/%d", pid)); err != nil {
		return 0
	}
	return pid
}

func detectNginxListenPorts(confPath string, siteDirs ...string) []string {
	portSet := make(map[string]struct{})
	addFromContent := func(content string) {
		cfg, err := parseUserNginxConfig(content)
		if err != nil {
			return
		}
		for _, srv := range cfg.FindServers() {
			for _, dir := range srv.GetDirectives() {
				if dir.GetName() == "listen" && len(dir.GetParameters()) > 0 {
					portSet[dir.GetParameters()[0]] = struct{}{}
				}
			}
		}
	}
	if confPath != "" {
		if raw, err := os.ReadFile(confPath); err == nil {
			addFromContent(string(raw))
		}
	}
	for _, dir := range siteDirs {
		if dir == "" {
			continue
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		allowExtless := filepath.Base(dir) != "conf.d"
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			isSite, enabled := classifyHostNginxSiteFile(dir, e.Name(), allowExtless)
			if !isSite || !enabled {
				continue
			}
			if raw, err := os.ReadFile(filepath.Join(dir, e.Name())); err == nil {
				addFromContent(string(raw))
			}
		}
	}
	ports := make([]string, 0, len(portSet))
	for p := range portSet {
		ports = append(ports, p)
	}
	sort.Strings(ports)
	return ports
}

func fetchNginxStubStatus(statusURL string) (active int, total int, raw string, err error) {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(statusURL)
	if err != nil {
		return 0, 0, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return 0, 0, "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, 0, "", err
	}
	raw = string(body)
	if m := nginxStatusActiveRe.FindStringSubmatch(raw); len(m) >= 2 {
		active, _ = strconv.Atoi(m[1])
	}
	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	if len(lines) >= 3 {
		fields := strings.Fields(lines[2])
		if len(fields) >= 3 {
			total, _ = strconv.Atoi(fields[2])
		}
	}
	return active, total, raw, nil
}

func sanitizeSiteFileBase(raw string) string {
	cleaned := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			return r
		}
		return '-'
	}, strings.TrimSpace(raw))
	cleaned = strings.Trim(cleaned, ".-_")
	if cleaned == "" {
		return "site"
	}
	return cleaned
}

func sanitizeUpstreamName(raw string) string {
	cleaned := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			return r
		}
		return '_'
	}, strings.TrimSpace(raw))
	cleaned = strings.Trim(cleaned, "_")
	return cleaned
}

func copyFileSimple(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), constant.DirPerm); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

func dirExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}
