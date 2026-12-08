package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qq563778000-lgtm/zhi-ops/agent/app/dto/request"
	"github.com/qq563778000-lgtm/zhi-ops/agent/global"
)

func TestParseNginxVOutput(t *testing.T) {
	raw := `nginx version: nginx/1.24.0 (Ubuntu)
built by gcc 11.4.0
TLS SNI support enabled
configure arguments: --with-cc-opt='-g -O2' --conf-path=/etc/nginx/nginx.conf --http-log-path=/var/log/nginx/access.log --error-log-path=/var/log/nginx/error.log --pid-path=/run/nginx.pid`
	ver, args, conf, pid, errLog, accessLog := parseNginxVOutput(raw)
	if ver != "nginx/1.24.0 (Ubuntu)" {
		t.Fatalf("version got %q", ver)
	}
	if args == "" || conf != "/etc/nginx/nginx.conf" || pid != "/run/nginx.pid" || errLog != "/var/log/nginx/error.log" || accessLog != "/var/log/nginx/access.log" {
		t.Fatalf("unexpected parse result: conf=%q pid=%q err=%q access=%q", conf, pid, errLog, accessLog)
	}
}

func TestParseAndApplyHostNginxPerfConfig(t *testing.T) {
	sample := `user www-data;
worker_processes auto;
events {
    worker_connections 768;
}
http {
    sendfile on;
    keepalive_timeout 65;
    gzip on;
    include /etc/nginx/conf.d/*.conf;
}
`
	perf, err := parseHostNginxPerfConfig(sample)
	if err != nil {
		t.Fatalf("parseHostNginxPerfConfig failed: %v", err)
	}
	if perf.WorkerProcesses != "auto" || perf.WorkerConnections != 768 || perf.Gzip != "on" {
		t.Fatalf("unexpected parsed perf: %+v", perf)
	}

	updated, err := applyHostNginxPerfConfig(sample, request.HostNginxPerfUpdateReq{
		WorkerProcesses:     "4",
		WorkerConnections:   4096,
		KeepaliveTimeout:    "75s",
		ClientMaxBodySize:   "64m",
		ServerTokens:        "off",
		Gzip:                "on",
		GzipCompLevel:       6,
		GzipMinLength:       "1k",
		ProxyConnectTimeout: "15s",
		ProxySendTimeout:    "60s",
		ProxyReadTimeout:    "120s",
	})
	if err != nil {
		t.Fatalf("applyHostNginxPerfConfig failed: %v", err)
	}

	perf2, err := parseHostNginxPerfConfig(updated)
	if err != nil {
		t.Fatalf("re-parse failed: %v\ncontent:\n%s", err, updated)
	}
	if perf2.WorkerProcesses != "4" || perf2.WorkerConnections != 4096 || perf2.ClientMaxBodySize != "64m" ||
		perf2.ServerTokens != "off" || perf2.GzipCompLevel != 6 || perf2.ProxyReadTimeout != "120s" {
		t.Fatalf("unexpected perf after apply: %+v", perf2)
	}
}

func TestRenderHostNginxSiteConfig(t *testing.T) {
	// 1. Multi-server upstream + SSL + ForceHTTPS + WebSocket
	conf, err := renderHostNginxSiteConfig(request.HostNginxSiteSaveReq{
		FileName:          "api.example.com.conf",
		Mode:              "proxy",
		ServerName:        "api.example.com",
		ListenPort:        80,
		SSLPort:           443,
		EnableSSL:         true,
		ForceHTTPS:        true,
		SSLCertPath:       "/etc/ssl/api.crt",
		SSLKeyPath:        "/etc/ssl/api.key",
		LoadBalance:       "least_conn",
		EnableWebSocket:   true,
		Gzip:              true,
		ClientMaxBodySize: "50m",
		UpstreamServers: []request.HostNginxUpstreamServer{
			{Address: "127.0.0.1:8080", Weight: 2},
			{Address: "127.0.0.1:8081", Weight: 1, Backup: true},
		},
	})
	if err != nil {
		t.Fatalf("renderHostNginxSiteConfig failed: %v", err)
	}
	for _, want := range []string{
		"upstream backend_api_example_com {",
		"least_conn;",
		"server 127.0.0.1:8080 weight=2;",
		"server 127.0.0.1:8081 weight=1 backup;",
		"return 301 https://$host$request_uri;",
		"ssl_certificate /etc/ssl/api.crt;",
		"proxy_pass http://backend_api_example_com;",
		"proxy_set_header Upgrade $http_upgrade;",
	} {
		if !strings.Contains(conf, want) {
			t.Fatalf("expected %q in rendered site config:\n%s", want, conf)
		}
	}

	// 2. Static SPA
	staticConf, err := renderHostNginxSiteConfig(request.HostNginxSiteSaveReq{
		FileName:    "web.conf",
		Mode:        "static",
		ServerName:  "web.local",
		ListenPort:  8088,
		RootDir:     "/var/www/dist",
		TryFilesSPA: true,
	})
	if err != nil {
		t.Fatalf("render static failed: %v", err)
	}
	if !strings.Contains(staticConf, "root /var/www/dist;") || !strings.Contains(staticConf, "try_files $uri $uri/ /index.html;") {
		t.Fatalf("unexpected static conf:\n%s", staticConf)
	}
}

