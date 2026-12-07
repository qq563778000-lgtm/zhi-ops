package db

import (
	"path"

	"github.com/qq563778000-lgtm/zhi-ops/core/global"
	"github.com/qq563778000-lgtm/zhi-ops/core/utils/common"
)

func Init() {
	global.DB = common.LoadDBConnByPath(path.Join(global.CONF.Base.InstallDir, "zhiops/db/core.db"), "core")
	global.TaskDB = common.LoadDBConnByPath(path.Join(global.CONF.Base.InstallDir, "zhiops/db/task.db"), "task")
	global.AgentDB = common.LoadDBConnByPath(path.Join(global.CONF.Base.InstallDir, "zhiops/db/agent.db"), "agent")
	global.AlertDB = common.LoadDBConnByPath(path.Join(global.CONF.Base.InstallDir, "zhiops/db/alert.db"), "alert")
}
