package helper

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/model"
	"github.com/qq563778000-lgtm/zhi-ops/core/global"
	"github.com/qq563778000-lgtm/zhi-ops/core/utils/encrypt"
	"github.com/qq563778000-lgtm/zhi-ops/core/utils/nodetls"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestRemoteNodeProxyForwarding(t *testing.T) {
	gin.SetMode(gin.TestMode)
	origDB := global.DB
	origEncKey := global.CONF.Base.EncryptKey
	t.Cleanup(func() {
		global.DB = origDB
		global.CONF.Base.EncryptKey = origEncKey
		InvalidateNodeProxy("")
	})

	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "core.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.Setting{}, &model.Node{}); err != nil {
		t.Fatal(err)
	}
	global.DB = db
	global.CONF.Base.EncryptKey = "1234567890abcdef"

	var gotToken, gotCookie, gotPath string
	remoteSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotToken = r.Header.Get("ZhiOps-Node-Token")
		gotCookie = r.Header.Get("Cookie")
		gotPath = r.URL.RequestURI()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":200,"data":"remote-ok"}`))
	}))
	defer remoteSrv.Close()

	u, _ := url.Parse(remoteSrv.URL)
	portNum, _ := strconv.Atoi(u.Port())
	encToken, err := encrypt.StringEncrypt("node-secret-abc")
	if err != nil {
		t.Fatal(err)
	}

	node := &model.Node{
		Name:            "edge-01",
		Addr:            u.Hostname(),
		Port:            uint(portNum),
		Protocol:        "https",
		Token:           encToken,
		TLSVerifyMode:   string(nodetls.ModeFingerprint),
		CertFingerprint: nodetls.FingerprintDER(remoteSrv.Certificate().Raw),
		Status:          "Healthy",
	}
	if err := db.Create(node).Error; err != nil {
		t.Fatal(err)
	}

	provider := NewIMultiNodeProvider()
	r := gin.New()
	r.Any("/api/v2/*path", func(c *gin.Context) {
		provider.Proxy(c, "edge-01")
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v2/health/check?foo=bar", nil)
	req.Header.Set("Cookie", "psession=master-cookie")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", w.Code, w.Body.String())
	}
	if gotToken != "node-secret-abc" {
		t.Fatalf("expected forwarded token node-secret-abc, got %q", gotToken)
	}
	if gotCookie != "" {
		t.Fatalf("expected master cookie stripped, got %q", gotCookie)
	}
	if gotPath != "/api/v2/health/check?foo=bar" {
		t.Fatalf("expected /api/v2/health/check?foo=bar, got %q", gotPath)
	}
}
