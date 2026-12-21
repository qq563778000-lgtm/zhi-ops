package v2

import "github.com/qq563778000-lgtm/zhi-ops/core/app/service"

type ApiGroup struct {
	BaseApi
}

var ApiGroupApp = new(ApiGroup)

var (
	runtimeDiagnosticsService = service.NewIRuntimeDiagnosticsService()
	authService               = service.NewIAuthService()
	backupService             = service.NewIBackupService()
	settingService            = service.NewISettingService()
	logService                = service.NewILogService()
	upgradeService            = service.NewIUpgradeService()
	groupService              = service.NewIGroupService()
	commandService            = service.NewICommandService()
	scriptService             = service.NewIScriptService()
	nodeService               = service.NewINodeService()
	nodeMonitorService        = service.NewINodeMonitorService()
	nodeOpsService            = service.NewINodeOpsService()
	userService               = service.NewIUserService()
	ecosystemService          = service.NewIEcosystemService()
)
