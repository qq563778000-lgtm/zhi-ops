package middleware

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/qq563778000-lgtm/zhi-ops/agent/global"
	"github.com/gin-gonic/gin"
)

func TestCertificateMiddlewareTokenAndTLS(t *testing.T) {
	gin.SetMode(gin.TestMode)
	origMaster := global.IsMaster
	origLoader := loadNodeProxyID
	t.Cleanup(func() {
		global.IsMaster = origMaster
		loadNodeProxyID = origLoader
	})

	global.IsMaster = false
	loadNodeProxyID = func() (string, error) {
		return "secret-node-token-123", nil
	}

	router := gin.New()
	router.Use(Certificate())
	router.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})

	// 1. Missing token over TLS -> 401
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.TLS = &tls.ConnectionState{HandshakeComplete: true}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for missing token, got %d", w.Code)
	}

	// 2. Wrong token even with Connection: Upgrade -> 401
	reqWrongUpgrade := httptest.NewRequest(http.MethodGet, "/ping", nil)
	reqWrongUpgrade.TLS = &tls.ConnectionState{HandshakeComplete: true}
	reqWrongUpgrade.Header.Set("Connection", "Upgrade")
	reqWrongUpgrade.Header.Set("Upgrade", "websocket")
	reqWrongUpgrade.Header.Set("ZhiOps-Node-Token", "wrong-token")
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, reqWrongUpgrade)
	if w2.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong token on upgrade, got %d", w2.Code)
	}

	// 3. Valid ZhiOps-Node-Token -> 200
	reqOK := httptest.NewRequest(http.MethodGet, "/ping", nil)
	reqOK.TLS = &tls.ConnectionState{HandshakeComplete: true}
	reqOK.Header.Set("ZhiOps-Node-Token", "secret-node-token-123")
	w3 := httptest.NewRecorder()
	router.ServeHTTP(w3, reqOK)
	if w3.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid token, got %d", w3.Code)
	}

	// 4. Valid Proxy-Id fallback -> 200
	reqLegacy := httptest.NewRequest(http.MethodGet, "/ping", nil)
	reqLegacy.TLS = &tls.ConnectionState{HandshakeComplete: true}
	reqLegacy.Header.Set("Proxy-Id", "secret-node-token-123")
	w4 := httptest.NewRecorder()
	router.ServeHTTP(w4, reqLegacy)
	if w4.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid Proxy-Id, got %d", w4.Code)
	}
}
