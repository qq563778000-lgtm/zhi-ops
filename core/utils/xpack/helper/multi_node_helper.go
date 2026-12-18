package helper

import (
	"bufio"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"strconv"
	"sync"
	"time"

	"github.com/qq563778000-lgtm/zhi-ops/core/app/model"
	"github.com/qq563778000-lgtm/zhi-ops/core/global"
	"github.com/qq563778000-lgtm/zhi-ops/core/init/proxy"
	"github.com/qq563778000-lgtm/zhi-ops/core/utils/encrypt"
	"github.com/qq563778000-lgtm/zhi-ops/core/utils/nodetls"
	"github.com/qq563778000-lgtm/zhi-ops/core/utils/ssh"
	"github.com/gin-gonic/gin"
)

type multiNodeHelper struct{}

type cachedNodeProxy struct {
	version int64
	proxy   *httputil.ReverseProxy
	tr      *http.Transport
}

var (
	nodeProxyMu    sync.RWMutex
	nodeProxyCache = make(map[string]*cachedNodeProxy)
)

func InvalidateNodeProxy(nodeName string) {
	nodeProxyMu.Lock()
	defer nodeProxyMu.Unlock()
	if nodeName == "" {
		for k, item := range nodeProxyCache {
			if item != nil && item.tr != nil {
				item.tr.CloseIdleConnections()
			}
			delete(nodeProxyCache, k)
		}
		return
	}
	if item, ok := nodeProxyCache[nodeName]; ok {
		if item != nil && item.tr != nil {
			item.tr.CloseIdleConnections()
		}
		delete(nodeProxyCache, nodeName)
	}
}

func NewIMultiNodeProvider() *multiNodeHelper {
	return &multiNodeHelper{}
}

type safeProxyWriter struct {
	w gin.ResponseWriter
}

func (s *safeProxyWriter) Header() http.Header         { return s.w.Header() }
func (s *safeProxyWriter) Write(b []byte) (int, error) { return s.w.Write(b) }
func (s *safeProxyWriter) WriteHeader(code int)        { s.w.WriteHeader(code) }
func (s *safeProxyWriter) Flush()                      { s.w.Flush() }
func (s *safeProxyWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return s.w.Hijack()
}

func (m *multiNodeHelper) Proxy(c *gin.Context, currentNode string) {
	if currentNode == "local" || currentNode == "" {
		defer func() {
			if err := recover(); err != nil && err != http.ErrAbortHandler && global.LOG != nil {
				global.LOG.Debug(err)
			}
		}()
		proxy.LocalAgentProxy.ServeHTTP(&safeProxyWriter{w: c.Writer}, c.Request)
		c.Abort()
		return
	}

	if global.DB == nil {
		writeProxyError(c, http.StatusServiceUnavailable, "node database is not initialized")
		return
	}

	var node model.Node
	if err := global.DB.Where("name = ?", currentNode).First(&node).Error; err != nil {
		writeProxyError(c, http.StatusNotFound, fmt.Sprintf("node %s not found", currentNode))
		return
	}

	reverseProxy, err := getOrBuildNodeProxy(&node)
	if err != nil {
		writeProxyError(c, http.StatusBadGateway, fmt.Sprintf("build proxy for node %s failed: %v", currentNode, err))
		return
	}

	defer func() {
		if r := recover(); r != nil && r != http.ErrAbortHandler && global.LOG != nil {
			global.LOG.Debug(r)
		}
	}()
	reverseProxy.ServeHTTP(&safeProxyWriter{w: c.Writer}, c.Request)
	c.Abort()
}

func getOrBuildNodeProxy(node *model.Node) (*httputil.ReverseProxy, error) {
	version := node.UpdatedAt.UnixNano()
	nodeProxyMu.RLock()
	cached, ok := nodeProxyCache[node.Name]
	nodeProxyMu.RUnlock()
	if ok && cached != nil && cached.version == version {
		return cached.proxy, nil
	}

	token, err := encrypt.StringDecrypt(node.Token)
	if err != nil {
		return nil, err
	}
	caCert, _ := encrypt.StringDecrypt(node.CACert)
	clientCert, _ := encrypt.StringDecrypt(node.ClientCert)
	clientKey, _ := encrypt.StringDecrypt(node.ClientKey)

	mode := nodetls.VerifyMode(node.TLSVerifyMode)
	if mode == "" {
		mode = nodetls.ModeFingerprint
	}
	transport, err := nodetls.BuildHTTPTransport(nodetls.Config{
		Mode:        mode,
		Fingerprint: node.CertFingerprint,
		CACertPEM:   caCert,
		ClientCert:  clientCert,
		ClientKey:   clientKey,
	}, 30*time.Second)
	if err != nil {
		return nil, err
	}

	targetHost := net.JoinHostPort(node.Addr, strconv.Itoa(int(node.Port)))
	reverseProxy := &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.Out.URL.Scheme = "https"
			pr.Out.URL.Host = targetHost
			pr.Out.Host = targetHost
			if pr.In.Form == nil {
				pr.Out.URL.RawQuery = pr.In.URL.RawQuery
			}
			// Never leak master web session cookies to remote node agent.
			pr.Out.Header.Del("Cookie")
			pr.Out.Header.Set("ZhiOps-Node-Token", token)
			pr.Out.Header.Set("Proxy-Id", token)
			pr.SetXForwarded()
		},
		Transport: transport,
		ErrorHandler: func(rw http.ResponseWriter, req *http.Request, err error) {
			payload, _ := json.Marshal(gin.H{
				"code":    http.StatusBadGateway,
				"message": fmt.Sprintf("remote node %s (%s) unreachable: %v", node.Name, targetHost, err),
			})
			rw.Header().Set("Content-Type", "application/json; charset=utf-8")
			rw.WriteHeader(http.StatusBadGateway)
			_, _ = rw.Write(payload)
		},
	}

	nodeProxyMu.Lock()
	if old, exists := nodeProxyCache[node.Name]; exists && old != nil && old.tr != nil {
		old.tr.CloseIdleConnections()
	}
	nodeProxyCache[node.Name] = &cachedNodeProxy{
		version: version,
		proxy:   reverseProxy,
		tr:      transport,
	}
	nodeProxyMu.Unlock()

	return reverseProxy, nil
}

func writeProxyError(c *gin.Context, status int, msg string) {
	c.AbortWithStatusJSON(status, gin.H{
		"code":    status,
		"message": msg,
	})
}

func (m *multiNodeHelper) ProxyDocker(proxyURL string) error { return nil }

func (m *multiNodeHelper) UpdateGroup(name string, group, newGroup uint) error {
	if name == "node" && global.DB != nil {
		return global.DB.Model(&model.Node{}).Where("group_id = ?", group).Update("group_id", newGroup).Error
	}
	return nil
}

func (m *multiNodeHelper) CheckBackupUsed(name string) error { return nil }

func (m *multiNodeHelper) LoadRequestTransport() *http.Transport {
	return &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		DialContext: (&net.Dialer{
			Timeout:   60 * time.Second,
			KeepAlive: 60 * time.Second,
		}).DialContext,
		TLSHandshakeTimeout:   5 * time.Second,
		ResponseHeaderTimeout: 10 * time.Second,
		IdleConnTimeout:       15 * time.Second,
	}
}

func (m *multiNodeHelper) LoadNodeInfo(currentNode string) (*ssh.ConnInfo, string, error) {
	return nil, "", nil
}

func (m *multiNodeHelper) Sync(dataType string) error { return nil }

func (m *multiNodeHelper) AutoUpgradeWithMaster() {}
