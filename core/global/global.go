package global

import (
	"os"
	"strings"

	"github.com/qq563778000-lgtm/zhi-ops/core/init/auth"
	"github.com/qq563778000-lgtm/zhi-ops/core/init/session/psession"
	"github.com/go-playground/validator/v10"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/robfig/cron/v3"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

var (
	DB      *gorm.DB
	AlertDB *gorm.DB
	TaskDB  *gorm.DB
	AgentDB *gorm.DB
	LOG     *logrus.Logger
	CONF    ServerConfig
	VALID   *validator.Validate
	SESSION *psession.PSession
	Viper   *viper.Viper

	I18n       *i18n.Localizer
	I18nForCmd *i18n.Localizer

	Cron *cron.Cron

	ScriptSyncJobID cron.EntryID

	IPTracker *auth.IPTracker
)

type DBOption func(*gorm.DB) *gorm.DB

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
func AppRepoURL() string {
	if custom := strings.TrimSpace(os.Getenv("ZHIOPS_APP_REPO_URL")); custom != "" {
		return strings.TrimRight(custom, "/")
	}
	return "https://raw.githubusercontent.com/qq563778000-lgtm/zhi-ops-appstore/dist"
}
