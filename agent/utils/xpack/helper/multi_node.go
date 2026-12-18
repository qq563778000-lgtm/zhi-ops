package helper

import (
	"crypto/tls"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/qq563778000-lgtm/zhi-ops/agent/app/dto"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/model"
	"github.com/qq563778000-lgtm/zhi-ops/agent/buserr"
	"github.com/qq563778000-lgtm/zhi-ops/agent/global"
	"github.com/qq563778000-lgtm/zhi-ops/agent/utils/common"
	"github.com/qq563778000-lgtm/zhi-ops/agent/utils/encrypt"
	"github.com/qq563778000-lgtm/zhi-ops/agent/utils/nodeconfig"
	"github.com/qq563778000-lgtm/zhi-ops/agent/utils/xpack/providers"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type multiNodeHelper struct{}

func NewIMultiNodeProvider() providers.MultiNodeProvider {
	return &multiNodeHelper{}
}

func (m *multiNodeHelper) RemoveTamper(website string) {}

func (m *multiNodeHelper) StartClam(startClam *model.Clam, isUpdate bool) (int, error) {
	return 0, buserr.New("ErrXpackNotFound")
}

func (m *multiNodeHelper) LoadNodeInfo(isBase bool) (model.NodeInfo, error) {
	var info model.NodeInfo
	baseDir := strings.TrimSpace(common.LoadParamsWithoutPanic("BASE_DIR"))
	if baseDir == "" {
		baseDir = nodeconfig.DefaultInstallBase
	}
	version := strings.TrimSpace(common.LoadParamsWithoutPanic("ORIGINAL_VERSION"))
	if version == "" {
		version = "v2.0.0"
	}
	info.BaseDir = baseDir
	info.Version = version
	info.Scope = "master"
	global.IsMaster = true

	if cfg, err := nodeconfig.Load(); err == nil && cfg != nil &&
		(strings.EqualFold(cfg.Scope, "node") || strings.EqualFold(cfg.Scope, "slave")) {
		global.IsMaster = false
		info.Scope = "node"
		if strings.TrimSpace(cfg.BaseDir) != "" {
			info.BaseDir = strings.TrimSpace(cfg.BaseDir)
		}
		if strings.TrimSpace(cfg.Version) != "" {
			info.Version = strings.TrimSpace(cfg.Version)
		}
		if cfg.Port > 0 {
			info.NodePort = cfg.Port
		} else {
			info.NodePort = nodeconfig.DefaultAgentPort
		}
	}
	return info, nil
}

func (m *multiNodeHelper) GetImagePrefix() string {
	return ""
}

func (m *multiNodeHelper) IsUseCustomApp() bool {
	return false
}

func (m *multiNodeHelper) IsXpack() bool {
	return false
}

func (m *multiNodeHelper) LoadRequestTransport() *http.Transport {
	return &http.Transport{
		Proxy:           loadTransportProxy(),
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		DialContext: (&net.Dialer{
			Timeout:   60 * time.Second,
			KeepAlive: 60 * time.Second,
		}).DialContext,
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		IdleConnTimeout:       15 * time.Second,
	}
}

func loadTransportProxy() func(*http.Request) (*url.URL, error) {
	for _, db := range []*gorm.DB{global.DB, global.CoreDB} {
		if proxy := loadTransportProxyFromDB(db); proxy != nil {
			return proxy
		}
	}
	return http.ProxyFromEnvironment
}

func loadTransportProxyFromDB(db *gorm.DB) func(*http.Request) (*url.URL, error) {
	if db == nil {
		return nil
	}
	var rows []model.Setting
	if err := db.Where("key IN ?", []string{"ProxyType", "ProxyUrl", "ProxyPort", "ProxyUser", "ProxyPasswd"}).Find(&rows).Error; err != nil {
		return nil
	}
	settings := make(map[string]string, len(rows))
	for _, row := range rows {
		settings[row.Key] = row.Value
	}
	kind, host, port := settings["ProxyType"], strings.TrimSpace(settings["ProxyUrl"]), strings.TrimSpace(settings["ProxyPort"])
	if (kind != "http" && kind != "https" && kind != "socks5") || host == "" || port == "" {
		return nil
	}
	number, err := strconv.Atoi(port)
	if err != nil || number < 1 || number > 65535 {
		return nil
	}
	if !strings.Contains(host, "://") {
		host = kind + "://" + host
	}
	address, err := url.Parse(host)
	if err != nil || address.Scheme != kind || address.Hostname() == "" || address.User != nil || address.RawQuery != "" || address.Fragment != "" || (address.Path != "" && address.Path != "/") {
		return nil
	}
	address.Host = net.JoinHostPort(address.Hostname(), port)
	address.Path = ""
	if settings["ProxyUser"] != "" {
		password, err := encrypt.StringDecrypt(settings["ProxyPasswd"])
		if err != nil {
			return nil
		}
		address.User = url.UserPassword(settings["ProxyUser"], password)
	}
	return http.ProxyURL(address)
}

func (m *multiNodeHelper) ValidateCertificate(c *gin.Context) bool {
	if global.IsMaster {
		return true
	}
	if c == nil || c.Request == nil || c.Request.TLS == nil {
		return false
	}
	return true
}

func (m *multiNodeHelper) PushSSLToNode(websiteSSL *model.WebsiteSSL) error {
	return nil
}

func (m *multiNodeHelper) GetAgentInfo() (*dto.AgentInfo, error) {
	return nil, nil
}

func (m *multiNodeHelper) PushPHPExtensionsToNode(req dto.PHPExtensionsPush) error {
	return buserr.New("ErrXpackNotFound")
}
