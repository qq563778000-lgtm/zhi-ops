package middleware

import (
	"crypto/subtle"
	"net"
	"net/http"
	"os"
	"strings"

	"github.com/qq563778000-lgtm/zhi-ops/agent/global"
	"github.com/qq563778000-lgtm/zhi-ops/agent/utils/mcpapi"
	"github.com/qq563778000-lgtm/zhi-ops/agent/utils/nodeconfig"
	"github.com/qq563778000-lgtm/zhi-ops/agent/utils/xpack"
	"github.com/gin-gonic/gin"
)

var loadNodeProxyID = func() (string, error) {
	data, err := os.ReadFile(nodeconfig.DefaultTokenPath)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func Certificate() gin.HandlerFunc {
	return func(c *gin.Context) {
		if global.IsMaster {
			c.Next()
			return
		}
		if !xpack.MultiNodeProvider.ValidateCertificate(c) {
			CloseDirectly(c)
			return
		}

		expectedToken, err := loadNodeProxyID()
		expectedToken = strings.TrimSpace(expectedToken)
		if err != nil || expectedToken == "" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": http.StatusForbidden, "message": "node token not configured"})
			return
		}

		providedToken := strings.TrimSpace(c.Request.Header.Get("ZhiOps-Node-Token"))
		if providedToken == "" {
			providedToken = strings.TrimSpace(c.Request.Header.Get("Proxy-Id"))
		}
		if len(providedToken) == 0 || subtle.ConstantTimeCompare([]byte(expectedToken), []byte(providedToken)) != 1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": http.StatusUnauthorized, "message": "invalid node token"})
			return
		}

		c.Request = mcpapi.BindVerifiedNodeTransport(c.Request)
		c.Next()
	}
}

func CloseDirectly(c *gin.Context) {
	hijacker, ok := c.Writer.(http.Hijacker)
	if !ok {
		c.AbortWithStatus(http.StatusForbidden)
		return
	}
	conn, _, err := hijacker.Hijack()
	if err != nil {
		c.AbortWithStatus(http.StatusForbidden)
		return
	}
	if tcpConn, ok := conn.(*net.TCPConn); ok {
		_ = tcpConn.SetLinger(0)
	}
	_ = conn.Close()
}
