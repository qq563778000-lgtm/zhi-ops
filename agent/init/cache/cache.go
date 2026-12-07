package cache

import (
	"github.com/qq563778000-lgtm/zhi-ops/agent/global"
	cachedb "github.com/qq563778000-lgtm/zhi-ops/agent/init/cache/db"
)

func Init() {
	global.CACHE = cachedb.NewCacheDB()
}
