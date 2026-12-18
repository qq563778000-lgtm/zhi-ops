package v2

import (
	"os"
	"runtime"
	"strings"

	"github.com/qq563778000-lgtm/zhi-ops/agent/app/api/v2/helper"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/repo"
	"github.com/qq563778000-lgtm/zhi-ops/agent/utils/common"
	"github.com/gin-gonic/gin"
)

// @Tags Health
// @Summary Check health
// @Success 200
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /health/check [get]
func (b *BaseApi) CheckHealth(c *gin.Context) {
	hostname, _ := os.Hostname()
	version := strings.TrimSpace(common.LoadParamsWithoutPanic("ORIGINAL_VERSION"))
	if version == "" {
		if val, err := repo.NewISettingRepo().GetValueByKey("SystemVersion"); err == nil && strings.TrimSpace(val) != "" {
			version = strings.TrimSpace(val)
		}
	}
	helper.SuccessWithData(c, gin.H{
		"version":  version,
		"hostname": hostname,
		"os":       runtime.GOOS,
		"arch":     runtime.GOARCH,
	})
}