func TestListHostNginxSitesAndSnapshots(t *testing.T) {
	tmp := t.TempDir()
	oldDataDir := global.Dir.DataDir
	global.Dir.DataDir = filepath.Join(tmp, "data")
	defer func() {
		global.Dir.DataDir = oldDataDir
	}()

	confPath := filepath.Join(tmp, "nginx.conf")
	confDDir := filepath.Join(tmp, "conf.d")
	if err := os.MkdirAll(confDDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(confPath, []byte("worker_processes 2;\nevents { worker_connections 1024; }\nhttp {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	siteA := "server {\n    listen 80;\n    server_name app.local;\n    location / { proxy_pass http://127.0.0.1:8080; }\n}\n"
	siteB := "server {\n    listen 443 ssl;\n    server_name disabled.local;\n    root /var/www/html;\n}\n"
	if err := os.WriteFile(filepath.Join(confDDir, "app.conf"), []byte(siteA), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(confDDir, "disabled.conf.disabled"), []byte(siteB), 0644); err != nil {
		t.Fatal(err)
	}

	sites := listHostNginxSitesInDir(confDDir)
	if len(sites) != 2 {
		t.Fatalf("expected 2 sites, got %d", len(sites))
	}
	if !sites[0].Enabled || sites[0].FileName != "app.conf" || len(sites[0].ProxyPass) != 1 {
		t.Fatalf("unexpected enabled site parsed: %+v", sites[0])
	}
	if sites[1].Enabled || !sites[1].SSLEnabled || sites[1].Root != "/var/www/html" {
		t.Fatalf("unexpected disabled site parsed: %+v", sites[1])
	}

	prof := hostNginxProfile{
		ConfPath: confPath,
		ConfDDir: confDDir,
	}
	snap, err := createHostNginxSnapshot(prof, "pre-upgrade")
	if err != nil {
		t.Fatalf("createHostNginxSnapshot failed: %v", err)
	}
	if snap.FileCount != 3 {
		t.Fatalf("expected 3 files in snapshot, got %d", snap.FileCount)
	}

	// Mutate nginx.conf and delete a conf.d file, then restore
	_ = os.WriteFile(confPath, []byte("worker_processes 99;\n"), 0644)
	_ = os.Remove(filepath.Join(confDDir, "app.conf"))

	snapDir := filepath.Join(hostNginxSnapshotsDir(), snap.SnapshotID)
	if err := restoreHostNginxSnapshotFromDir(prof, snapDir); err != nil {
		t.Fatalf("restoreHostNginxSnapshotFromDir failed: %v", err)
	}
	restoredMain, _ := os.ReadFile(confPath)
	if !strings.Contains(string(restoredMain), "worker_processes 2;") {
		t.Fatalf("nginx.conf not restored properly: %s", string(restoredMain))
	}
	if !fileExistsNonDir(filepath.Join(confDDir, "app.conf")) {
		t.Fatalf("app.conf not restored from snapshot")
	}
	snaps := listHostNginxSnapshotsDir(hostNginxSnapshotsDir())
	if len(snaps) != 1 || snaps[0].Note != "pre-upgrade" {
		t.Fatalf("unexpected snapshots list: %+v", snaps)
	}
}

func TestApplyHostNginxPerfConfigPreservesSingleServerBlock(t *testing.T) {
	sample := `user nginx;
worker_processes auto;
events {
    worker_connections 1024;
}
http {
    include /etc/nginx/mime.types;
    server {
        listen 80;
        server_name localhost;
        location / {
            root /usr/share/nginx/html;
        }
    }
}
`
	updated, err := applyHostNginxPerfConfig(sample, request.HostNginxPerfUpdateReq{
		WorkerProcesses:   "2",
		WorkerConnections: 2048,
		ServerTokens:      "off",
		Gzip:              "on",
		GzipCompLevel:     5,
	})
	if err != nil {
		t.Fatalf("applyHostNginxPerfConfig failed: %v", err)
	}
	if cnt := strings.Count(updated, "server_name localhost"); cnt != 1 {
		t.Fatalf("expected exactly 1 server block after perf update, got %d:\n%s", cnt, updated)
	}
	if !strings.Contains(updated, "include /etc/nginx/mime.types;") {
		t.Fatalf("expected existing include mime.types preserved:\n%s", updated)
	}
}
