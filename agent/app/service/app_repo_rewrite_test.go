package service

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/qq563778000-lgtm/zhi-ops/agent/app/dto"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/model"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/task"
	"github.com/qq563778000-lgtm/zhi-ops/agent/constant"
	"github.com/qq563778000-lgtm/zhi-ops/agent/global"
	"github.com/qq563778000-lgtm/zhi-ops/agent/utils/xpack"
)

func TestRewriteAppRepoURL(t *testing.T) {
	defaultIcon := global.DefaultAppRepoURL + "/dev/apps/nginx/logo.png"
	defaultPkg := global.DefaultAppRepoURL + "/dev/apps/nginx/1.24/nginx-1.24.tar.gz"
	mirrorIcon := global.MirrorAppRepoURL + "/dev/apps/nginx/logo.png"
	legacyIcon := global.LegacyMirrorAppRepoURL + "/dev/apps/nginx/logo.png"
	thirdPartyIcon := "https://cdn.example.com/nginx/logo.png"

	t.Cleanup(global.ResetActiveAppRepoURL)

	t.Run("default repo keeps original urls and exposes multiple fallback mirrors", func(t *testing.T) {
		global.ResetActiveAppRepoURL()
		t.Setenv("ZHIOPS_APP_REPO_URL", "")
		if got := rewriteAppRepoURL(defaultIcon); got != defaultIcon {
			t.Fatalf("got %q, want %q", got, defaultIcon)
		}
		if got := rewriteAppRepoURL(thirdPartyIcon); got != thirdPartyIcon {
			t.Fatalf("got %q, want %q", got, thirdPartyIcon)
		}
		candidates := global.AppRepoCandidates()
		if len(candidates) < 3 || candidates[0] != global.DefaultAppRepoURL || candidates[1] != global.MirrorAppRepoURL {
			t.Fatalf("unexpected default candidates: %#v", candidates)
		}
	})

	t.Run("active mirror rewrites default and legacy prefixes and orders active mirror first", func(t *testing.T) {
		global.ResetActiveAppRepoURL()
		t.Setenv("ZHIOPS_APP_REPO_URL", "")
		markActiveAppRepoFromURL(mirrorIcon)
		if got := global.AppRepoURL(); got != global.MirrorAppRepoURL {
			t.Fatalf("active repo = %q, want %q", got, global.MirrorAppRepoURL)
		}
		if got := rewriteAppRepoURL(defaultIcon); got != mirrorIcon {
			t.Fatalf("got %q, want %q", got, mirrorIcon)
		}
		if got := rewriteAppRepoURL(legacyIcon); got != mirrorIcon {
			t.Fatalf("legacy prefix rewrite got %q, want %q", got, mirrorIcon)
		}
		reqURLs := appRepoRequestURLs(defaultPkg)
		wantFirst := global.MirrorAppRepoURL + "/dev/apps/nginx/1.24/nginx-1.24.tar.gz"
		wantSecond := defaultPkg
		if len(reqURLs) < 3 || reqURLs[0] != wantFirst || reqURLs[1] != wantSecond {
			t.Fatalf("appRepoRequestURLs = %#v", reqURLs)
		}
	})

	t.Run("custom mirror rewrites default, proxy, and legacy jsdelivr prefixes", func(t *testing.T) {
		global.ResetActiveAppRepoURL()
		iconSyncDB(t)
		t.Setenv("ZHIOPS_APP_REPO_URL", "https://mirror.example.com/appstore/")
		wantIcon := "https://mirror.example.com/appstore/dev/apps/nginx/logo.png"
		if got := rewriteAppRepoURL(defaultIcon); got != wantIcon {
			t.Fatalf("got %q, want %q", got, wantIcon)
		}
		if got := rewriteAppRepoURL(mirrorIcon); got != wantIcon {
			t.Fatalf("mirror prefix rewrite got %q, want %q", got, wantIcon)
		}
		if got := rewriteAppRepoURL(legacyIcon); got != wantIcon {
			t.Fatalf("legacy mirror prefix rewrite got %q, want %q", got, wantIcon)
		}
		if got := rewriteAppRepoURL(thirdPartyIcon); got != thirdPartyIcon {
			t.Fatalf("third-party URL changed: %q", got)
		}

		apps := getApps(
			[]model.App{{Key: "nginx"}},
			[]dto.AppDefine{{Icon: defaultIcon, AppProperty: dto.AppProperty{Key: "nginx", Type: "website"}}},
			"2.4.0",
			&task.Task{Logger: global.LOG},
		)
		if apps["nginx"].Icon != wantIcon {
			t.Fatalf("getApps icon = %q, want %q", apps["nginx"].Icon, wantIcon)
		}

		gotPkg, err := appDownloadURL(defaultPkg, "42")
		wantPkg := "https://mirror.example.com/appstore/dev/apps/nginx/1.24/nginx-1.24.tar.gz?v=42"
		if err != nil || gotPkg != wantPkg {
			t.Fatalf("appDownloadURL = %q, %v; want %q", gotPkg, err, wantPkg)
		}
	})
}

