//go:build !xpack && !enterprise

package xpack

import (
	"github.com/qq563778000-lgtm/zhi-ops/agent/utils/xpack/helper"
	"github.com/gin-gonic/gin"
)

var AlertProvider = helper.NewIAlertProvider()

var MultiNodeProvider = helper.NewIMultiNodeProvider()

func VMCountLimit(_ *gin.Context) int {
	return 1
}
