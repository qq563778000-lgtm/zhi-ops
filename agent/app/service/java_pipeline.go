package service

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/qq563778000-lgtm/zhi-ops/agent/app/dto/request"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/dto/response"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/model"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/repo"
	"github.com/qq563778000-lgtm/zhi-ops/agent/utils/encrypt"
	"github.com/qq563778000-lgtm/zhi-ops/agent/utils/nginxupstream"
)

const (
	javaPipelineSettingPrefix = "JavaPipelineConfig:"
	maxJavaArtifactBytes      = 1024 << 20 // 1 GiB
)

type storedJavaPipeline struct {
	Enabled            bool   `json:"enabled"`
	WebhookToken       string `json:"webhookToken"`
	DefaultArtifactURL string `json:"defaultArtifactURL"`
	AuthHeaderEnc      string `json:"authHeaderEnc"`
	NginxSitePath      string `json:"nginxSitePath"`
	NginxBackend       string `json:"nginxBackend"`
	DrainSeconds       int    `json:"drainSeconds"`
	HealthCheck        bool   `json:"healthCheck"`
	WaitSeconds        int    `json:"waitSeconds"`
	AutoRollback       bool   `json:"autoRollback"`
	LastTriggeredAt    string `json:"lastTriggeredAt"`
	LastStatus         string `json:"lastStatus"`
	LastMessage        string `json:"lastMessage"`
}

