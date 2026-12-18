package server

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"net/http"
	"os"
	"syscall"

	"github.com/gin-gonic/gin"

	"github.com/qq563778000-lgtm/zhi-ops/agent/app/repo"
	"github.com/qq563778000-lgtm/zhi-ops/agent/cron"
	"github.com/qq563778000-lgtm/zhi-ops/agent/global"
	"github.com/qq563778000-lgtm/zhi-ops/agent/i18n"
	"github.com/qq563778000-lgtm/zhi-ops/agent/init/app"
	"github.com/qq563778000-lgtm/zhi-ops/agent/init/business"
	"github.com/qq563778000-lgtm/zhi-ops/agent/init/cache"
	"github.com/qq563778000-lgtm/zhi-ops/agent/init/db"
	"github.com/qq563778000-lgtm/zhi-ops/agent/init/dir"
	"github.com/qq563778000-lgtm/zhi-ops/agent/init/firewall"
	"github.com/qq563778000-lgtm/zhi-ops/agent/init/hook"
	"github.com/qq563778000-lgtm/zhi-ops/agent/init/kvm"
	"github.com/qq563778000-lgtm/zhi-ops/agent/init/lang"
	"github.com/qq563778000-lgtm/zhi-ops/agent/init/log"
	"github.com/qq563778000-lgtm/zhi-ops/agent/init/migration"
	"github.com/qq563778000-lgtm/zhi-ops/agent/init/router"
	"github.com/qq563778000-lgtm/zhi-ops/agent/init/validator"
	"github.com/qq563778000-lgtm/zhi-ops/agent/init/viper"
	"github.com/qq563778000-lgtm/zhi-ops/agent/utils/encrypt"
	"github.com/qq563778000-lgtm/zhi-ops/agent/utils/files"
	"github.com/qq563778000-lgtm/zhi-ops/agent/utils/nodeconfig"
	"github.com/qq563778000-lgtm/zhi-ops/agent/utils/re"
)

const (
	masterSocketDir          = "/etc/zhiops"
	masterSocketPath         = masterSocketDir + "/agent.sock"
	masterSocketDirPerm      = 0o700
	masterSocketFilePerm     = 0o600
	masterSocketDirPermMask  = 0o077
	masterSocketFilePermMask = 0o077
)

func prepareMasterSocketDir(dir string) error {
	if err := os.MkdirAll(dir, masterSocketDirPerm); err != nil {
		return fmt.Errorf("create master socket dir %s failed: %w", dir, err)
	}
	if err := os.Chmod(dir, masterSocketDirPerm); err != nil {
		return fmt.Errorf("chmod master socket dir %s failed: %w", dir, err)
	}
	info, err := os.Stat(dir)
	if err != nil {
		return fmt.Errorf("stat master socket dir %s failed: %w", dir, err)
	}
	if info.Mode().Perm()&masterSocketDirPermMask != 0 {
		return fmt.Errorf("master socket dir %s permission %#o is too permissive", dir, info.Mode().Perm())
	}
	if stat, ok := info.Sys().(*syscall.Stat_t); ok {
		if int(stat.Uid) != os.Geteuid() {
			return fmt.Errorf(
				"master socket dir %s owner uid %d does not match current process uid %d",
				dir, stat.Uid, os.Geteuid(),
			)
		}
	}
	return nil
}

func secureMasterSocket(sockPath string) error {
	if err := os.Chmod(sockPath, masterSocketFilePerm); err != nil {
		return fmt.Errorf("chmod master socket %s failed: %w", sockPath, err)
	}
	info, err := os.Stat(sockPath)
	if err != nil {
		return fmt.Errorf("stat master socket %s failed: %w", sockPath, err)
	}
	if info.Mode().Perm()&masterSocketFilePermMask != 0 {
		return fmt.Errorf("master socket %s permission %#o is too permissive", sockPath, info.Mode().Perm())
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return nil
	}
	if int(stat.Uid) != os.Geteuid() {
		return fmt.Errorf(
			"master socket %s owner uid %d does not match current process uid %d",
			sockPath, stat.Uid, os.Geteuid(),
		)
	}
	return nil
}

