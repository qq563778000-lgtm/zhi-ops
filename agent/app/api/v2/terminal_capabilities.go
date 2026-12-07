package v2

import (
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/api/v2/helper"
	"github.com/gin-gonic/gin"
)

func (b *BaseApi) TerminalCapabilities(c *gin.Context) {
	helper.SuccessWithData(c, gin.H{"apiKeyLeaseVersion": 1})
}