func newMirrorFailoverTLSServer(t *testing.T, handler http.Handler) (*httptest.Server, *x509.CertPool) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(24 * time.Hour),
		KeyUsage:              x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IsCA:                  true,
		BasicConstraintsValid: true,
		DNSNames: []string{
			global.AppRepoHostCN,
			"gh-proxy.org",
			"cdn.gh-proxy.org",
			"gh-proxy.com",
			"edgeone.gh-proxy.org",
			"wget.la",
		},
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(cert)

	server := httptest.NewUnstartedServer(handler)
	server.TLS = &tls.Config{
		Certificates: []tls.Certificate{{
			Certificate: [][]byte{der},
			PrivateKey:  key,
		}},
	}
	server.StartTLS()
	t.Cleanup(server.Close)
	return server, pool
}

func TestAppRepoMirrorFailoverSkipsInvalidAndBlockedMirrors(t *testing.T) {
	db := iconSyncDB(t)
	if err := db.Create(&model.App{
		Key:                 "mysql",
		Name:                "MySQL",
		Type:                "runtime",
		Status:              constant.AppNormal,
		BatchInstallSupport: true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	global.ResetActiveAppRepoURL()
	t.Cleanup(global.ResetActiveAppRepoURL)
	t.Setenv("ZHIOPS_APP_REPO_URL", "")
	oldMode := global.CONF.Base.Mode
	global.CONF.Base.Mode = "dev"
	t.Cleanup(func() { global.CONF.Base.Mode = oldMode })
	global.Dir.ResourceDir = t.TempDir()

	var zipped bytes.Buffer
	zw := zip.NewWriter(&zipped)
	w, err := zw.Create("zhiops.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.NewEncoder(w).Encode(dto.AppList{LastModified: 99}); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	server, pool := newMirrorFailoverTLSServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Host == global.AppRepoHostCN:
			w.WriteHeader(http.StatusBadGateway)
		case r.Host == "gh-proxy.org" && strings.HasSuffix(r.URL.Path, "zhiops.json.version.txt"):
			// Simulate a proxy returning an HTML challenge page with HTTP 200
			_, _ = io.WriteString(w, "<html>challenge</html>")
		case strings.HasSuffix(r.URL.Path, "zhiops.json.version.txt"):
			_, _ = io.WriteString(w, "99")
		case r.Host == "gh-proxy.org" && strings.HasSuffix(r.URL.Path, "zhiops.json.zip"):
			_, _ = io.WriteString(w, "not-a-zip")
		case strings.HasSuffix(r.URL.Path, "zhiops.json.zip"):
			_, _ = w.Write(zipped.Bytes())
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))

	transport := &http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: pool},
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
		},
	}
	oldProvider := xpack.MultiNodeProvider
	xpack.MultiNodeProvider = iconSyncTransport{MultiNodeProvider: oldProvider, transport: transport}
	t.Cleanup(func() { xpack.MultiNodeProvider = oldProvider; transport.CloseIdleConnections() })

	res, err := (AppService{}).GetAppUpdate()
	if err != nil || !res.CanUpdate {
		t.Fatalf("GetAppUpdate failed over mirrors: res=%+v, err=%v", res, err)
	}
	if got := global.AppRepoURL(); !strings.Contains(got, "cdn.gh-proxy.org") {
		t.Fatalf("expected failover to cdn.gh-proxy.org, got %q", got)
	}

	global.ResetActiveAppRepoURL()
	list, err := getAppList()
	if err != nil || list == nil || list.LastModified != 99 {
		t.Fatalf("getAppList failed: list=%+v, err=%v", list, err)
	}
	if got := global.AppRepoURL(); !strings.Contains(got, "cdn.gh-proxy.org") {
		t.Fatalf("expected getAppList failover to cdn.gh-proxy.org, got %q", got)
	}
}
