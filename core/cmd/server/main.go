package main

import (
	"fmt"
	"os"

	"github.com/qq563778000-lgtm/zhi-ops/core/cmd/server/cmd"
	_ "github.com/qq563778000-lgtm/zhi-ops/core/cmd/server/docs"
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
// @description Signed API Key authentication. Send the signature, never the plaintext API Key, in ZhiOps-Token.
// @description Supported formats: hex(HMAC-SHA256(API-Key, 'zhiops:' + UnixTimestamp)) or md5('zhiops' + API-Key + UnixTimestamp).
// @description Send the matching Unix timestamp in ZhiOps-Timestamp. Optionally set ZhiOps-Signature-Version to hmac-sha256, v1 or md5; omission accepts either algorithm.
// @description Independent keys may include their ID in ZhiOps-Key-ID to select the credential; omit that header for a legacy key.
// @description ```
// @description eg:
// @description curl -X GET "http://{host}:{port}/api/v2/toolbox/device/base" \
// @description -H "ZhiOps-Token: <zhiops_token>" \
// @description -H "ZhiOps-Timestamp: <current_unix_timestamp>"
// @description ```
// @description - `ZhiOps-Token` is the key for the panel API Key.
// @type apiKey
// @in header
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
