package main

import (
	"fmt"
	"github.com/qq563778000-lgtm/zhi-ops/agent/cmd/server/cmd"
	"os"
)

// @title Zhi运维平台
// @version 2.0
// @description ZhiOps - Standardized Private Operations Management Platform
// @termsOfService http://swagger.io/terms/
// @license.name GPL-3.0
// @license.url https://www.gnu.org/licenses/gpl-3.0.html
// @BasePath /api/v2
// @schemes http https

// @securityDefinitions.apikey ApiKeyAuth
// @description Custom Token Format, Format: md5('zhiops' + API-Key + UnixTimestamp).
// @description ```
// @description eg:
// @description curl -X GET "http://{host}:{port}/api/v2/toolbox/device/base" \
// @description -H "ZhiOps-Token: <zhiops_token>" \
// @description -H "ZhiOps-Timestamp: <current_unix_timestamp>"
// @description ```
// @description - `ZhiOps-Token` is the key for the panel API Key.
// @type apiKey
// @in Header
// @name ZhiOps-Token
// @securityDefinitions.apikey Timestamp
// @type apiKey
// @in header
// @name ZhiOps-Timestamp
// @description - `ZhiOps-Timestamp` is the Unix timestamp of the current time in seconds.

func main() {
	if err := cmd.RootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
