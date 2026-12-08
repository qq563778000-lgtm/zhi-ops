package job

import (
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/service"
	"github.com/qq563778000-lgtm/zhi-ops/agent/global"
)

type app struct{}

func NewAppStoreJob() *app {
	return &app{}
}

func (a *app) Run() {
	global.LOG.Info("AppStore scheduled task in progress ...")
	appService := service.NewIAppService()
	appService.SyncAppListFromLocal("")
	if !global.CONF.Base.IsOffline {
		if err := appService.SyncAppListFromRemote(""); err != nil {
			global.LOG.Errorf("AppStore sync failed %s", err.Error())
		}
	}
	global.LOG.Info("AppStore scheduled task has completed")
}
