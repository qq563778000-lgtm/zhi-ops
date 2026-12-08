package helper

import (
	"net/http"
	"path/filepath"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/model"
	"github.com/qq563778000-lgtm/zhi-ops/agent/global"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func openProxyTestDB(t *testing.T, name string) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), name)), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.Setting{}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	return db
}

func TestLoadTransportProxyCoreDBFallback(t *testing.T) {
	oldDB, oldCoreDB := global.DB, global.CoreDB
	t.Cleanup(func() {
		global.DB, global.CoreDB = oldDB, oldCoreDB
	})

	global.DB = openProxyTestDB(t, "agent.db")
	global.CoreDB = openProxyTestDB(t, "core.db")

	if err := global.CoreDB.Create(&[]model.Setting{
		{Key: "ProxyType", Value: "http"},
		{Key: "ProxyUrl", Value: "http://127.0.0.1"},
		{Key: "ProxyPort", Value: "7890"},
	}).Error; err != nil {
		t.Fatal(err)
	}

	req, err := http.NewRequest(http.MethodGet, "https://example.com", nil)
	if err != nil {
		t.Fatal(err)
	}
	proxyURL, err := loadTransportProxy()(req)
	if err != nil || proxyURL == nil || proxyURL.String() != "http://127.0.0.1:7890" {
		t.Fatalf("CoreDB proxy fallback = %v, %v; want http://127.0.0.1:7890", proxyURL, err)
	}

	if err := global.DB.Create(&[]model.Setting{
		{Key: "ProxyType", Value: "socks5"},
		{Key: "ProxyUrl", Value: "127.0.0.1"},
		{Key: "ProxyPort", Value: "1080"},
	}).Error; err != nil {
		t.Fatal(err)
	}
	proxyURL, err = loadTransportProxy()(req)
	if err != nil || proxyURL == nil || proxyURL.String() != "socks5://127.0.0.1:1080" {
		t.Fatalf("agent DB priority = %v, %v; want socks5://127.0.0.1:1080", proxyURL, err)
	}
}
