package global

import (
	"context"
	"os"
	"strings"
	"sync"

	badger_db "github.com/qq563778000-lgtm/zhi-ops/agent/init/cache/db"
	"github.com/go-playground/validator/v10"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/robfig/cron/v3"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

var (
	DB           *gorm.DB
	MonitorDB    *gorm.DB
	GPUMonitorDB *gorm.DB
	TaskDB       *gorm.DB
	CoreDB       *gorm.DB
	AlertDB      *gorm.DB

	LOG   *logrus.Logger
	CONF  ServerConfig
	VALID *validator.Validate
	CACHE *badger_db.Cache
	Viper *viper.Viper

	Dir SystemDir

	Cron             *cron.Cron
	MonitorCronID    cron.EntryID
	GPUMonitorCronID cron.EntryID

	CleanupVLLMMonitor func(uint) error

	IsMaster bool

	I18n *i18n.Localizer

	AlertBaseJobID     cron.EntryID
	AlertResourceJobID cron.EntryID

	TaskCtxMap = make(map[string]context.CancelFunc)
	taskCtxMu  sync.RWMutex
)

func RegisterTaskCancel(taskID string, cancel context.CancelFunc) {
	taskCtxMu.Lock()
	defer taskCtxMu.Unlock()
	TaskCtxMap[taskID] = cancel
}

func LoadTaskCancel(taskID string) (context.CancelFunc, bool) {
	taskCtxMu.RLock()
	defer taskCtxMu.RUnlock()
	cancel, ok := TaskCtxMap[taskID]
	return cancel, ok
}

func RemoveTaskCancel(taskID string) {
	taskCtxMu.Lock()
	defer taskCtxMu.Unlock()
	delete(TaskCtxMap, taskID)
}

func RepoURL() string {
	if custom := strings.TrimSpace(os.Getenv("ZHIOPS_REPO_URL")); custom != "" {
		return strings.TrimRight(custom, "/")
	}
	return "https://github.com/qq563778000-lgtm/zhi-ops/releases/download"
}
func ResourceURL() string {
	if custom := strings.TrimSpace(os.Getenv("ZHIOPS_RESOURCE_URL")); custom != "" {
		return strings.TrimRight(custom, "/")
	}
	return "https://raw.githubusercontent.com/qq563778000-lgtm/zhi-ops-resources/main"
}

const (
	AppRepoHostCN     = "raw.githubusercontent.com"
	AppRepoHostIntl   = "github.com"
	DefaultAppRepoURL = "https://raw.githubusercontent.com/qq563778000-lgtm/zhi-ops-appstore/dist"
	MirrorAppRepoURL  = "https://cdn.jsdelivr.net/gh/qq563778000-lgtm/zhi-ops-appstore@dist"
)

var (
	appRepoMu        sync.RWMutex
	activeAppRepoURL string
)

func AppRepoURL() string {
	if custom := strings.TrimSpace(os.Getenv("ZHIOPS_APP_REPO_URL")); custom != "" {
		return strings.TrimRight(custom, "/")
	}
	appRepoMu.RLock()
	active := activeAppRepoURL
	appRepoMu.RUnlock()
	if active != "" {
		return active
	}
	return DefaultAppRepoURL
}

func SetActiveAppRepoURL(repoURL string) {
	if strings.TrimSpace(os.Getenv("ZHIOPS_APP_REPO_URL")) != "" {
		return
	}
	normalized := strings.TrimRight(strings.TrimSpace(repoURL), "/")
	if normalized == "" {
		return
	}
	appRepoMu.Lock()
	activeAppRepoURL = normalized
	appRepoMu.Unlock()
}

func ResetActiveAppRepoURL() {
	appRepoMu.Lock()
	activeAppRepoURL = ""
	appRepoMu.Unlock()
}

func AppRepoCandidates() []string {
	if custom := strings.TrimSpace(os.Getenv("ZHIOPS_APP_REPO_URL")); custom != "" {
		return []string{strings.TrimRight(custom, "/")}
	}
	appRepoMu.RLock()
	active := activeAppRepoURL
	appRepoMu.RUnlock()
	if active == MirrorAppRepoURL {
		return []string{MirrorAppRepoURL, DefaultAppRepoURL}
	}
	return []string{DefaultAppRepoURL, MirrorAppRepoURL}
}