func Start() {
	re.Init()
	viper.Init()
	dir.Init()
	log.Init()
	if err := files.CleanupInterruptedDownloads(); err != nil {
		global.LOG.Warnf("clean interrupted remote downloads: %s", err)
	}
	db.Init()
	migration.Init()
	i18n.Init()
	cache.Init()
	app.Init()
	lang.Init()
	validator.Init()
	cron.Run()
	hook.Init()
	go firewall.Init()
	InitOthers()
	kvm.Init()

	rootRouter := router.Routers()

	server := &http.Server{
		Handler: rootRouter,
	}

	if global.CONF.Base.Mode != "stable" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	if global.IsMaster {
		if err := prepareMasterSocketDir(masterSocketDir); err != nil {
			panic(err)
		}
		_ = os.Remove(masterSocketPath)
		listener, err := net.Listen("unix", masterSocketPath)
		if err != nil {
			panic(err)
		}
		if err := secureMasterSocket(masterSocketPath); err != nil {
			_ = listener.Close()
			panic(err)
		}
		business.Init()
		global.LOG.Infof("agent startup: listening on unix socket %s", masterSocketPath)
		_ = server.Serve(listener)
		return
	} else {
		port := global.CONF.Base.Port
		if port == "" {
			port = fmt.Sprintf("%d", nodeconfig.DefaultAgentPort)
		}
		server.Addr = fmt.Sprintf("0.0.0.0:%s", port)
		settingRepo := repo.NewISettingRepo()
		nodeCfg, _ := nodeconfig.Load()

		certPath := nodeconfig.DefaultServerCert
		keyPath := nodeconfig.DefaultServerKey
		caPath := nodeconfig.DefaultCACert
		if nodeCfg != nil {
			if nodeCfg.TLSCertPath != "" {
				certPath = nodeCfg.TLSCertPath
			}
			if nodeCfg.TLSKeyPath != "" {
				keyPath = nodeCfg.TLSKeyPath
			}
			if nodeCfg.CACertPath != "" {
				caPath = nodeCfg.CACertPath
			}
		}

		certPEM, _ := os.ReadFile(certPath)
		keyPEM, _ := os.ReadFile(keyPath)
		if len(certPEM) == 0 || len(keyPEM) == 0 {
			if crtVal, err := settingRepo.GetValueByKey("ServerCrt"); err == nil && len(crtVal) > 0 {
				if dec, dErr := encrypt.StringDecrypt(crtVal); dErr == nil && len(dec) > 0 {
					certPEM = []byte(dec)
				}
			}
			if keyVal, err := settingRepo.GetValueByKey("ServerKey"); err == nil && len(keyVal) > 0 {
				if dec, dErr := encrypt.StringDecrypt(keyVal); dErr == nil && len(dec) > 0 {
					keyPEM = []byte(dec)
				}
			}
		}

		var fp string
		if len(certPEM) == 0 || len(keyPEM) == 0 {
			var gErr error
			certPEM, keyPEM, fp, gErr = nodeconfig.EnsureTLSFiles(certPath, keyPath)
			if gErr != nil {
				panic(fmt.Errorf("failed to initialize node TLS files: %w", gErr))
			}
			if encCrt, err := encrypt.StringEncrypt(string(certPEM)); err == nil {
				_ = settingRepo.UpdateOrCreate("ServerCrt", encCrt)
			}
			if encKey, err := encrypt.StringEncrypt(string(keyPEM)); err == nil {
				_ = settingRepo.UpdateOrCreate("ServerKey", encKey)
			}
		} else {
			fp, _ = nodeconfig.CertFingerprint(certPEM)
		}

		tlsCert, err := tls.X509KeyPair(certPEM, keyPEM)
		if err != nil {
			panic(fmt.Errorf("failed to load X.509 key pair: %w", err))
		}

		tlsCfg := &tls.Config{
			MinVersion:   tls.VersionTLS12,
			Certificates: []tls.Certificate{tlsCert},
			ClientAuth:   tls.NoClientCert,
		}

		caPEM, _ := os.ReadFile(caPath)
		if len(caPEM) == 0 {
			if caItem, _ := settingRepo.GetValueByKey("RootCrt"); len(caItem) != 0 {
				if rootCrt, err := encrypt.StringDecrypt(caItem); err == nil && len(rootCrt) > 0 {
					caPEM = []byte(rootCrt)
				}
			}
		}
		if len(caPEM) > 0 {
			caCertPool := x509.NewCertPool()
			if caCertPool.AppendCertsFromPEM(caPEM) {
				tlsCfg.ClientCAs = caCertPool
				tlsCfg.ClientAuth = tls.RequireAndVerifyClientCert
			}
		}
		server.TLSConfig = tlsCfg

		business.Init()
		global.LOG.Infof("node agent listening at https://0.0.0.0:%s (TLS fingerprint SHA256:%s, mTLS=%v)", port, fp, tlsCfg.ClientAuth == tls.RequireAndVerifyClientCert)
		if err := server.ListenAndServeTLS("", ""); err != nil {
			panic(err)
		}
	}
}