func generatePipelineToken() string {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("jp-%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}

func javaPipelineSettingKey(appID uint) string {
	return fmt.Sprintf("%s%d", javaPipelineSettingPrefix, appID)
}

func loadStoredJavaPipeline(app *model.JavaApp) storedJavaPipeline {
	defBackend := ""
	if app.Port > 0 {
		defBackend = fmt.Sprintf("127.0.0.1:%d", app.Port)
	}
	cfg := storedJavaPipeline{
		Enabled:      false,
		NginxBackend: defBackend,
		DrainSeconds: 3,
		HealthCheck:  true,
		WaitSeconds:  30,
		AutoRollback: true,
	}
	raw, err := repo.NewISettingRepo().GetValueByKey(javaPipelineSettingKey(app.ID))
	if err != nil || strings.TrimSpace(raw) == "" {
		return cfg
	}
	_ = json.Unmarshal([]byte(raw), &cfg)
	if cfg.DrainSeconds < 0 {
		cfg.DrainSeconds = 0
	} else if cfg.DrainSeconds > 60 {
		cfg.DrainSeconds = 60
	}
	if cfg.WaitSeconds <= 0 {
		cfg.WaitSeconds = 30
	}
	return cfg
}

func saveStoredJavaPipeline(appID uint, cfg storedJavaPipeline) error {
	raw, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	return repo.NewISettingRepo().UpdateOrCreate(javaPipelineSettingKey(appID), string(raw))
}

func (s *JavaAppService) GetPipelineConfig(appID uint) (*response.JavaAppPipelineInfo, error) {
	app, err := javaAppRepo.GetFirst(repo.WithByID(appID))
	if err != nil {
		return nil, fmt.Errorf("Java application not found")
	}
	cfg := loadStoredJavaPipeline(app)
	if cfg.WebhookToken == "" {
		cfg.WebhookToken = generatePipelineToken()
		_ = saveStoredJavaPipeline(app.ID, cfg)
	}
	return &response.JavaAppPipelineInfo{
		AppID:              app.ID,
		AppName:            app.Name,
		Enabled:            cfg.Enabled,
		WebhookToken:       cfg.WebhookToken,
		DefaultArtifactURL: cfg.DefaultArtifactURL,
		HasAuthHeader:      strings.TrimSpace(cfg.AuthHeaderEnc) != "",
		NginxSitePath:      cfg.NginxSitePath,
		NginxBackend:       cfg.NginxBackend,
		DrainSeconds:       cfg.DrainSeconds,
		HealthCheck:        cfg.HealthCheck,
		WaitSeconds:        cfg.WaitSeconds,
		AutoRollback:       cfg.AutoRollback,
		LastTriggeredAt:    cfg.LastTriggeredAt,
		LastStatus:         cfg.LastStatus,
		LastMessage:        cfg.LastMessage,
	}, nil
}

func (s *JavaAppService) SavePipelineConfig(req request.JavaAppPipelineSaveReq) (*response.JavaAppPipelineInfo, error) {
	app, err := javaAppRepo.GetFirst(repo.WithByID(req.AppID))
	if err != nil {
		return nil, fmt.Errorf("Java application not found")
	}
	cfg := loadStoredJavaPipeline(app)
	if cfg.WebhookToken == "" {
		cfg.WebhookToken = generatePipelineToken()
	}
	cfg.Enabled = req.Enabled
	cfg.DefaultArtifactURL = strings.TrimSpace(req.DefaultArtifactURL)
	if req.ClearAuthHeader {
		cfg.AuthHeaderEnc = ""
	} else if h := strings.TrimSpace(req.AuthHeader); h != "" {
		enc, encErr := encrypt.StringEncrypt(h)
		if encErr != nil {
			return nil, encErr
		}
		cfg.AuthHeaderEnc = enc
	}
	cfg.NginxSitePath = strings.TrimSpace(req.NginxSitePath)
	cfg.NginxBackend = strings.TrimSpace(req.NginxBackend)
	cfg.DrainSeconds = req.DrainSeconds
	if cfg.DrainSeconds < 0 {
		cfg.DrainSeconds = 0
	} else if cfg.DrainSeconds > 60 {
		cfg.DrainSeconds = 60
	}
	cfg.HealthCheck = req.HealthCheck
	cfg.WaitSeconds = req.WaitSeconds
	if cfg.WaitSeconds <= 0 {
		cfg.WaitSeconds = 30
	}
	cfg.AutoRollback = req.AutoRollback

	if err := saveStoredJavaPipeline(app.ID, cfg); err != nil {
		return nil, err
	}
	return s.GetPipelineConfig(app.ID)
}

func (s *JavaAppService) RotatePipelineToken(appID uint) (*response.JavaAppPipelineInfo, error) {
	app, err := javaAppRepo.GetFirst(repo.WithByID(appID))
	if err != nil {
		return nil, fmt.Errorf("Java application not found")
	}
	cfg := loadStoredJavaPipeline(app)
	cfg.WebhookToken = generatePipelineToken()
	if err := saveStoredJavaPipeline(app.ID, cfg); err != nil {
		return nil, err
	}
	return s.GetPipelineConfig(app.ID)
}

func (s *JavaAppService) TriggerPipeline(req request.JavaAppPipelineTriggerReq) error {
	app, err := javaAppRepo.GetFirst(repo.WithByID(req.AppID))
	if err != nil {
		return fmt.Errorf("Java application not found")
	}
	cfg := loadStoredJavaPipeline(app)
	artifactURL := strings.TrimSpace(req.ArtifactURL)
	if artifactURL == "" {
		artifactURL = cfg.DefaultArtifactURL
	}
	if artifactURL == "" {
		return errors.New("artifactURL is required (not set in request or pipeline config)")
	}
	authHeader := ""
	if strings.TrimSpace(cfg.AuthHeaderEnc) != "" {
		authHeader, _ = encrypt.StringDecrypt(cfg.AuthHeaderEnc)
	}

	upgradeReq := request.JavaAppUpgradeReq{
		ID:             app.ID,
		ArtifactURL:    artifactURL,
		AuthHeader:     authHeader,
		ExpectedSHA256: strings.TrimSpace(req.ExpectedSHA256),
		Version:        strings.TrimSpace(req.Version),
		Note:           strings.TrimSpace(req.Note),
		HealthCheck:    cfg.HealthCheck,
		WaitSeconds:    cfg.WaitSeconds,
		AutoRollback:   cfg.AutoRollback,
		NginxSitePath:  cfg.NginxSitePath,
		NginxBackend:   cfg.NginxBackend,
		DrainSeconds:   cfg.DrainSeconds,
	}
	if upgradeReq.Note == "" {
		upgradeReq.Note = "Triggered via CI/CD artifact pipeline"
	}

	upgradeErr := s.Upgrade(upgradeReq)
	cfg.LastTriggeredAt = time.Now().Format("2006-01-02 15:04:05")
	if upgradeErr != nil {
		cfg.LastStatus = "Failed"
		cfg.LastMessage = upgradeErr.Error()
	} else {
		cfg.LastStatus = "Success"
		cfg.LastMessage = fmt.Sprintf("Deployed from %s", artifactURL)
	}
	_ = saveStoredJavaPipeline(app.ID, cfg)
	return upgradeErr
}

func downloadJavaArtifact(workDir, artifactURL, authHeader, expectedSha256 string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(artifactURL))
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || strings.TrimSpace(parsed.Host) == "" {
		return "", fmt.Errorf("invalid artifact URL: %q", artifactURL)
	}

	client := &http.Client{
		Timeout: 10 * time.Minute,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
			DialContext: (&net.Dialer{
				Timeout:   15 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: 30 * time.Second,
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 8 {
				return errors.New("stopped after 8 redirects")
			}
			if len(via) > 0 && via[len(via)-1].URL.Scheme == "https" && req.URL.Scheme != "https" {
				return errors.New("refusing HTTPS redirect to insecure HTTP")
			}
			return nil
		},
	}

	httpReq, err := http.NewRequest(http.MethodGet, parsed.String(), nil)
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("User-Agent", "zhi-ops-java-pipeline/2.0")
	if h := strings.TrimSpace(authHeader); h != "" {
		httpReq.Header.Set("Authorization", h)
	}

	resp, err := client.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("download artifact failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return "", fmt.Errorf("artifact server returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	fileName := path.Base(parsed.Path)
	if fileName == "" || fileName == "." || fileName == "/" {
		fileName = fmt.Sprintf("artifact-%d.jar", time.Now().Unix())
	}
	stageDir := filepath.Join(workDir, ".zhiops-releases")
	if err := os.MkdirAll(stageDir, 0755); err != nil {
		return "", err
	}
	dst := filepath.Join(stageDir, fmt.Sprintf("%d-%s", time.Now().Unix(), fileName))
	tmp := dst + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return "", err
	}
	ok := false
	defer func() {
		_ = f.Close()
		if !ok {
			_ = os.Remove(tmp)
		}
	}()

	h := sha256.New()
	written, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(resp.Body, maxJavaArtifactBytes+1))
	if err != nil {
		return "", fmt.Errorf("save artifact failed: %w", err)
	}
	if written > maxJavaArtifactBytes {
		return "", fmt.Errorf("artifact exceeds maximum allowed size (%d bytes)", maxJavaArtifactBytes)
	}
	actualSha := hex.EncodeToString(h.Sum(nil))
	if expected := strings.ToLower(strings.TrimSpace(expectedSha256)); expected != "" {
		if actualSha != expected {
			return "", fmt.Errorf("artifact sha256 mismatch: expected %s, got %s", expected, actualSha)
		}
	}
	if err := f.Sync(); err != nil {
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, dst); err != nil {
		return "", err
	}
	ok = true
	return dst, nil
}

// drainHostNginxUpstream marks a backend server "down" in the given host Nginx
// site configuration and reloads Nginx safely, returning a restore closure.
func drainHostNginxUpstream(sitePath, backend string, drainSeconds int) (restore func() error, err error) {
	site := filepath.Clean(strings.TrimSpace(sitePath))
	target := strings.TrimSpace(backend)
	if site == "" || target == "" {
		return func() error { return nil }, nil
	}
	rawBytes, readErr := os.ReadFile(site)
	if readErr != nil {
		return nil, fmt.Errorf("read host nginx site %q failed: %w", site, readErr)
	}
	updated, changed, toggleErr := nginxupstream.ToggleServerDown(string(rawBytes), target, true)
	if toggleErr != nil {
		return nil, fmt.Errorf("mark nginx upstream down failed: %w", toggleErr)
	}
	prof := resolveHostNginxProfile()
	if changed {
		if writeErr := writeHostNginxConfigSafely(prof, site, updated, true); writeErr != nil {
			return nil, fmt.Errorf("reload host nginx after draining failed: %w", writeErr)
		}
		if drainSeconds > 0 {
			if drainSeconds > 60 {
				drainSeconds = 60
			}
			time.Sleep(time.Duration(drainSeconds) * time.Second)
		}
	}
	return func() error {
		if !changed {
			return nil
		}
		curBytes, rErr := os.ReadFile(site)
		if rErr != nil {
			return rErr
		}
		restored, rChanged, rToggleErr := nginxupstream.ToggleServerDown(string(curBytes), target, false)
		if rToggleErr != nil {
			return rToggleErr
		}
		if !rChanged {
			return nil
		}
		return writeHostNginxConfigSafely(prof, site, restored, true)
	}, nil
}
