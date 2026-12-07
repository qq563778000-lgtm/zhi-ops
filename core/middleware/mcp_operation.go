package middleware

import (
	"github.com/qq563778000-lgtm/zhi-ops/core/utils/mcpapi"
	"github.com/gin-gonic/gin"
)

func MCPLogPolicy(c *gin.Context) bool {
	return mcpapi.IsRequest(c.Request) && c.GetBool("MCP_API_AUTH")
}
